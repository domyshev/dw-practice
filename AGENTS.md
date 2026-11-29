# Local development and verification

Use `npm ci` to install frontend dependencies. Use `npm run dev:mock` for isolated UI development and browser checks without email credentials or real journal data.

- Mock web: `http://127.0.0.1:5174/`; mock API: `http://127.0.0.1:8081/api`.
- Seeded account: `demo@dwpractice.test`; enter any six-digit code (for example `123456`) or use any nonempty password.
- Use `second@dwpractice.test` for account isolation and `empty@dwpractice.test` for empty states.
- Use `npm run mock:reset` to restore fixtures. It invalidates mock sessions, so reload and sign in again.
- Use `npm run mock:smoke` against the running mock API for a full HTTP login/CRUD/audit check.
- Stop the combined runner with Ctrl+C; it owns and stops its Go and Vite children.
- The regular development app on 5173/8080 is independent. Do not replace, reset or reuse its database for mock checks.
- Never enable mock authentication in production. Mock startup refuses `APP_ENV=production`.
- Run the checks appropriate to the change: `npm test`, `go test -race -count=1 ./...`, `go vet ./...`, `npm run build`.

Fixture definitions, custom ports and the mock-only reset endpoint are documented in `docs/MOCK_SERVER.md`.

# Release versioning

Before each production deployment, and before any deployment if any changes have been made since the previous deployment, increment the version by the smallest possible amount: increase the patch component in `package.json` and `package-lock.json` by one (for example, `0.1.0` to `0.1.1`). Increment the minor component only when the patch component cannot be increased, resetting the patch component to zero. Version components are integers, so `0.1.9` is followed by `0.1.10`; nine is not a limit. Keep the displayed version synchronized with these files.
