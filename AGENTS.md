# wayland development conventions

Pure-Go Wayland client library and XML -> Go binding generator for linux/amd64. It targets the Wayland protocol, not a specific compositor.

## Hard constraints (violation = revert)

- Go 1.27, per the `go` directive in `go.mod`; standard library only; no CGO, no other third-party Go modules.
- `wayland-protocols/` is the official upstream input. Update it by replacing the
 directory from upstream; never hand-edit its XML or DTD.
- `wayland_gen.go`, `interfaces_gen.go`, and `protocols/**` are generated. Never hand-edit them; change the XML or `cmd/wayland-gen` and run `make generate`.
- `make generate` owns cleanup: `rm -rf protocols`, `rm -f ./*_gen.go`, then
 `go run ./cmd/wayland-gen`. Do not use `go generate` or add `generate.go`.
- Public API is stable. Ask before changing exported signatures, semantics, or error identities. Keep the `Proxy()` / generated `New` seam and error sentinels.
- Comments stay high-signal: why, protocol, concurrency, fd ownership, boundaries. Do not restate names. Exported APIs get one line. `doc.go` is the file map; README stays minimal.
- Git: one logical change per commit. Stage explicit paths only; no `git add -A` or `git commit -am`. Sign commits. Do not push, tag, amend pushed commits, or force-push.
- If uncertain, stop and ask. Precedence: current instruction > this file.

## Commits

- Before committing: `gofmt -l .` prints nothing, `go vet ./...` and `go test ./...` pass; add `-race` for concurrency changes.
- English Conventional Commits: `type: subject`; types: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert.
- GPG-sign every commit (`git commit -S`).
- Subject: imperative, lowercase start, no trailing period, 72 chars max.
- No body: the message is the subject line only.
- One logical change per commit.
- Stage files explicitly (no `git add -A`) and check `git diff --cached` before committing.
- Do not push, tag, amend pushed commits, or force-push.
