#!/usr/bin/env python3
"""Install BlockMemFS, lock hooks, Snapshot/Fork helpers, and WASIX32 sockets into generated code/base."""
from pathlib import Path
import shutil
import sys


def main() -> None:
    if len(sys.argv) != 3:
        raise SystemExit("usage: attach_base.py OVERLAY_DIR GENERATED_BASE_DIR")
    overlay, target = Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve()
    for src in sorted(overlay.glob("*.go")):
        shutil.copy2(src, target / src.name)

    base_go = target / "base.go"
    text = base_go.read_text()
    anchor = "func (w *WasiStubs) releaseRecordLocksLocked(op *wasiOpen) {"
    if text.count(anchor) != 1:
        raise RuntimeError("unexpected generated record-lock release path in base.go")
    hook = """
\tif file, ok := op.f.(*blockMemFile); ok {
\t\tfile.fsys.mu.Lock()
\t\tdelete(file.node.recordOwners, w)
\t\tfile.fsys.mu.Unlock()
\t\treturn
\t}"""
    if hook.strip() not in text:
        text = text.replace(anchor, anchor + hook, 1)

    poll_anchor = """\t\tif op.listener != nil && streamPolled(op.listener) {

\t\t\taddHost(i, probeKey{op: op}, op.listener, hostWantInput)
\t\t\tcontinue
\t\t}"""
    if text.count(poll_anchor) != 1:
        raise RuntimeError("unexpected generated Poll_oneoff listener path in base.go")
    poll_hook = """
\t\tif ws, ok := op.listener.(waitSource); ok {
\t\t\taddEntry(i, probeKey{op: op}, hostWaitFD{source: ws})
\t\t\tcontinue
\t\t}"""
    if poll_hook.strip() not in text:
        text = text.replace(poll_anchor, poll_anchor + poll_hook, 1)

    wait_before = """\tunpark := func() {
\t\tm.Threads.parkMu.Lock()
\t\tdefer m.Threads.parkMu.Unlock()
\t\twaiters := m.Threads.parked[ea]
\t\tfor i, c := range waiters {
\t\t\tif c == ch {
\t\t\t\tm.Threads.parked[ea] = append(waiters[:i], waiters[i+1:]...)
\t\t\t\tbreak
\t\t\t}
\t\t}
\t\tif len(m.Threads.parked[ea]) == 0 {
\t\t\tdelete(m.Threads.parked, ea)
\t\t}
\t}"""
    wait_after = """\tunpark := func() bool {
\t\tm.Threads.parkMu.Lock()
\t\tdefer m.Threads.parkMu.Unlock()
\t\twaiters := m.Threads.parked[ea]
\t\tremoved := false
\t\tfor i, c := range waiters {
\t\t\tif c == ch {
\t\t\t\tm.Threads.parked[ea] = append(waiters[:i], waiters[i+1:]...)
\t\t\t\tremoved = true
\t\t\t\tbreak
\t\t\t}
\t\t}
\t\tif len(m.Threads.parked[ea]) == 0 {
\t\t\tdelete(m.Threads.parked, ea)
\t\t}
\t\treturn removed
\t}"""
    if wait_after not in text:
        if text.count(wait_before) != 1:
            raise RuntimeError("unexpected generated AtomicWait unpark path in base.go")
        text = text.replace(wait_before, wait_after, 1)

    select_before = """\tcase <-timer.C:
\t\tunpark()
\t\treturn 2"""
    select_after = """\tcase <-timer.C:
\t\tif !unpark() {
\t\t\tm.Threads.endIfStopped()
\t\t\treturn 0
\t\t}
\t\treturn 2"""
    if select_after not in text:
        if text.count(select_before) != 1:
            raise RuntimeError("unexpected generated AtomicWait timer select path in base.go")
        text = text.replace(select_before, select_after, 1)

    base_go.write_text(text)


if __name__ == "__main__":
    main()
