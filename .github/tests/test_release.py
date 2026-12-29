"""Exercise the actual release shell steps offline. Only gh is stubbed."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest


WORKFLOW = Path(__file__).resolve().parents[1] / "workflows/release.yml"
REPO = "masahitojp/mymem"
SIGNER = REPO + "/.github/workflows/release.yml"
MAIN, TAG = "a" * 64, "b" * 64


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


class ReleaseTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        # Resolve YAML aliases with the runner's bundled Ruby. No pip or network access.
        cls.jobs = json.loads(subprocess.check_output([
            "ruby", "-ryaml", "-rjson", "-e",
            'puts JSON.generate(YAML.safe_load(File.read(ARGV[0]), aliases: true)["jobs"])',
            str(WORKFLOW),
        ]))

    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.dist = self.root / "dist"
        self.dist.mkdir()
        self.output = self.root / "output"
        self.calls = self.root / "calls"
        self.env = dict(PATH=os.environ["PATH"], RUNNER_TEMP=tmp.name, GITHUB_OUTPUT=str(self.output),
                        GITHUB_EVENT_NAME="workflow_dispatch", GITHUB_REF="refs/heads/main",
                        GITHUB_SHA=MAIN, CANDIDATE_REF=MAIN, GITHUB_REPOSITORY=REPO)
        self.env["PATH"] = tmp.name + os.pathsep + self.env["PATH"]
        gh = self.root / "gh"
        gh.write_text("""#!/bin/bash
set -eu
case "$1 $2" in
  'release download') exit 0 ;;
  'attestation verify')
    echo "$*" >> calls
    test -z "${FAIL_VERIFY:-}" || exit 1
    cat result.json ;;
  *) exit 2 ;;
esac
""")
        gh.chmod(0o755)

    def step(self, job, prefix):
        return next(s for s in self.jobs[job]["steps"] if s.get("name", "").startswith(prefix))

    def shell(self, step, ok=True, **env):
        proc = subprocess.run(["bash", "-eo", "pipefail", "-c", step["run"]],
                              cwd=self.root, env={**self.env, **env}, capture_output=True, text=True)
        self.assertEqual(proc.returncode == 0, ok, proc.stderr + proc.stdout)

    def wheels(self, version):
        for platform in ("linux", "arm", "mac", "win"):
            (self.dist / f"mymem-{version}-py3-none-{platform}.whl").write_text(platform)
        self.sums = self.dist / "SHA256SUMS"
        self.sums.write_text("".join(f"{digest(p)}  {p.name}\n" for p in sorted(self.dist.glob("mymem-*"))))

    def evidence(self, commit, event="workflow_dispatch", workflow=SIGNER):
        builder = f"https://github.com/{workflow}@refs/heads/main"
        predicate = {
            "runDetails": {"builder": {"id": builder}},
            "buildDefinition": {
                "internalParameters": {"github": {"event_name": event}},
                "resolvedDependencies": [{"digest": {"gitCommit": commit}}],
            },
        }
        result = {"signature": {"certificate": {"buildSignerURI": builder}},
                  "statement": {"predicate": predicate}}
        (self.root / "result.json").write_text(json.dumps([{"verificationResult": result}]))

    def test_new_release(self):
        guard = self.step("validate-candidate", "Require")
        self.assertEqual(guard["if"], "inputs.operation == 'release'")
        self.shell(guard)
        self.shell(guard, False, CANDIDATE_REF=TAG)
        self.shell(guard, False, GITHUB_REF="refs/heads/other")
        self.assertIn("attest", self.jobs["publish"]["needs"])
        self.assertIn("verify-published", self.jobs["publish-pypi"]["needs"])
        (self.dist / "mymem-v1-source.tar.gz").write_text("source")
        (self.dist / "mymem-v1-provenance.json").write_text(json.dumps({"source_commit": MAIN}))
        self.wheels("1.0.0")
        check = self.step("attest", "Match")
        self.env["MANIFEST"] = digest(self.sums)
        self.shell(check)
        self.evidence(MAIN)
        self.shell(self.step("attest", "Verify"), BUNDLE="local.json")
        calls = self.calls.read_text().splitlines()
        self.assertEqual(len(calls), 7)
        self.assertTrue(all("--bundle local.json" in c for c in calls))
        for path in list(self.dist.iterdir()):
            data = path.read_bytes()
            path.write_bytes(data + b"x")
            self.shell(check, False)
            path.unlink()
            self.shell(check, False)
            path.write_bytes(data)

    def test_retry_gate(self):
        job = self.jobs["publish-pypi-existing"]
        download, verify, stage, publish = job["steps"]
        self.assertEqual(job["needs"], "validate-candidate")
        self.assertEqual(download["id"], "retry")
        self.assertIn('refs/tags/$VERSION^{commit}', self.step("validate-candidate", "Verify")["run"])
        self.assertEqual(verify["if"], "steps.retry.outputs.legacy != 'true'")
        self.assertEqual(verify["env"]["TAG_COMMIT"], "${{ inputs.candidate_ref }}")
        self.assertEqual(verify["run"], self.step("verify-published", "Verify")["run"])
        self.assertEqual(publish["with"]["packages-dir"], "pypi-dist/")
        self.wheels("0.1.0a14")
        for version in ("v0.1.0-alpha.14", "v0.1.0-beta.1", "v0.1.0", "v0.2.0-alpha.1"):
            self.shell(download, VERSION=version)
            self.assertFalse(self.output.exists())
        self.env["TAG_COMMIT"] = TAG
        self.evidence(TAG)
        self.shell(verify)
        calls = self.calls.read_text().splitlines()
        self.assertEqual(sorted(call.split()[2] for call in calls),
                         sorted("dist/" + p.name for p in self.dist.iterdir()))
        for call in calls:
            self.assertIn("--source-digest " + TAG, call)
            self.assertIn("--signer-workflow " + SIGNER, call)
            self.assertIn("--source-ref refs/heads/main", call)
            self.assertNotIn("--bundle", call)
        self.shell(stage)
        self.assertEqual({p.name: digest(p) for p in (self.root / "pypi-dist").iterdir()},
                         {p.name: digest(p) for p in self.dist.glob("*.whl")})
        self.shell(verify, False, FAIL_VERIFY="1")
        for args in [(MAIN,), (TAG, "push"), (TAG, "workflow_dispatch", "other.yml")]:
            self.evidence(*args)
            self.shell(verify, False)

    def test_legacy_is_bounded(self):
        download = self.step("publish-pypi-existing", "Download")
        self.wheels("0.1.0a13")
        self.shell(download, VERSION="v0.1.0-alpha.13")
        self.assertEqual(self.output.read_text(), "legacy=true\n")
        self.shell(download, False, VERSION="v0.1.0-alpha.1")
        self.sums.write_text(self.sums.read_text().splitlines()[0] + "\n")
        self.shell(download, False, VERSION="v0.1.0-alpha.13")


if __name__ == "__main__":
    unittest.main()
