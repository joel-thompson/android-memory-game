"""Drive the private display and optional virtual controller created by scripts/ui."""

import fcntl
import json
import os
import re
import signal
import socket
import sys
import tempfile
import time
from pathlib import Path
from typing import cast

from PIL import ImageGrab
from Xlib import XK, X, display, error
from Xlib.xobject.drawable import Window

KEYS = {
    "Up": "Up", "Down": "Down", "Left": "Left", "Right": "Right",
    "A": "a", "B": "b", "X": "x", "Y": "y", "L2": "z",
    "Start": "F1", "Select": "F2",
}


def number(text: str, low: int, high: int) -> int:
    if re.fullmatch(r"[0-9]+", text):
        value = int(text)
        if low <= value <= high:
            return value
    raise ValueError(f"expected an integer in {low}..{high}")


def stdin_actions():
    for line in sys.stdin:
        if not line.lstrip().startswith("#"):
            yield from line.split()


class Player:
    def __init__(self, session: Path):
        self.session = session
        self.check_active()
        self.name = (session / "display").read_text().strip()
        if not re.fullmatch(r":[0-9]+", self.name):
            raise ValueError("invalid private display")
        os.environ.update(DISPLAY=self.name, XAUTHORITY=str(session / "auth"))
        self.x = display.Display(self.name)
        self.screen = self.x.screen()
        window_id = int((session / "window").read_text())
        self.window: Window = cast(Window, self.x.create_resource_object("window", window_id))
        metadata = session / "session.json"
        try:
            self.info = json.loads(metadata.read_text())
        except (OSError, json.JSONDecodeError) as exc:
            raise ValueError("invalid session metadata") from exc
        self.pad = self.info["mode"] == "pad"
        self.dispatched: bool = False
        self.reports: list[dict[str, object]] = []

    def check_active(self):
        s = self.session
        if (
            s.is_symlink() or s.stat().st_uid != os.geteuid()
            or (s / "stop").exists() or (s / "ended").exists()
            or not (s / "display").is_file() or not (s / "auth").stat().st_size
        ):
            raise ValueError("session is not active")

    def wait(self, ms: float):
        # A stop in another terminal must also interrupt a long hold.
        end = time.monotonic() + ms / 1000
        while (left := end - time.monotonic()) > 0:
            time.sleep(min(left, 0.2))
            self.check_active()

    def held_codes(self):
        # Ask X, not a per-command or on-disk copy of the keyboard state.
        bits = self.x.query_keymap()
        return {code for code in range(256) if bits[code // 8] & (1 << (code % 8))}

    def keycode(self, symbol: str):
        sym = XK.string_to_keysym(symbol)
        return self.x.keysym_to_keycode(sym) if sym else 0

    def raw_key(self, combo: str):
        if self.pad:
            raise ValueError("raw desktop keys are unavailable in pad mode")
        # Resolve and send exactly the same X keycodes. xdotool also accepts
        # numeric aliases and can send a valid prefix before rejecting the rest.
        aliases = {"ctrl": "Control_L", "alt": "Alt_L", "shift": "Shift_L", "super": "Super_L"}
        codes = []
        down = self.held_codes()
        for name in combo.split("+"):
            if not re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", name):
                raise ValueError("expected named X keysyms, not numeric keycodes")
            # Digit5 names the top row, KP_5 the keypad. Never accept raw keycodes.
            symbol = name[-1] if re.fullmatch(r"Digit[0-9]", name) else aliases.get(name, name)
            code = self.keycode(symbol)
            if not code or code in codes or code in down:
                raise ValueError(f"unknown, repeated or held key {name!r}")
            codes.append(code)
        self.desktop_edges(codes, "tap", 0)

    def report(self, raw: str):
        # One packet in each direction. Silence is a successful reply with no
        # messages, not an absent acknowledgement. Never retry a timed-out edge.
        packet = raw.encode()
        if len(packet) >= 128:
            raise ValueError("pad report too long")
        with socket.socket(socket.AF_UNIX, socket.SOCK_SEQPACKET) as pad:
            pad.settimeout(3)
            pad.connect(str(self.session / "run/pad.sock"))
            report: dict[str, object] = {"raw": raw, "at_us": self.elapsed_us()}
            self.reports.append(report)
            previous = self.dispatched
            self.dispatched = True  # Even a timeout may mean the receiver acted.
            pad.sendall(packet)
            reply = pad.recv(256).decode().split()
            if reply == ["invalid", "pad", "report"]:
                self.dispatched = previous
            if not reply or reply[0] != "ok":
                raise ValueError(" ".join(reply) or "pad closed without acknowledgement")
            report.update(messages=reply[1:], ack_us=self.elapsed_us())

    def buttons(self, names: list[str], mode="tap", ms=0):
        if self.pad:
            if len(set(names)) != len(names) or any(k not in KEYS for k in names):
                raise ValueError("expected distinct physical buttons")
            # Unlike X, allow duplicate downs and stray ups to reach the recognizer.
            if mode != "release":
                for name in names:
                    self.report("press:" + name)
            if ms:
                self.wait(ms)
            if mode != "press":
                for name in reversed(names):
                    self.report("release:" + name)
            return

        # Validate the entire combination before touching any key.
        down = self.held_codes()
        codes = []
        for name in names:
            if name not in KEYS:
                raise ValueError(f"unknown button {name!r}")
            code = self.keycode(KEYS[name])
            if not code or code in codes:
                raise ValueError(f"unmapped or repeated button {name!r}")
            if mode == "release" and code not in down:
                raise ValueError(f"{name} is not held")
            if mode != "release" and code in down:
                raise ValueError(f"{name} is already held")
            codes.append(code)

        self.desktop_edges(codes, mode, ms)

    def desktop_edges(self, codes, mode, ms):
        self.dispatched = True
        if mode != "release":
            for code in codes:
                self.x.xtest_fake_input(X.KeyPress, code)
            self.x.sync()
        if ms:
            self.wait(ms)
        if mode != "press":
            for code in reversed(codes):
                self.x.xtest_fake_input(X.KeyRelease, code)
            self.x.sync()
            # Separate fresh taps of the same key from desktop autorepeat.
            time.sleep(0.03)

    def capture(self, label):
        capture = self.elapsed_us()
        image = ImageGrab.grab(xdisplay=self.name)
        with tempfile.NamedTemporaryFile(
            dir=self.session, prefix=label + "-", suffix=".png", delete=False
        ) as f:
            image.save(f, "PNG")
        print(f.name, flush=True)
        return {"capture_us": capture, "png": Path(f.name).name}

    def burst(self, label, ms):
        # Sample immediately, then at 100 ms deadlines. Skip missed deadlines,
        # never queue screenshots or retain full-resolution images in memory.
        frames = []
        start = self.elapsed_us()
        for tick in range(0, ms, 100):
            if tick:
                delay = tick - (self.elapsed_us() - start) / 1000
                if delay < 0:
                    continue
                self.wait(delay)
            frames.append(self.capture(f"{label}-{len(frames)+1:02}"))
        self.wait(ms - (self.elapsed_us() - start) / 1000)
        return {"frames": frames}

    def act(self, action: str):
        self.check_active()
        if not action or action.split() != [action]:
            raise ValueError("expected a single action")
        match action.split(":"):
            case ["press" | "release" as edge, name]:
                self.buttons([name], edge)
            case ["repeat" | "cancel" | "motion" | "pad", *_] if self.pad:
                self.report(action)
            case ["background" | "foreground"] if self.pad:
                self.report(action)
            case ["hold", name, ms]:
                self.buttons([name], ms=number(ms, 1, 60000))
            case ["wait", ms]:
                self.wait(number(ms, 1, 60000))
            case ["shot", label] | ["burst", label, _]:
                if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_-]{0,63}", label):
                    raise ValueError("invalid screenshot label")
                if action.startswith("burst:"):
                    return self.burst(label, number(action.split(":")[2], 100, 3000))
                self.wait(150)
                return self.capture(label)
            case ["key", combo]:
                self.raw_key(combo)
            case ["click", x, y]:
                x = number(x, 0, self.screen.width_in_pixels - 1)
                y = number(y, 0, self.screen.height_in_pixels - 1)
                self.dispatched = True
                self.x.xtest_fake_input(X.MotionNotify, x=x, y=y)
                self.x.xtest_fake_input(X.ButtonPress, 1)
                self.x.xtest_fake_input(X.ButtonRelease, 1)
                self.x.sync()
            case ["blur" | "focus"]:
                target = self.screen.root if action == "blur" else self.window
                self.dispatched = True
                self.x.set_input_focus(target.id, X.RevertToParent, X.CurrentTime)
                if self.x.get_input_focus().focus != target:
                    raise ValueError("could not change focus")
            case [combo]:
                self.buttons(combo.split("+"))
            case _:
                raise ValueError("invalid action")

    def elapsed_us(self):
        return (time.monotonic_ns() - self.info["origin_ns"]) // 1000

    def perform(self, action, due_us=None):
        # Lock one action, never the gap while reading stdin or inspecting a screen.
        with (self.session / "trace.jsonl").open("a") as trace:
            try:
                fcntl.flock(trace, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError as exc:
                raise ValueError("another action is in progress") from exc
            self.check_active()
            # SIGKILL or a failed trace write must not silently lose an input.
            pending = self.session / "inflight"
            if pending.exists():
                raise ValueError("previous action lost; stop and start a fresh session")
            self.dispatched = False
            at = self.elapsed_us()
            event = {"at_us": at, "action": action}
            with pending.open("x") as marker:
                print(json.dumps(event), file=marker)
            if self.pad:
                self.reports = event["reports"] = []
            if due_us is not None:
                event["drift_us"] = at - due_us
            try:
                event.update(self.act(action) or {})
            except (Exception, KeyboardInterrupt) as exc:
                event["error"] = str(exc) or type(exc).__name__
                event["delivery"] = "uncertain" if self.dispatched else "rejected"
                raise
            finally:
                event["end_us"] = self.elapsed_us()
                print(json.dumps(event), file=trace, flush=True)
                pending.unlink()
            return event.get("drift_us", 0)

    def replay(self, path):
        with Path(path).open() as actions:
            header = actions.readline().rstrip("\n")
            geometry = self.window.get_geometry()
            if (header != self.info["header"]
                    or header.split()[2] != f"{geometry.width}x{geometry.height}"):
                raise ValueError("incompatible recording mode, size, scale or audio")
            ended = False
            base = None
            previous = worst = 0
            for line_no, line in enumerate(actions, start=2):
                try:
                    if ended:
                        raise ValueError("actions after end")
                    timestamp, action = line.split()
                    # At most 30 minutes of play plus the startup timeout.
                    previous = number(timestamp, previous, 1_830_000_000)
                    # Absolute deadlines relative to the first action. Holds, waits and
                    # PNG encoding already consumed part (or all) of the next gap.
                    if base is None:
                        base = self.elapsed_us() - previous
                    due = base + previous
                    self.wait((due - self.elapsed_us()) / 1000)
                    if action == "end":
                        ended = True
                    else:
                        worst = max(worst, abs(self.perform(action, due)))
                except ValueError as exc:
                    raise ValueError(f"{path}:{line_no}: {line.strip()!r}: {exc}") from exc
            if not ended:
                raise ValueError("truncated recording: missing end")
        print(f"Max replay action drift: {worst / 1000:.2f} ms", file=sys.stderr)


def interrupt(signum, frame):
    raise KeyboardInterrupt


def main(command: str, directory: str, *args: str):
    for sig in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP):
        signal.signal(sig, interrupt)
    action = command
    try:
        player = Player(Path(directory))
        if command == "replay":
            player.replay(args[0])
            return
        if command == "shot":
            args = ("shot:shot",)
        elif command in ("key", "click"):
            args = (":".join((command, *args)),)
        for action in args or stdin_actions():
            player.perform(action)
    except KeyboardInterrupt:
        sys.exit(f"Interrupted during {action!r}; keys may still be down. "
                 f"Abort without releasing: scripts/ui stop {directory}")
    except (ValueError, OSError, error.DisplayError, error.XError,
            error.ConnectionClosedError) as exc:
        sys.exit(f"{action!r}: {exc}")


if __name__ == "__main__":
    main(*sys.argv[1:])
