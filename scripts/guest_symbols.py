"""Extract Wasm function names without changing the translated guest."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import tempfile


def digest(data):
    return hashlib.sha256(data).hexdigest()


class Reader:
    """Bound each read by its enclosing Wasm section or subsection."""

    def __init__(self, data):
        self.data = memoryview(data)
        self.pos = 0

    def __bool__(self):
        return self.pos < len(self.data)

    def take(self, size):
        start = self.pos
        self.pos += size
        if self.pos > len(self.data):
            raise ValueError("truncated Wasm input")
        return self.data[start:self.pos]

    def u32(self):
        value = 0
        for shift in range(0, 35, 7):
            b = self.take(1)[0]
            value |= (b & 127) << shift
            if b < 128 and value < 2**32:
                return value
        raise ValueError("invalid u32 LEB128")

    def string(self):
        return bytes(self.take(self.u32())).decode("utf-8")

    def sections(self):
        while self:
            tag = self.take(1)[0]
            yield tag, Reader(self.take(self.u32()))


def extract(data):
    wasm = Reader(data)
    if wasm.take(8) != b"\0asm\1\0\0\0":
        raise ValueError("expected Wasm version 1")
    names = {}
    found = False
    for kind, section in wasm.sections():
        if kind != 0 or section.string() != "name":
            continue
        for tag, sub in section.sections():
            if tag != 1:
                continue
            if found:
                raise ValueError("duplicate function name subsection")
            found = True
            for _ in range(sub.u32()):
                index = sub.u32()
                if index in names:
                    raise ValueError(f"duplicate function index {index}")
                names[index] = sub.string()
            if sub:
                raise ValueError("trailing bytes in function names")
    if not names:
        raise ValueError("missing Wasm function names")
    return {"version": 1, "guest_sha256": digest(data), "functions": sorted(names.items())}


def load_map(data):
    obj = json.loads(data)
    if (not isinstance(obj, dict) or type(obj.get("version")) is not int or obj["version"] != 1
            or not isinstance(obj.get("guest_sha256"), str)
            or not re.fullmatch("[0-9a-f]{64}", obj["guest_sha256"])
            or not isinstance(obj.get("functions"), list) or not obj["functions"]):
        raise ValueError("invalid or unsupported function map")
    names = {}
    for pair in obj["functions"]:
        if (not isinstance(pair, list) or len(pair) != 2 or type(pair[0]) is not int
                or not 0 <= pair[0] < 2**32 or pair[0] in names or not isinstance(pair[1], str)):
            raise ValueError("invalid function map entry")
        names[pair[0]] = pair[1]
    return obj["guest_sha256"], names


def publish(path, data):
    path.parent.mkdir(parents=True, exist_ok=True)
    fd, tmp = tempfile.mkstemp(dir=path.parent)
    try:
        with os.fdopen(fd, "wb") as f:
            f.write(data)
        os.replace(tmp, path)
    finally:
        Path(tmp).unlink(missing_ok=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("guest", type=Path)
    parser.add_argument("--out", required=True, type=Path)
    parser.add_argument("--expected-sha256")
    args = parser.parse_args()
    try:
        if args.out.resolve() == args.guest.resolve():
            raise ValueError("output must differ from guest")
        obj = extract(args.guest.read_bytes())
        if args.expected_sha256 and obj["guest_sha256"] != args.expected_sha256:
            raise ValueError("guest changed during translation")
        publish(args.out, (json.dumps(obj, separators=(",", ":")) + "\n").encode())
    except (ValueError, OSError) as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
