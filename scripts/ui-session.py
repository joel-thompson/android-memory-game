"""Own the private app, and (only for --audio) its host Pulse sink and recorder."""

import fcntl
import json
import os
import signal
import subprocess
import sys
import time
import wave
from contextlib import ExitStack, contextmanager
from pathlib import Path

from PIL import Image, ImageDraw

STOP = Path("stop")
WAV = Path("audio.wav")
TRACE = Path("trace.jsonl")


def pactl(*args):
    # PULSE_SERVER is the one explicit host socket from scripts/ui.
    return subprocess.check_output(["pactl", *args], text=True, timeout=3).strip()


def devices(kind):
    try:
        return json.loads(pactl("-f", "json", "list", kind))
    except json.JSONDecodeError as exc:
        raise RuntimeError(f"invalid pactl JSON for {kind}") from exc


@contextmanager
def silent_sink(info):
    default = pactl("get-default-sink")
    if not default or default == "auto_null":
        raise RuntimeError("need an existing default output that won't be replaced")
    name = "handheld_" + Path.cwd().suffix[1:]
    module = int(pactl(
        "load-module", "module-null-sink", f"sink_name={name}",
        "rate=48000", "channels=1", "channel_map=mono",
        'sink_properties="priority.session=0 device.class=abstract"',
    ))
    try:
        print(f"Created module {module}: {name}")
        monitor = name + ".monitor"
        sink = next((s for s in devices("sinks") if s["name"] == name), None)
        source = next((s for s in devices("sources") if s["name"] == monitor), None)
        if (not sink or not source or sink["owner_module"] != module
                or source["owner_module"] != module or sink["monitor_source"] != monitor
                or pactl("get-default-sink") != default):
            raise RuntimeError(f"could not isolate {name} and its monitor")
        info.update(module=module, sink=name, sink_index=sink["index"],
                    monitor=monitor, source_index=source["index"])
        yield name
    finally:
        # IDs can be reused. The short listing includes the ID even on pactl 16.
        expected = [str(module), "module-null-sink", f"sink_name={name}"]
        modules = pactl("list", "short", "modules").splitlines()
        if not any(line.split()[:3] == expected for line in modules):
            raise RuntimeError(f"refusing to unload unverified module {module} ({name})")
        pactl("unload-module", str(module))
        print(f"Unloaded module {module}: {name}")


def stream_for(pid, kind):
    streams = [s for s in devices(kind) if s["properties"].get("application.process.id") == str(pid)]
    if len(streams) != 1:
        raise RuntimeError(f"expected one {kind} stream for PID {pid}; found {len(streams)}")
    return streams[0]


def app_stream(info):
    stream = stream_for(info["app_pid"], "sink-inputs")
    if stream["sink"] != info["sink_index"]:
        raise RuntimeError(f"app is not routed to {info['sink']}")
    return stream["index"]


def verify_audio(info):
    if app_stream(info) != info["stream"]:
        raise RuntimeError("app playback stream changed")
    source = stream_for(info["recorder_pid"], "source-outputs")
    # PipeWire reports a direct monitor as PA_INVALID_INDEX and targets the sink input.
    direct = (source["source"] == 0xFFFFFFFF
              and source["properties"].get("target.object") == str(info["stream"]))
    if not direct and source["source"] != info["source_index"]:
        raise RuntimeError(f"recorder is not monitoring {info['monitor']}")


def running(process, name):
    if process.poll() is not None:
        raise RuntimeError(f"{name} exited early (status {process.returncode})")


def terminate(process, sig=signal.SIGTERM):
    process.send_signal(sig)
    try:
        process.wait(timeout=3)
    except subprocess.TimeoutExpired:
        process.kill()
        process.wait()


