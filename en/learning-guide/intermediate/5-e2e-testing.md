# Task 5: E2E Testing

[← Back to Intermediate Tasks](index.md)

> Reference: [E2E Testing](../../testing/e2e-testing/) — Learn about end-to-end tests

Unit tests proved each half works alone — with a fake API on one side and no browser on the other. End-to-end tests drive a real browser against your real stack.

## Tasks

### Install Playwright

- [ ] From the root of `taskflow-app/`:
  ```bash
  npm init playwright@latest
  ```
- [ ] Choose TypeScript, and let it install browsers when asked
- [ ] Look at what appeared: `playwright.config.ts`, an `e2e/` (or `tests/`) folder, and `.gitignore` entries for reports

### Start the whole app for the tests

- [ ] Configure `playwright.config.ts` to boot **both** halves:
  ```typescript
  import { defineConfig } from "@playwright/test";

  export default defineConfig({
    testDir: "./e2e",
    use: {
      baseURL: "http://localhost:5173",
      trace: "on-first-retry",
    },
    webServer: [
      {
        command: "npm --prefix server run dev",
        url: "http://localhost:3000/health",
        reuseExistingServer: !process.env.CI,
      },
      {
        command: "npm --prefix client run dev",
        url: "http://localhost:5173",
        reuseExistingServer: !process.env.CI,
      },
    ],
  });
  ```
- [ ] Notice the API's `url` is your `/health` endpoint from [Config, CORS & Ready to Connect](../beginner/3-basic-backend/7-config-cors-ready.md) — Playwright waits for it to answer before starting any test. That is what that endpoint is for.

### Write the first real user journey

- [ ] Create `e2e/tasks.spec.ts`:
  ```typescript
  import { test, expect } from "@playwright/test";

  test("a user can add a task and it survives a reload", async ({ page }) => {
    await page.goto("/");

    await page.getByLabel("Title").fill("Buy milk");
    await page.getByRole("button", { name: /add task/i }).click();

    await expect(page.getByText("Buy milk")).toBeVisible();

    await page.reload();

    await expect(page.getByText("Buy milk")).toBeVisible();
  });
  ```
- [ ] Run it: `npx playwright test`
- [ ] Adjust the labels and button names to match your actual UI
- [ ] Understand what just happened end to end: a real browser rendered React, React called your Hono API, Hono wrote to SQLite through Prisma, and the reload proved the data was really there. **No mocks anywhere.**

### Watch it happen

- [ ] Run with a visible browser: `npx playwright test --headed`
- [ ] Run the interactive runner: `npx playwright test --ui`
- [ ] Break the test on purpose (change the expected text), run it, then open the report: `npx playwright show-report`
- [ ] Open the trace of the failed run and step through it — DOM snapshots, network calls, and console output at every step
- [ ] This is why e2e failures are debuggable instead of mysterious

### Cover the flows that matter

- [ ] Add a test for each journey a user actually performs:
  - [ ] Toggle a task complete, reload, confirm it's still complete
  - [ ] Delete a task, reload, confirm it's gone
  - [ ] Submit the form with an empty title and confirm the error is shown and nothing was added
- [ ] Keep the number small. Every e2e test is slow and has many ways to break — write them for the paths that must never fail, not for every detail.

### Make the tests independent

- [ ] Run your suite twice and watch tasks pile up between runs
- [ ] Clean up before each test:
  ```typescript
  test.beforeEach(async ({ request }) => {
    const res = await request.get("http://localhost:3000/api/tasks");
    for (const task of await res.json()) {
      await request.delete(`http://localhost:3000/api/tasks/${task.id}`);
    }
  });
  ```
- [ ] Run the suite twice more and confirm the results are identical
- [ ] Understand the rule, same as the backend: any test whose result depends on what ran before it is broken, even when it passes

### Do not fight the clock

- [ ] Understand Playwright's **auto-waiting**: `expect(locator).toBeVisible()` retries until it's true or times out
- [ ] Never "fix" a flaky test with a fixed sleep. If you're tempted to add `waitForTimeout(2000)`, you have found a missing loading state in your app
- [ ] Understand `trace: "on-first-retry"` — traces are only recorded for retried tests, which keeps normal runs fast

### Know when to use which test

- [ ] Understand the trade-off you now have three of:

  | Kind | Speed | Realism | Use it for |
  |------|-------|---------|------------|
  | Unit (validator, store) | Milliseconds | Low | Logic and edge cases |
  | Component (Testing Library) | Fast | Medium | Rendering and interaction |
  | E2E (Playwright) | Seconds | Highest | Critical journeys across the whole stack |

- [ ] Write many of the first, some of the second, and few of the third

### Save your progress

- [ ] Commit: `git add . && git commit -m "Add Playwright end-to-end tests"`

## What You Should Understand

- E2E tests exercise the **real** stack — real browser, real HTTP, real database — so they catch integration bugs no unit test can
- `webServer` lets Playwright start and wait for your app; a health endpoint makes "ready" unambiguous
- Locators like `getByRole` and `getByLabel` are the same user-facing queries you learned in component tests
- Playwright auto-waits for elements; fixed sleeps are a bug, not a fix
- Traces turn "it failed in CI and I can't reproduce it" into a step-by-step recording
- Every test must clean up after itself — order-dependent tests fail randomly and destroy trust in the suite
- E2E tests are slow and expensive to maintain, so cover the few journeys whose failure would be unacceptable
- The three test levels are complements, not competitors: fast tests find most bugs, slow tests prove the pieces fit

> Next: [6. CI/CD](6-ci-cd.md)
