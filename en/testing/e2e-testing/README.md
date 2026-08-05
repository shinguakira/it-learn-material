# E2E Testing

[← Back to Testing](../README.md)

End-to-end testing validates complete user workflows through the entire application.

## What You'll Learn

- E2E testing concepts
- Playwright and Cypress
- Writing reliable test scenarios
- Page object pattern
- CI/CD integration

## Tech Stack

What this material uses, and what each piece is responsible for.

| Tool | Role | Notes |
|------|------|-------|
| [Playwright](https://playwright.dev/) | Test runner and browser driver | The default here. Drives Chromium, Firefox and WebKit from one API |
| [Cypress](https://www.cypress.io/) | Test runner (alternative) | Strong interactive debugging; runs inside the browser, which limits multi-tab and cross-origin cases |
| [Selenium](https://www.selenium.dev/) | Browser automation (legacy) | Still common in enterprise and non-JavaScript stacks |
| Playwright `webServer` | Starting the app | Boots the frontend and API, then waits for a health endpoint before any test runs |
| Playwright locators | Finding elements | `getByRole` and `getByLabel` — the same user-facing queries as component tests |
| Auto-waiting | Timing | Assertions retry until they pass or time out. A fixed sleep is a bug, not a fix |
| [Trace viewer](https://playwright.dev/docs/trace-viewer) | Debugging failures | Records DOM snapshots, network and console, so a CI-only failure is still reproducible |
| [GitHub Actions](https://docs.github.com/actions) | Running it in CI | Needs `npx playwright install --with-deps` for browser system libraries |

**Which runner?** Playwright is the better default for new projects: faster, multi-browser, and no restrictions on tabs or origins. Cypress is a reasonable choice if your team already knows it.

## Practice

- [E2E Testing](../../learning-guide/intermediate/5-e2e-testing.md) — Playwright driving your real browser, API and database
- [CI/CD](../../learning-guide/intermediate/6-ci-cd.md) — Running the suite on every push

## Content

*Coming soon...*
