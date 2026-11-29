## What

<!-- One or two sentences: what does this PR change? -->

## Why

<!-- The problem it solves or the phase/feature it belongs to. Link issues with "Closes #123". -->

## Type

- [ ] Feature
- [ ] Bug fix
- [ ] Refactor (no behaviour change)
- [ ] Tests / CI
- [ ] Docs

## Target branch

- [ ] `feature/*` → `development` (normal work)
- [ ] `development` → `staging` (pre-release testing)
- [ ] `staging` → `main` (release)

## How it was tested

<!-- Commands you ran, sample videos used, what you checked by hand. -->

```
go test ./...
```

## Performance

<!-- Check the "Benchmarks" section of the CI job summary. -->

- [ ] No benchmark regressions, or regressions are explained below
- [ ] New hot paths (anything per-segment, per-frame, or per-file) have a benchmark

## Checklist

- [ ] `go vet ./...` and `go test ./...` pass locally
- [ ] New code has tests
- [ ] No large binaries, models, or secrets committed
- [ ] README updated if usage changed
