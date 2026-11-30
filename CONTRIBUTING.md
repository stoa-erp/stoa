# Contributing to Stoa

Thanks for building with Stoa.

## License Model

- Contributions to `stoa-core` (`backend/`, `frontend/`, `deploy/`) are licensed under **GNU AGPL-3.0** (see [LICENSE](LICENSE)).
- Contributions to `sdk/` (Plugin SDK, manifest schemas, starter templates) are licensed under **MIT** (see [sdk/LICENSE](sdk/LICENSE)).

## Development Workflow

1. Create a feature branch from `main` (`feat/<slug>`, `fix/<slug>`, `docs/<slug>`).
2. Keep module boundaries strict: no cross-module SQL joins inside `backend/internal/modules/`.
3. Any schema change requires a forward-only SQL migration in `backend/migrations/` with RLS policies enabled on all tenant-scoped tables.
4. Run tests before opening a pull request:
   ```bash
   make test
   ```
5. Update `CHANGELOG.md` under `[Unreleased]` for any API, schema, or user-facing change.
6. Write all documentation, commit messages, and code comments in English.
