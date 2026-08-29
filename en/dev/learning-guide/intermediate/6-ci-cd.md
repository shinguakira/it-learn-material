# Task 6: CI/CD

[← Back to Intermediate Tasks](index.md)

> Reference: [CI/CD](../../infrastructure/cicd/) — Learn about automated pipelines

You now have five kinds of check: typecheck, lint, backend tests, frontend tests, and e2e. Running them by hand means eventually not running them. Make a machine do it on every push.

## Tasks

### Understand the two halves

- [ ] **CI — Continuous Integration:** every change is automatically checked against the main branch
- [ ] **CD — Continuous Delivery/Deployment:** changes that pass those checks are automatically released
- [ ] Understand the order: CD without CI just automates shipping bugs faster

### Make every check runnable from the root

- [ ] Add scripts to the root `package.json` so one command runs each concern:
  ```json
  "scripts": {
    "typecheck": "npm --prefix server run typecheck && npm --prefix client run typecheck",
    "lint": "npm --prefix server run lint && npm --prefix client run lint",
    "test": "npm --prefix server run test && npm --prefix client run test",
    "build": "npm --prefix server run build && npm --prefix client run build",
    "e2e": "playwright test"
  }
  ```
- [ ] Run all of them locally and get every one to pass **before** writing any workflow
- [ ] Understand why: CI runs the same commands you do. Debugging a broken pipeline whose commands never worked locally is miserable.

### Write the pipeline

- [ ] Create `.github/workflows/ci.yml`:
  ```yaml
  name: CI

  on:
    push:
      branches: [main]
    pull_request:

  jobs:
    check:
      runs-on: ubuntu-latest
      steps:
        - uses: actions/checkout@v4

        - uses: actions/setup-node@v4
          with:
            node-version: 22
            cache: npm

        - name: Install dependencies
          run: |
            npm ci
            npm --prefix server ci
            npm --prefix client ci

        - name: Prepare the test database
          run: npm --prefix server exec prisma migrate deploy
          env:
            DATABASE_URL: file:./test.db

        - name: Typecheck
          run: npm run typecheck

        - name: Lint
          run: npm run lint

        - name: Test
          run: npm test
          env:
            DATABASE_URL: file:./test.db

        - name: Build
          run: npm run build
  ```
- [ ] Commit and push, then open the **Actions** tab on GitHub and watch it run
- [ ] Break something on purpose — introduce a type error — push, and confirm the pipeline fails with a red X
- [ ] Fix it and confirm it goes green

### Add the e2e job

- [ ] E2E needs browsers, so give it its own job:
  ```yaml
    e2e:
      runs-on: ubuntu-latest
      steps:
        - uses: actions/checkout@v4

        - uses: actions/setup-node@v4
          with:
            node-version: 22
            cache: npm

        - name: Install dependencies
          run: |
            npm ci
            npm --prefix server ci
            npm --prefix client ci

        - name: Install browsers
          run: npx playwright install --with-deps

        - name: Prepare the database
          run: npm --prefix server exec prisma migrate deploy
          env:
            DATABASE_URL: file:./dev.db

        - name: Run end-to-end tests
          run: npm run e2e

        - uses: actions/upload-artifact@v4
          if: always()
          with:
            name: playwright-report
            path: playwright-report/
            retention-days: 7
  ```
- [ ] Note `--with-deps` — a CI machine has none of the system libraries a browser needs
- [ ] Note `if: always()` on the upload — you want the report **especially** when the tests failed
- [ ] Push, let it fail once on purpose, then download the report artifact and open the trace

### Understand what the pipeline is actually doing

- [ ] Match each step to the concept from [Compile & Static Analysis](0-compile-and-static-analysis.md):

  | Step | Kind | Catches |
  |------|------|---------|
  | Typecheck | Static | Type errors the build silently ignores |
  | Lint | Static | Risky patterns and rule violations |
  | Test | Dynamic | Wrong behavior in units and components |
  | E2E | Dynamic | Broken journeys across the real stack |
  | Build | Both | Anything that only breaks in production mode |

- [ ] Notice `build` cannot replace `typecheck` — you proved that in Task 0

### Make the checks mean something

- [ ] On GitHub: **Settings → Branches → Add branch protection rule** for `main`
- [ ] Require status checks to pass before merging, and select your `check` and `e2e` jobs
- [ ] Open a pull request with a deliberate lint error and confirm the merge button is blocked
- [ ] Understand the point: a pipeline nobody is required to obey is decoration

### Add deployment

- [ ] Add a job that only runs after the checks pass, and only on `main`:
  ```yaml
    deploy:
      needs: [check, e2e]
      if: github.ref == 'refs/heads/main'
      runs-on: ubuntu-latest
      steps:
        - uses: actions/checkout@v4
        - name: Trigger deployment
          run: curl -fsSL -X POST "$DEPLOY_HOOK"
          env:
            DEPLOY_HOOK: ${{ secrets.DEPLOY_HOOK }}
  ```
- [ ] Get the deploy hook URL from your API host (Render and Railway both provide one) and add it under **Settings → Secrets and variables → Actions**
- [ ] Understand `needs:` — this job waits for both check jobs, so a failing test blocks the deploy
- [ ] Understand secrets: they are encrypted, injected at run time, and masked in logs. **Never** put a token in the YAML file.
- [ ] For the frontend, connect the repository to Vercel or Netlify — they deploy on push to `main` on their own
- [ ] Remember your production database needs `prisma migrate deploy` as part of the release, not `migrate dev`

### Show the result

- [ ] Add a status badge to your root `README.md`:
  ```markdown
  ![CI](https://github.com/YOUR-NAME/taskflow-app/actions/workflows/ci.yml/badge.svg)
  ```
- [ ] Push and confirm the badge renders green

### Save your progress

- [ ] Commit: `git add . && git commit -m "Add CI pipeline and automated deployment"`

## What You Should Understand

- **CI** verifies every change automatically; **CD** releases the changes that passed
- A pipeline runs the same commands you run locally — keep them as npm scripts, not buried in YAML
- Separate jobs run in parallel and fail independently, so you learn *what* broke, not just *that* something did
- `npm ci` is for automation: it installs exactly what the lockfile says and fails if they disagree — unlike `npm install`
- Caching dependencies is the difference between a 30-second pipeline and a 5-minute one
- Uploading reports `if: always()` is what makes a CI failure debuggable after the machine is gone
- Branch protection turns checks from advice into a rule
- Secrets live in the CI provider, never in the repository
- Production migrations use `migrate deploy`; `migrate dev` and `migrate reset` must never touch a real database

## Congratulations!

You've taken a working app and made it maintainable. You can now:

- Explain what compiling does, and why a passing build does not mean type-safe code
- Enforce team coding rules with type-aware ESLint
- Model data in a database and evolve the schema with reviewable migrations
- Test backend routes in-process, components in jsdom, and full journeys in a real browser
- Keep tests isolated and repeatable instead of order-dependent
- Run every check automatically on every change, and deploy only what passes

> Previous: [5. E2E Testing](5-e2e-testing.md)
