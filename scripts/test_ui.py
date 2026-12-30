"""Offline harness regressions. Run with /usr/bin/python3 -I scripts/test_ui.py."""

import json
import math
import os
import runpy
import secrets
import shutil
import sys
import tempfile
import time
import unittest
import wave
from array import array
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
from unittest.mock import Mock, patch

from PIL import Image
from Xlib import X

SCRIPTS = Path(__file__).resolve().parent
Player = runpy.run_path(str(SCRIPTS / 'ui-play.py'))['Player']
owner = runpy.run_path(str(SCRIPTS / 'ui-session.py'))
evidence = runpy.run_path(str(SCRIPTS / 'ui-evidence.py'))
HEADER = 'handheld-v1 desktop 620x400 1 silent'


class WindowStartup(unittest.TestCase):
    small = (0, 0, 620, 400)
    large = (0, 0, 640, 480)

    def __init__(self, methodName: str = 'runTest'):
        super().__init__(methodName)
        self.app = Mock(pid=123)
        self.app.poll.return_value = None
        self.now = 0.0
        self.reads: list[float] = []
        self.resizes: list[list[str]] = []

    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.addCleanup(os.chdir, Path.cwd())
        os.chdir(tmp.name)

    def prepare(self, *samples, on_wait=None):
        # Replay X observations on a fake clock, repeating the final geometry.
        observations = iter(samples)

        def xdo(cmd, **kwargs):
            if cmd[1] == 'search':
                return Mock(stdout='42\n')
            if cmd[1] == 'getwindowgeometry':
                x, y, width, height = next(observations, samples[-1])
                self.reads.append(self.now)
                return Mock(stdout=f'WINDOW=42\nX={x}\nY={y}\nWIDTH={width}\nHEIGHT={height}\nSCREEN=0\n')
            if 'windowsize' in cmd:
                self.resizes.append(cmd[1:])
            return Mock()

        def sleep(delay):
            self.now += delay
            self.assertLess(self.now, 30, 'launcher would have given up')
            if on_wait:
                on_wait()

        prepare = owner['prepare_window']
        clock = Mock(monotonic=lambda: self.now, sleep=sleep)
        with (patch.dict(prepare.__globals__, time=clock), patch('subprocess.run', side_effect=xdo),
              redirect_stdout(StringIO())):
            prepare(self.app, '620x400')

    def test_late_resize_restarts_settling(self):
        self.prepare(self.large, self.small, self.small, self.large, self.small)
        request = ['windowmove', '42', '0', '0', 'windowsize', '42', '620', '400']
        self.assertEqual(self.resizes, [request, request])
        self.assertGreaterEqual(self.reads[-1] - self.reads[4], .5)
        self.assertEqual(Path('window').read_text(), '42')

    def test_stable_window_needs_no_resize(self):
        self.prepare(self.small)
        self.assertEqual(self.resizes, [])
        self.assertGreaterEqual(self.reads[-1] - self.reads[0], .5)
        self.assertEqual(Path('window').read_text(), '42')

    def test_offset_window_times_out_with_geometry(self):
        with self.assertRaisesRegex(RuntimeError, r'requested 620x400 at 0,0.*observed 620x400 at 5,0'):
            self.prepare((5, 0, 620, 400))
        self.assertGreater(len(self.reads), 1)
        self.assertFalse(Path('window').exists())

    def test_cancel_while_settling(self):
        with self.assertRaisesRegex(RuntimeError, 'startup cancelled'):
            self.prepare(self.small, on_wait=Path('stop').touch)
        self.assertFalse(Path('window').exists())

    def test_app_exit_while_settling(self):
        self.app.poll.side_effect = lambda: 1 if self.now else None
        self.app.returncode = 1
        with self.assertRaisesRegex(RuntimeError, 'app exited early'):
            self.prepare(self.small)
        self.assertFalse(Path('window').exists())


