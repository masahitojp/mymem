"""Single source of truth for mymem semantic version across Python and Go releases."""

MAJOR = 0
MINOR = 1
PATCH = 0
STAGE = "dev"  # "", "dev", "alpha", "beta", "rc"
SERIAL = 0

_PEP440_STAGE = {
    "": "",
    "dev": ".dev",
    "alpha": "a",
    "beta": "b",
    "rc": "rc",
}


def format_versions(major: int, minor: int, patch: int, stage: str, serial: int) -> tuple[str, str]:
    if stage not in _PEP440_STAGE:
        raise ValueError(f"unsupported release stage: {stage!r}")
    base = f"{major}.{minor}.{patch}"
    if stage == "":
        if serial != 0:
            raise ValueError("final releases must have SERIAL = 0")
        return base, f"v{base}"
    if stage == "dev":
        if serial < 0:
            raise ValueError("dev SERIAL must be >= 0")
        return f"{base}.dev{serial}", f"v{base}-dev.{serial}"
    if serial < 1:
        raise ValueError(f"{stage} releases must have SERIAL >= 1")
    return f"{base}{_PEP440_STAGE[stage]}{serial}", f"v{base}-{stage}.{serial}"


PYTHON_VERSION, GIT_TAG = format_versions(MAJOR, MINOR, PATCH, STAGE, SERIAL)