@contextmanager
def recorder(info):
    # The app opens the optional output on a worker, not the UI thread.
    for _ in range(60):
        if any(s["properties"].get("application.process.id") == str(info["app_pid"])
               for s in devices("sink-inputs")):
            break
        time.sleep(.05)
    stream = app_stream(info)
    info.update(stream=stream, audio_start_us=(time.monotonic_ns() - info["origin_ns"]) // 1000)
    # Filter the named monitor to the app alone, even if another client joins the sink.
    rec = subprocess.Popen([
        "parec", "--device=" + info["monitor"], f"--monitor-stream={stream}",
        "--property=node.dont-reconnect=true", "--property=node.dont-fallback=true",
        "--property=node.dont-move=true",
        "--rate=48000", "--channels=1", "--format=s16le", "--latency-msec=30",
        "--file-format=wav", str(WAV),
    ])
    try:
        info.update(recorder_pid=rec.pid)
        for _ in range(100):
            running(rec, "parec")
            if WAV.exists() and WAV.stat().st_size > 4096:
                break
            time.sleep(.03)
        else:
            raise RuntimeError("no PCM received from the private monitor")
        verify_audio(info)
        info.update(audio="recording")
        yield rec
        running(rec, "parec")
        verify_audio(info)
    finally:
        # Let libsndfile patch the RIFF lengths before closing the stream or its sink.
        terminate(rec, signal.SIGINT)
    if rec.returncode:
        raise RuntimeError(f"parec failed to finalize (status {rec.returncode})")
    with wave.open(str(WAV)) as audio:
        frames = audio.getnframes()
        if audio.getparams()[:3] != (1, 2, 48000) or not frames:
            raise RuntimeError("invalid mono 48 kHz PCM recording")
        audio.setpos(frames - 1)
        if len(audio.readframes(1)) != 2:
            raise RuntimeError("truncated recording")
        info.update(audio="finalized", frames=frames)


def prepare_window(app, size):
    deadline = time.monotonic() + 20
    width, height = size.split("x")
    requested = f"{size} at 0,0"
    observed = "no visible app window"

    def remaining():
        running(app, "app")
        if STOP.exists():
            raise RuntimeError("startup cancelled")
        left = deadline - time.monotonic()
        if left <= 0:
            raise RuntimeError(f"window did not settle: requested {requested}, last observed {observed}")
        return left

    def xdo(command, *args):
        # A search with no matching window exits nonzero during startup.
        try:
            result = subprocess.run(["xdotool", command, *args], stdout=subprocess.PIPE,
                                    text=True, check=command != "search", timeout=min(3, remaining()))
        except subprocess.SubprocessError as exc:
            raise RuntimeError(f"{exc}: requested {requested}, last observed {observed}") from exc
        return result.stdout.splitlines()

    while not (windows := xdo("search", "--onlyvisible", "--pid", str(app.pid))):
        time.sleep(min(.1, remaining()))
    window = windows[0]
    xdo("windowfocus", window)

    # Fyne can restore its logical startup size *after* X has reported a match.
    # Require a fresh half-second of matching samples after every correction.
    matched_since = None
    while True:
        lines = xdo("getwindowgeometry", "--shell", window)
        try:
            fields = dict(line.split("=", 1) for line in lines)
            current = "{WIDTH}x{HEIGHT} at {X},{Y}".format_map(fields)
        except (KeyError, ValueError) as exc:
            raise RuntimeError(f"requested {requested}, observed invalid geometry: {lines}") from exc
        now = time.monotonic()
        if current != observed:
            observed = current
            print(f"{now:.3f} window {window}: {observed} (requested {requested})")
        if observed != requested:
            matched_since = None
            xdo("windowmove", window, "0", "0", "windowsize", window, width, height)
        elif matched_since is None:
            matched_since = now
        elif now - matched_since >= .5:
            remaining()
            print(f"{now:.3f} window {window} stable: {observed}")
            Path("window").write_text(window)
            return
        time.sleep(min(.05, remaining()))


def watch(app, rec, info):
    start = time.monotonic()
    check = start + 1
    last_bytes = 0
    while True:
        running(app, "app")
        if rec:
            running(rec, "parec")
        now = time.monotonic()
        if now - start >= 1800:
            raise RuntimeError("session expired after 30 minutes")
        if STOP.exists():
            info["stop_us"] = (time.monotonic_ns() - info["origin_ns"]) // 1000
            if Path("aborted").exists():
                raise RuntimeError("session aborted")
            return
        if rec and now >= check:
            verify_audio(info)
            length = WAV.stat().st_size
            if length <= last_bytes:
                raise RuntimeError("monitor stopped delivering PCM")
            last_bytes = length
            check = now + 1
        time.sleep(.1)


def write_sheets(shots):
    # Bound sheet memory even in a long exploratory session.
    for offset in range(0, len(shots), 24):
        page = shots[offset:offset + 24]
        sheet = Image.new("RGB", (800, 324 * ((len(page) + 1) // 2)))
        draw = ImageDraw.Draw(sheet)
        draw.rectangle((0, 0, *sheet.size), fill="#131921")
        for i, event in enumerate(page):
            x, y = i % 2 * 400, i // 2 * 324
            label = event["action"].removeprefix("shot:")
            caption = f"{event['capture_us'] / 1e6:8.3f}s  {label}"
            draw.text((x + 6, y + 5), caption, fill="white")
            with Image.open(event["png"]) as image:
                image.thumbnail((400, 300))
                sheet.paste(image, (x, y + 24))
        sheet.save(f"sheet-{offset // 24 + 1:02}.png")


def finish(info):
    # Stop prevents new actions. Give an in-flight action time to finish its trace line.
    with TRACE.open() as trace:
        for _ in range(60):
            try:
                fcntl.flock(trace, fcntl.LOCK_EX | fcntl.LOCK_NB)
                break
            except BlockingIOError:
                time.sleep(.1)
        else:
            raise RuntimeError("action reader still writing the trace")
        try:
            events = [json.loads(line) for line in trace]
        except json.JSONDecodeError as exc:
            raise RuntimeError("damaged action trace") from exc
    delivered = [event for event in events if "error" not in event]
    shots = []
    for event in delivered:
        if "png" in event:
            shots.append(event)
        for frame in event.get("frames", []):
            shots.append(dict(frame, action=event["action"]))
    write_sheets(shots)
    # Keep the trace and captures even when replay is unsafe.
    if Path("inflight").exists() or any(
        "error" in e and e.get("delivery") != "rejected" for e in events
    ):
        Path("non-replayable").write_text("Lost, partial or uncertain action; see trace.jsonl\n")
        return
    with Path("actions.tmp").open("x") as actions:
        print(info["header"], file=actions)
        for event in delivered:
            print(event["at_us"], event["action"], file=actions)
        print(info["stop_us"], "end", file=actions)
    Path("actions.tmp").rename("actions.play")


def run(size, audio, info):
    env = os.environ.copy()
    with ExitStack() as owner:
        if audio:
            env["PULSE_SINK"] = owner.enter_context(silent_sink(info))
            env["PULSE_PROP"] = "node.dont-reconnect=true node.dont-fallback=true node.dont-move=true"
        app = subprocess.Popen(["./app"], env=env)
        owner.callback(terminate, app)
        info.update(app_pid=app.pid)
        prepare_window(app, size)
        pad = info["mode"] == "pad"
        if pad != Path("run/pad.sock").is_socket():
            raise RuntimeError("app input channel does not match session mode")
        rec = None
        if audio:
            rec = owner.enter_context(recorder(info))
        TRACE.touch()
        Path("session.json").write_text(json.dumps(info, indent=2) + "\n")
        running(app, "app")
        if STOP.exists():
            raise RuntimeError("startup cancelled")
        Path("display.tmp").write_text(os.environ["DISPLAY"] + "\n")
        Path("display.tmp").rename("display")
        owner.callback(Path("display").unlink, missing_ok=True)
        watch(app, rec, info)


def main(size, record, mode, capture):
    info = {"origin_ns": time.monotonic_ns(), "mode": mode,
            "header": f"handheld-v1 {mode} {size} {os.environ['FYNE_SCALE']} {capture}"}
    try:
        run(size, capture == "audio", info)
        if record:
            finish(info)
    except Exception as exc:
        info["error"] = str(exc)
        Path("incomplete").write_text(f"{exc}\n")
        raise
    finally:
        Path("session.json").write_text(json.dumps(info, indent=2) + "\n")
    Path("incomplete").unlink()


def abort(signum, frame):
    Path("aborted").touch()
    STOP.touch()


if __name__ == "__main__":
    for sig in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP):
        signal.signal(sig, abort)
    main(sys.argv[1], sys.argv[2] == "yes", sys.argv[3], sys.argv[4])
