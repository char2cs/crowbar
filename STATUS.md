WORKING analysing failures of jobs 1 and 3
UTC 2026-12-24 14:26:44

Commit under test: 204885cd93c999f278b6dcfd30dbad49090b4b97
- setup done: go1.26.10, rust 1.100.0, tinygo 0.44.0, golangci-lint 2.14.0; tests run as a non-root user
- running: job 1 (race + coverage), job 2 lint/build steps, extension build preparation
- job 1 ended: go test had failures (being re-run alone); merged coverage 92.67 %
- job 3: make verify fails at test-lists (internal/diff/untracked in no list); extkit step failing, under study
