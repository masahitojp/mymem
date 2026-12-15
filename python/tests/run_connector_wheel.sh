#!/usr/bin/env bash
# Run after the clean, dependency-free smoke test, using setup-python's interpreter.
set -euo pipefail
unset MYMEM_HOST_BINARY PYTHONPATH
python -m venv .venv-connector
py=.venv-connector/bin/python
if [[ -x .venv-connector/Scripts/python.exe ]]; then
  py=.venv-connector/Scripts/python.exe
fi
"$py" -m pip install --no-deps dist/mymem-*.whl
"$py" -m pip install --only-binary=:all: -r python/tests/requirements-connector.txt
# The Linux C extension needs OPENSSL_3.2.0. Load its bundled libraries
# before Python's ssl module can bind the process to the system OpenSSL 3.0.
if [[ $(uname -s) == Linux ]]; then
  vendor=$("$py" -c 'import sysconfig; print(sysconfig.get_path("platlib") + "/mysql/vendor")')
  export LD_LIBRARY_PATH="$vendor${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
fi
"$py" python/tests/connector_account_e2e.py
