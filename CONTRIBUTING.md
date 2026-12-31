# Contributing to CoreLog

Thank you for considering a contribution. CoreLog is maintained by one person, so small, focused pull requests are the easiest to review and merge.

Please read this guide, the [Code of Conduct](CODE_OF_CONDUCT.md) and, for security problems, the [Security Policy](SECURITY.md) before you start.

## Licensing of contributions

CoreLog is licensed under the GNU Affero General Public License v3.0 (see [LICENSE](LICENSE)). By submitting a contribution you agree that it is licensed under the same AGPL-3.0 terms.

## Before you start

- For a bug, open an issue with the steps to reproduce it. For a larger change, open an issue first so the approach can be agreed before you write code.
- Do not report security vulnerabilities in a public issue. Follow [SECURITY.md](SECURITY.md).

## Setup

Prerequisites (see the [README](README.md#prerequisites)):

- Go 1.27 or later
- Node.js 24 and npm
- Docker and Docker Compose v2

Start the database and the API with Docker, then run the frontend on your machine:

```sh
cp .env.example .env
docker compose -f docker-compose.local.yaml up -d db migrate api
cd web
npm ci --ignore-scripts
sh scripts/dev-host.sh            # development server at http://localhost:5173
```

The API health check is `curl http://localhost:8080/health`.

## Tests and checks

Run these from the repository root before you open a pull request. They are the same checks that CI runs.

```sh
gofmt -l cmd internal modules platform migrations   # must print nothing
go build work
go vet work
go test -p 2 $(go list work | grep -vE '/corelog/(web|contracts)(/|$)')
```

The `make` targets `make test`, `make test-coverage` (requires at least 70% coverage) and `make test-race` (requires cgo and a C compiler) run the same Go checks.

Database tests run only when `CORELOG_TEST_DATABASE_URL` is set, for example `postgres://corelog:corelog@localhost:5432/corelog?sslmode=disable` with the database running. Without it they are skipped.

Frontend, from `web/`:

```sh
npm ci --ignore-scripts
npm run format:check
npm run lint
npm run build:libs
npm run test:all
npm run build:all:local
```

End-to-end tests with Playwright, from `web/`, with the API running and the `e2e` scenario seeded:

```sh
npx playwright install --with-deps chromium   # or: make e2e-install
sh scripts/e2e-local.sh
```

If you change the API, update [`openapi.yaml`](openapi.yaml). CI lints it with Redocly.

## Branches

Create a new branch for every change. Do not commit to `main` directly.

Name branches `type/description`, using lowercase words separated by hyphens:

- `feat/board-export`
- `fix/session-revocation`
- `docs/contributing-guide`

Allowed types: `feat`, `fix`, `refactor`, `docs`, `style`, `chore`.

## Commits

Write commit subjects as `type: description`, in the imperative mood, with at most 72 characters:

```text
feat: add export to the kanban board
fix: correct the empty state of the issue list
```

Use the same types as the branch names. Keep the body short, and only when it explains something the subject cannot. Commit one file at a time when the changes are independent, and make sure every commit leaves the repository in a working state.

## Pull requests

- Open pull requests against `main`.
- Fill in the pull request template (`.github/PULL_REQUEST_TEMPLATE.md`): summary, type of change, related issue, how you tested it and the checklist.
- Keep pull requests small and short-lived. Merge only after CI is green and the review is done.
- Do not commit secrets, credentials or `.env` files.

## Code conventions

The conventions are described in the [README](README.md#project-conventions). In short: the backend follows ports and adapters, the frontend keeps each component's template and styles in separate files using BEM and the `--cl-*` tokens, and code, commit messages and documentation are in English.