class Capture(unittest.TestCase):
    def __init__(self, methodName: str = 'runTest'):
        super().__init__(methodName)
        self.path = Path('/tmp') / ('fyne-ui.' + secrets.token_hex(4))  # noqa: S108
        self.player = Player.__new__(Player)

    def setUp(self):
        self.path.mkdir(mode=0o700)
        self.addCleanup(shutil.rmtree, self.path, ignore_errors=True)
        self.addCleanup(os.chdir, Path.cwd())
        os.chdir(self.path)
        self.player.session = self.path
        self.player.check_active = Mock()
        self.player.info = {'origin_ns': time.monotonic_ns(), 'header': HEADER}
        self.player.pad = False
        self.player.x = Mock()
        self.player.x.query_keymap.return_value = bytes(32)
        self.player.x.keysym_to_keycode.side_effect = lambda sym: {98: 56, 66: 56, 65363: 114}.get(sym, 0)
        self.player.window = Mock()
        self.player.window.get_geometry.return_value = Mock(width=620, height=400)
        self.player.wait = Mock()

    def finish(self):
        owner['finish']({'header': HEADER, 'stop_us': 9000000})

    def test_rejected_actions_do_not_dispatch(self):
        held = bytearray(32)
        held[7] = 1  # B is keycode 56.
        self.player.x.query_keymap.return_value = held
        for action in ('key:56', 'key:Right+NoSuchKeyHere', 'key:Right+B', 'Right+B',
                       'release:Right', 'wait:0', 'burst:bad:3001', 'A\nB'):
            with self.assertRaises(ValueError, msg=action):
                self.player.perform(action)
        self.player.x.xtest_fake_input.assert_not_called()
        self.player.perform('key:Right')
        self.assertEqual([c.args for c in self.player.x.xtest_fake_input.call_args_list],
                         [(X.KeyPress, 114), (X.KeyRelease, 114)])
        self.finish()
        rows = Path('actions.play').read_text().splitlines()
        self.assertEqual(len(rows), 3)
        self.assertTrue(rows[1].endswith(' key:Right'))
        self.assertEqual(rows[-1], '9000000 end')

    def test_number_row_uses_named_keys(self):
        self.player.x.keysym_to_keycode.side_effect = lambda sym: {ord('5'): 14}.get(sym, 0)
        for name in ('5', 'Digit55'):
            with self.assertRaises(ValueError):
                self.player.perform('key:' + name)
        self.player.perform('key:Digit5')
        self.assertEqual([c.args for c in self.player.x.xtest_fake_input.call_args_list],
                         [(X.KeyPress, 14), (X.KeyRelease, 14)])

    def test_interrupted_hold_does_not_release_or_generate_replay(self):
        self.player.wait.side_effect = KeyboardInterrupt
        with self.assertRaises(KeyboardInterrupt):
            self.player.perform('hold:B:5000')
        self.player.x.xtest_fake_input.assert_called_once_with(X.KeyPress, 56)
        self.player.perform('Right')
        self.finish()
        self.assertTrue(Path('non-replayable').exists())
        self.assertFalse(Path('actions.play').exists())
        self.assertIn('uncertain', Path('trace.jsonl').read_text())

    def test_unacknowledged_pad_edge_is_not_replayable(self):
        self.player.pad = True
        with patch('socket.socket') as connection:
            pad = connection.return_value.__enter__.return_value
            pad.recv.side_effect = [b'ok F10', TimeoutError()]
            with self.assertRaises(TimeoutError):
                self.player.perform('L2+B')
        self.finish()
        self.assertEqual(pad.sendall.call_count, 2)
        self.assertIn('F10', Path('trace.jsonl').read_text())
        self.assertTrue(Path('non-replayable').exists())
        self.assertFalse(Path('actions.play').exists())

    def test_lost_reader_leaves_marker(self):
        Path('inflight').touch()
        with self.assertRaisesRegex(ValueError, 'previous action'):
            self.player.perform('A')
        self.finish()
        self.assertFalse(Path('actions.play').exists())

    def test_trailer_waits_without_inventing_an_input(self):
        self.player.elapsed_us = Mock(return_value=1000)
        self.player.perform = Mock(return_value=0)
        data = HEADER + '\n540000 Select\n'
        Path('actions.play').write_text(data + '2290000 end\n')
        self.player.replay('actions.play')
        self.player.perform.assert_called_once_with('Select', 1000)
        self.player.wait.assert_called_with(1750)
        for tail in ('', '100 end\n', '900000 end\n910000 A\n'):
            Path('actions.play').write_text(data + tail)
            with self.assertRaises(ValueError):
                self.player.replay('actions.play')

    def test_mismatched_recording_fails_before_dispatch(self):
        self.player.perform = Mock()
        for header in (HEADER.replace("silent", "audio"), HEADER.replace("desktop", "pad")):
            Path('other.play').write_text(header + '\n1000 A\n2000 end\n')
            with self.assertRaisesRegex(ValueError, 'incompatible'):
                self.player.replay('other.play')
        self.player.perform.assert_not_called()

    def test_slow_capture_does_not_queue_burst_frames(self):
        self.player.capture = Mock()
        self.player.elapsed_us = Mock(side_effect=[0, 175000, 175000, 230000])
        self.player.burst('preview', 250)
        self.assertEqual([c.args for c in self.player.capture.call_args_list],
                         [('preview-01',), ('preview-02',)])
        self.assertEqual([c.args for c in self.player.wait.call_args_list], [(25,), (20,)])

    def test_comparison_checks_messages_and_pixels_not_only_action_names(self):
        def sample(color, messages):
            frame = {'png': color + '.png'}
            Image.new('RGB', (3, 2), color).save(frame['png'])
            event = {'action': 'B', 'frames': [frame],
                     'reports': [{'raw': 'release:B', 'messages': messages}]}
            return self.path, [event], None, 0
        out = StringIO()
        with redirect_stdout(out):
            evidence['compare'](sample('blue', ['F4']), sample('black', []))
        self.assertIn('reports/messages differ', out.getvalue())
        self.assertIn('100.000% pixels changed', out.getvalue())

    def test_early_app_exit_marks_visual_session_incomplete(self):
        failure = Mock(side_effect=RuntimeError('app exited early'))
        with (patch.dict(os.environ, FYNE_SCALE='2'),
              patch.dict(owner['main'].__globals__, run=failure),
              self.assertRaisesRegex(RuntimeError, 'exited early')):
            owner['main']('1280x960', False, 'desktop', 'silent')
        self.assertIn('app exited early', Path('incomplete').read_text())

    def test_cleanup_requires_explicit_finished_owned_session(self):
        clean = evidence['clean']
        Path('stop').touch()
        Path('session.log').touch()
        os.chdir(self.path.parent)
        with self.assertRaises(ValueError):
            clean(self.path, True)
        (self.path / 'ended').touch()
        link = self.path / 'audio.wav'
        link.symlink_to('session.log')
        with self.assertRaises(ValueError):
            clean(self.path, True)
        link.unlink()
        clean(self.path)
        self.assertTrue(self.path.exists())
        clean(self.path, True)
        self.assertFalse(self.path.exists())

    def test_audio_windows_and_silence(self):
        note = array('h', (int(2800 * math.sin(2*math.pi*523*i/48000)) for i in range(4800)))
        if sys.byteorder != 'little':
            note.byteswap()
        with wave.open('audio.wav', 'wb') as wav:
            wav.setparams((1, 2, 48000, 0, 'NONE', ''))
            wav.writeframes(bytes(9600) + note.tobytes() + bytes(19200) + note.tobytes())
        duration, peak, attacks = evidence['analyze']('audio.wav')
        self.assertEqual(duration, .5)
        self.assertAlmostEqual(peak, 2800, delta=1)
        self.assertEqual(attacks, [(.1, .2), (.4, .5)])


class Recipes(unittest.TestCase):
    def test_index_covers_named_checkpoints(self):
        cases = SCRIPTS.parent / 'playtests'
        index = (cases / 'README.md').read_text().splitlines()
        for recipe in cases.glob('*.play'):
            with self.subTest(recipe=recipe.name):
                rows = [line for line in index if f"({recipe.name})" in line]
                self.assertTrue(rows, "unindexed recipe")
                labels = [token.split(':')[1] for line in recipe.read_text().splitlines()
                          if not line.lstrip().startswith('#') for token in line.split()
                          if token.startswith(('shot:', 'burst:'))]
                self.assertTrue(labels, "no checkpoint")
                for label in labels:
                    self.assertIn(f"`{label}`", ' '.join(rows))

    def test_inspection_rejects_damaged_trace(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            (directory / 'ended').touch()
            (directory / 'session.json').write_text(json.dumps({'header': 'handheld-v1 pad 620x400 1 silent'}))
            (directory / 'trace.jsonl').write_text('{bad trace')
            with self.assertRaisesRegex(ValueError, 'damaged'):
                evidence['inspect'](directory)


if __name__ == '__main__':
    unittest.main()
