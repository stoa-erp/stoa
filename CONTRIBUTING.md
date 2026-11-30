# Contributing to Stoa

Thanks for building with Stoa.

## License Model

- Contributions to `stoa-core` (`backend/`, `frontend/`, `deploy/`) are licensed under **GNU AGPL-3.0** (see [LICENSE](LICENSE)).
- Contributions to `sdk/` (Plugin SDK, manifest schemas, starter templates) are licensed under **MIT** (see [sdk/LICENSE](sdk/LICENSE)).

## Contributor License Agreement

Before your first pull request can be merged, you sign the [Stoa CLA](CLA.md). The CLA Assistant check on the pull request walks you through it. It takes one click and covers every later contribution.

Why: Stoa is open core. The CLA lets the maintainers ship your code in the Pro and Enterprise editions as well. Your contribution stays AGPL-3.0 (core) or MIT (`sdk/`) in the open-source release, and you keep your copyright.

## Development Workflow

1. Create a feature branch from `dev` (`feature/<slug>`, `fix/<slug>`, `docs/<slug>`) and open the pull request against `dev`. `main` is the released line; maintainers promote `dev` to `main`.
2. Keep module boundaries strict: no cross-module SQL joins inside `backend/internal/modules/`.
3. Any schema change requires a forward-only SQL migration in `backend/migrations/` with RLS policies enabled on all tenant-scoped tables.
4. Run tests before opening a pull request:
   ```bash
   make test
   ```
5. Update `CHANGELOG.md` under `[Unreleased]` for any API, schema, or user-facing change.
6. Write all documentation, commit messages, and code comments in English.
7. CI (`.github/workflows/ci.yml`) must pass: gofmt, go vet, `go test -race`, govulncheck, gitleaks and the Docker build. See [docs/08-ci-cd.md](docs/08-ci-cd.md).
