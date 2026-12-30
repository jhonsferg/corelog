# CoreLog web (Angular)

Monorepo for the CoreLog web applications. It replaces the original React application and uses Angular 21, PrimeNG 21, primeicons and `--cl-*` design tokens.

## Layout

```
web/
  projects/
    portal/      app "/"            login, registration, invitations
    workspace/   app "/workspace/"  projects, issues, teams
    admin/       app "/admin/"      organization console
    core/        @corelog/core           configuration, session, interceptors, guards, state, services
    ui/          @corelog/ui/<name>      shared components (one entry point per component)
    features/    @corelog/features/<name>  features by domain, with lazy routes
  environments/  @corelog/environment   apiUrl and name per environment (local, dev, qa, vps, prod)
  nginx/         production image (single origin, one path per application)
  scripts/       serve-dist.mjs (local server for dist) and dev.mjs (development image)
  e2e/           Playwright
```

The applications are thin: `main.ts` bootstraps `AppRoot`, `app.config.ts` calls `provideCorelog`, and
`app.routes.ts` declares the routes. All three share the session because they use the same origin and the same
`localStorage` key, `corelog.auth.token`.

## Commands

From `web/`:

| Command                                                    | What it does                                                          |
| ---------------------------------------------------------- | --------------------------------------------------------------------- |
| `npm install`                                              | Installs dependencies (use `npm ci` in Docker)                        |
| `npm run build:libs`                                       | Builds `core`, `ui` and `features` (before compiling the apps)        |
| `npm run start:portal` / `start:workspace` / `start:admin` | Development server proxying `/api` to `localhost:8080`                |
| `npx ng build <app> --configuration local`                 | Builds one application (`local`, `dev`, `qa`, `vps`, `production`)    |
| `npm run build:all:local`                                  | Builds all three applications                                         |
| `npm run test:all`                                         | Unit tests for core, ui, features and apps (Vitest through `ng test`) |
| `npm run serve:dist`                                       | Serves `dist/` as nginx would (requires a previous build)             |
| `npm run e2e`                                              | Playwright (requires `E2E_BASE_URL`)                                  |
| `npm run format:check`                                     | Prettier                                                              |

## Conventions

- **Standalone** components, `ChangeDetectionStrategy.OnPush`, `inject()`, `input()` / `output()`, `@if` / `@for` control flow.
- State with **signals** (`AsyncState<T>` for reads, one store per domain in `core/lib/state`). RxJS only at the HTTP boundary.
- Strict templates (`strictTemplates`) and TypeScript `strict`.
- Styles with `--cl-*` tokens (`projects/ui/styles/corelog.scss`). No hard-coded colors or sizes in components.
- Identifiers, comments and interface text in English.
- Tests next to the code (`*.spec.ts`), with `TestBed` and `provideCorelogTesting()`.

## How to add

- **A shared component**: create `projects/ui/<name>/` with `ng-package.json`, `src/public-api.ts` and the component. Import it as `@corelog/ui/<name>`.
- **A feature domain**: create `projects/features/<name>/` with `ng-package.json`, `src/public-api.ts` and a `<NAME>_ROUTES`. Load it with `loadChildren` in the application.
- **A new application**: copy `projects/admin/` to `projects/<name>/`, then add it to `angular.json`, the `package.json` scripts, `scripts/serve-dist.mjs`, `scripts/dev.mjs` and the `Dockerfile` (the step that copies to `/site/<name>`).
