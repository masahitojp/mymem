# Fresh TLS connections

Build the baseline and candidate with the same Go toolchain, without CPU
profiling. Run from the repository root. Use the Connector/Python environment
from section 5 of docs/building.md. The script uses Unix ps for host CPU time.

```bash
export PYTHONPATH=python
py=build/connector/bin/python
"$py" benchmarks/tls-connect/compare.py build/base build/hot
"$py" benchmarks/tls-connect/compare.py build/base build/hot --reverse
```

Add `--workers 8` for a short CPU contention test. Each worker has a 60 second
limit. A worker exiting before the comparison ends invalidates the run.
Use `--plain-only` for a longer plaintext control (1,000 samples per host and
driver). Run on an otherwise quiet machine and compare repeated runs.

Each host uses a TLS-enabled server and a startup account. A separate warm-up
connection checks the negotiated cipher for each batch. The default order is
ABBA in batches of 50, with BAAB for the reverse run. Elapsed time covers
connect() only. Host CPU is the batch process-time delta divided by connection
count, including close. Small plaintext CPU deltas are sensitive to ps
resolution. Avoid comparing across load levels or treating p95 as a median.

## Reproducing the checked address optimization

On guest `253b17e8e7005dffcbfeff6a9e527c81b454ee6eaa17cfa1bc4238bca0779e09`,
two host profiles with 200 fresh TLS connections each (C and Pure) identified
OpenSSL BN routines with positive flat samples and at least 1% cumulative
CPU in either run. The union added 605 checked MemoryEA32 sites across 12
functions after the Sakila optimization. No TLS settings changed.

To reproduce the selection for this guest after translation, use the original
Wasm function names from the matching name section. Resolve these names to
absolute Wasm indices including imports, locate their Go definitions under
`internal/generatedgo/code/p*/p*_pure.go`, and pass the resulting package to
function-set mapping to `apply_hot_ea32` from `scripts/apply_hot_ea32.py`.
Retain all previous Sakila rewrites.

```
BN_add                 BN_nist_mod_256       BN_nist_mod_384
BN_ucmp                bn_add_words          bn_from_montgomery_word
bn_mod_add_fixed_top   bn_mul_add_words      bn_mul_fixed_top
bn_mul_words           bn_sqr_fixed_top      bn_sub_words
```

For a new guest, collect fresh profiles and repeat the comparison before
adopting any rewrites. A numeric function index can refer to a different
routine after any regeneration.

## Local observations for #20

Apple M1, Go 1.26.11, CPython 3.11 and Connector/Python 26.10.0.
Baseline 6191b1d and candidate were built with the same go build command.
Each range spans two opposite-order runs of 100 connections per variant.
These numbers describe this machine, not CI thresholds.

| TLS mode | Workers | Median ms before → after | p95 ms before → after | Mean host CPU ms before → after |
|---|---:|---:|---:|---:|
| C | 0 | 21.53–22.02 → 11.76–11.91 | 22.10–23.12 → 12.69–12.82 | 19.4–20.1 → 9.7–9.8 |
| C | 8 | 41.12–42.95 → 26.38–28.65 | 53.76–60.07 → 38.12–38.68 | 34.8–36.3 → 21.1–21.8 |
| Pure | 0 | 21.25–21.29 → 18.47–18.64 | 22.66–22.98 → 19.48–20.67 | 9.2–9.4 → 6.4–6.6 |
| Pure | 8 | 41.51–45.93 → 38.60–41.44 | 51.82–67.86 → 52.27–57.53 | 20.0–20.1 → 15.7 |

Plaintext under load was noisy. Across six 1,000-sample block comparisons,
C median changes ranged from −14% to +35%. A control used two identical
baseline binaries at separate paths and one candidate. Rotate the first
host every connection triplet and reverse the order on alternate triplets.
In four runs of 1,002 connections per host with eight workers, all three
medians were 0.342–0.353 ms. Tail timings varied even between the identical
hosts. No plaintext speedup is assumed.
