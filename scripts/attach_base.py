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

    base_go.write_text(text)


if __name__ == "__main__":
    main()
