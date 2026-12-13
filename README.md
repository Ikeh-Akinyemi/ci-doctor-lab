# ci-doctor-lab

A small Go module used to compare three ways of diagnosing a failed CI run:
plain CI logs, an inline AI step built on `anthropics/claude-code-action`, and
GitHub Agentic Workflows' CI Doctor.

- `.github/workflows/ci.yml` runs `go vet` and `go test -race` on every push to `main`.
- `.github/workflows/ci-diagnosis-inline.yml` runs Claude Code when `CI` fails.
- `.github/workflows/ci-doctor.md` (and its compiled `ci-doctor.lock.yml`) runs CI Doctor when `CI` fails.

The commit history contains five deliberate failures, each followed by its fix.
