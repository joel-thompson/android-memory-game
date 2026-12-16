"""Inspect stopped handheld captures without an X server or Pulse connection."""

import argparse
import json
import os
import re
import sys
import wave
from array import array
from itertools import zip_longest
from pathlib import Path

from PIL import Image, ImageChops

# Explicit paths only. Never recurse, follow links, or remove unexpected files.
ARTIFACTS = {"ended", "stop", "aborted", "incomplete", "non-replayable", "inflight",
             "session.json", "session.log", "audio.wav", "actions.play", "actions.tmp", "trace.jsonl"}


def clean(directory, delete=False):
    # Match the launcher's fixed parent, never TMPDIR or a resolved symlink.
    if (directory.parent != Path('/tmp')  # noqa: S108
            or not re.fullmatch(r"fyne-ui\.[a-zA-Z0-9]{8}", directory.name)
            or directory.is_symlink() or directory.stat().st_uid != os.geteuid()
            or directory.stat().st_mode & 0o077):
        raise ValueError(f"not an owned private session: {directory}")
    files = list(directory.iterdir())
    names = {p.name for p in files}
    if not {"ended", "session.log"} <= names or not names.intersection({"stop", "incomplete"}):
        raise ValueError(f"missing shutdown markers: {directory}")
    for p in files:
        if (p.is_symlink() or not p.is_file() or p.stat().st_uid != os.geteuid()
                or not (p.name in ARTIFACTS or re.fullmatch(
                    r"(?:sheet-\d+|[A-Za-z0-9][\w-]{0,66}-[a-z0-9_]{8})\.png", p.name, re.ASCII))):
            raise ValueError(f"unexpected file; refusing cleanup: {p}")
    size = sum(p.stat().st_size for p in files)
    if delete:
        for p in files:
            p.unlink()
        directory.rmdir()
    print(f"{'Removed' if delete else 'Would remove'} {directory} ({size:,} bytes)")


def analyze(path):
    """Scan 10 ms windows with bounded memory. Require 30 ms quiet between attacks."""
    peak = count = end = 0
    attacks = []
    start = None
    with wave.open(str(path)) as wav:
        if wav.getparams()[:3] != (1, 2, 48000):
            raise ValueError("expected mono signed 16-bit 48 kHz PCM")
        while True:
            block = array('h', wav.readframes(480))
            if sys.byteorder != 'little':
                block.byteswap()
            amplitude = max(max(block), -min(block)) if block else 0
            if amplitude > 16:
                if start is None:
                    start = count
                end = count + len(block)
            if block:
                peak = max(peak, amplitude)
                count += len(block)
            if start is not None:
                if not block or count - end >= 1440:
                    attacks.append((start / 48000, end / 48000))
                    start = None
            if not block:
                break
        if not count or count != wav.getnframes():
            raise ValueError("empty or truncated PCM")
    return count / 48000, peak, attacks


def frames(event):
    return [event] if 'png' in event else event.get('frames', [])


def show_audio(duration, peak, attacks):
    print(f"  WAV {duration:.3f}s | peak {peak}/32768 | {len(attacks)} isolated attacks")
    previous = None
    cursor = 0
    for start, end in attacks:
        if start > cursor:
            print(f"  quiet {cursor:.3f}..{start:.3f}s")
        gap = '' if previous is None else f"  spacing {start-previous:.3f}s"
        print(f"  signal {start:.3f}..{end:.3f}s{gap}")
        cursor, previous = end, start
    if duration > cursor:
        print(f"  quiet {cursor:.3f}..{duration:.3f}s")


