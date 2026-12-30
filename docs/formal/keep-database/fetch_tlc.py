"""Fetch the current TLC asset for the selected release, verified against GitHub."""

import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys

RELEASES = "https://api.github.com/repos/tlaplus/tlaplus/releases"
TAG = "v1.8.0"


def download(url, accept):
    return subprocess.check_output([
        "curl", "--proto", "=https", "--proto-redir", "=https", "-fsSL",
        "--connect-timeout", "10", "--max-time", "30", "--retry", "2",
        "--retry-max-time", "60", "-H", f"Accept: {accept}", url,
    ])


def fetch(destination):
    release = json.loads(download(f"{RELEASES}/tags/{TAG}", "application/vnd.github+json"))
    if release.get("tag_name") != TAG:
        raise ValueError(f"expected release {TAG}")
    jars = [a for a in release["assets"] if a["name"] == "tla2tools.jar"]
    if len(jars) != 1 or jars[0].get("state") != "uploaded":
        raise ValueError(f"{TAG}: expected one uploaded tla2tools.jar")
    asset = jars[0]
    asset_id, digest = asset.get("id"), asset.get("digest")
    if type(asset_id) is not int or asset_id <= 0:
        raise ValueError(f"{TAG}: invalid asset ID")
    if not isinstance(digest, str) or not re.fullmatch(r"sha256:[a-f0-9]{64}", digest):
        raise ValueError(f"{TAG} asset {asset_id}: missing or invalid SHA-256")

    # A replacement under the same tag gets a new ID. Never follow it by name.
    url = f"{RELEASES}/assets/{asset_id}"
    print(f"TLC {TAG} {url} expected {digest}", flush=True)
    jar = download(url, "application/octet-stream")
    actual = "sha256:" + hashlib.sha256(jar).hexdigest()
    if actual != digest:
        raise ValueError(f"{url}: expected {digest}, received {actual}")
    print(f"Verified {actual}")
    destination.write_bytes(jar)


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit("usage: python3 fetch_tlc.py DESTINATION")
    try:
        fetch(Path(sys.argv[1]))
    except (OSError, ValueError, KeyError, subprocess.CalledProcessError) as exc:
        sys.exit(f"TLC acquisition failed: {exc}")
