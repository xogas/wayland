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
- Git: one logical change per commit. Stage explicit paths only; no `git add -A` or `git commit -am`. Sign commits. Do not push, tag, amend pushed commits, or force-push.
- If uncertain, stop and ask. Precedence: current instruction > this file.

## Comments

Comments are English and carry only what the code cannot state. Keep contracts and invariants; when in doubt, delete.

- Document contracts, invariants, protocol behavior, units/range, sentinel/zero/nil meaning, ownership (including fds), concurrency, boundaries, and non-obvious whys.
- Attach doc comments directly to their declaration, with no blank line. Package background goes in `doc.go`; no orphan doc blocks.
- State each contract once on the symbol or type doc that owns it; link to it elsewhere. Prefer one type-level doc over per-field docs.
- One line by default; longer only for contracts or algorithms. Exported constructors get one line; implementations inherit the interface doc unless behavior differs.
- Do not restate names, signatures, control flow, or file purpose.
- No upstream implementation citations; state behavior as this repository's contract. Treat upstream implementations as a black-box oracle.
- `*_gen.go` and `protocols/**` are generated: their code and comments are output, not style targets; change the generator or XML, never the output.
- Update or delete affected comments in the same commit; a stale comment is worse than none.

## Commits

- Before committing: `gofmt -l .` prints nothing, `go vet ./...` and `go test ./...` pass; add `-race` for concurrency changes.
- English Conventional Commits: `type: subject`; types: feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert.
- GPG-sign every commit (`git commit -S`).
- Subject: imperative, lowercase start, no trailing period, 72 chars max.
- No body: the message is the subject line only.
- One logical change per commit.
- Stage files explicitly (no `git add -A`) and check `git diff --cached` before committing.
- Do not push, tag, amend pushed commits, or force-push.