def inspect(directory):
    if not (directory / 'ended').is_file():
        raise ValueError(f"stop the session first: {directory}")
    print(directory)
    for name in ('incomplete', 'non-replayable'):
        marker = directory / name
        if marker.exists():
            print(f"  {name}: {marker.read_text().strip()}")
    pending = directory / 'inflight'
    if pending.exists():
        print(f"  lost action (delivery unknown): {pending.read_text().strip() or '?'}")
    try:
        info = json.loads((directory / 'session.json').read_text())
        events = [json.loads(line) for line in (directory / 'trace.jsonl').read_text().splitlines()]
    except (OSError, json.JSONDecodeError) as exc:
        raise ValueError(f"missing or damaged session metadata/trace: {directory}") from exc
    origin = info.get('audio_start_us', 0)
    drift = max((abs(e['drift_us']) for e in events if 'drift_us' in e), default=None)
    timing = '' if drift is None else f' | max drift {drift/1000:.2f} ms'
    print(f"  {info['header']} | {len(events)} traced attempts{timing}")
    print('  approximate WAV seconds' if origin else '  session seconds')
    for e in events:
        messages = ['+'.join(r['messages']) or '-' if 'messages' in r else '?'
                    for r in e.get('reports', [])]
        result = ' / '.join(messages)
        if 'error' in e:
            result += f" {e.get('delivery', 'unknown')}: {e['error']}"
        print(f"  {(e['at_us']-origin)/1e6:8.3f}  {e['action']}  {result}")
        for f in frames(e):
            print(f"  {(f['capture_us']-origin)/1e6:8.3f}    {f['png']}")
    if 'stop_us' in info:
        print(f"  {(info['stop_us']-origin)/1e6:8.3f}  session stop")
    audio = None
    if (directory / 'audio.wav').is_file():
        audio = analyze(directory / 'audio.wav')
        show_audio(*audio)
    return directory, [e for e in events if e.get('delivery') != 'rejected'], audio, origin


def pixels(directory, frame):
    name = frame['png']
    if Path(name).name != name or (directory / name).is_symlink():
        raise ValueError('invalid frame path')
    with Image.open(directory / name) as image:
        return image.convert('RGB')


def compare(first, second):
    left, original, a, a0 = first
    right, replay, b, b0 = second
    print('Comparison (timing and image differences are not pass/fail):')
    for n, (x, y) in enumerate(zip_longest(original, replay), 1):
        if not x or not y or x['action'] != y['action']:
            print(f"  #{n}: action mismatch: {(x or {}).get('action')} vs {(y or {}).get('action')}")
            continue
        def reports(e):
            return [(r['raw'], r.get('messages')) for r in e.get('reports', [])]
        if reports(x) != reports(y):
            print(f"  #{n} {x['action']}: controller reports/messages differ")
        for lframe, rframe in zip_longest(frames(x), frames(y)):
            if not lframe or not rframe:
                print(f"  #{n} {x['action']}: unmatched frame")
                continue
            li, ri = pixels(left, lframe), pixels(right, rframe)
            if li.size != ri.size:
                print(f"  #{n} {x['action']}: frame sizes differ")
                continue
            rgb = ImageChops.difference(li, ri).split()
            mask = ImageChops.lighter(ImageChops.lighter(rgb[0], rgb[1]), rgb[2])
            changed = 1 - mask.histogram()[0] / (li.width * li.height)
            print(f"  #{n} {lframe['png']}: {changed:.3%} pixels changed")
    if a and b and original and replay:
        # Align to first input, not recorder startup (which varies per run).
        ta, tb = (original[0]['at_us'] - a0)/1e6, (replay[0]['at_us'] - b0)/1e6
        print(f"  Δ duration from first input {b[0]-tb-a[0]+ta:+.3f}s; Δ peak {b[1]-a[1]:+d}; "
              f"attacks {len(a[2])} vs {len(b[2])}")
        for i, (x, y) in enumerate(zip(a[2], b[2], strict=False), 1):
            print(f"  attack {i}: Δ onset {y[0]-tb-x[0]+ta:+.3f}s, Δ end {y[1]-tb-x[1]+ta:+.3f}s")


def main():
    parser = argparse.ArgumentParser(prog='ui')
    commands = parser.add_subparsers(required=True, dest='command')
    view = commands.add_parser('inspect')
    view.add_argument('session', type=Path)
    view.add_argument('replay', type=Path, nargs='?')
    cleanup = commands.add_parser('clean')
    cleanup.add_argument('--delete', action='store_true')
    cleanup.add_argument('sessions', type=Path, nargs='+')
    args = parser.parse_args()
    try:
        if args.command == 'clean':
            for session in args.sessions:
                clean(session, args.delete)
        else:
            first = inspect(args.session)
            if args.replay:
                compare(first, inspect(args.replay))
    except (OSError, ValueError, wave.Error, KeyError, EOFError) as exc:
        sys.exit(f"Cannot {args.command}: {exc}")


if __name__ == '__main__':
    main()
