# Unit Testing

[← Back to Testing](../README.md)

Unit testing verifies that individual pieces of code work as expected in isolation.

## What You'll Learn

- Testing fundamentals and principles
- Jest and Vitest
- Writing test cases and assertions
- Mocking and stubbing
- Test coverage

## Tech Stack

What this material uses, and what each piece is responsible for.

| Tool | Role | Notes |
|------|------|-------|
| [Vitest](https://vitest.dev/) | Test runner | The default here. Shares Vite's config and transforms, so a Vite project needs almost no setup |
| [Jest](https://jestjs.io/) | Test runner (alternative) | The long-time standard. Same `describe`/`it`/`expect` API, so what you learn transfers |
| [Testing Library](https://testing-library.com/docs/react-testing-library/intro/) | Rendering components | Finds elements by role and label — the way a user does, not by CSS class |
| [user-event](https://testing-library.com/docs/user-event/intro/) | Simulating interaction | Realistic typing and clicking, rather than firing raw DOM events |
| [jsdom](https://github.com/jsdom/jsdom) | Fake DOM | Lets component tests run in a terminal, where there is no browser |
| [jest-dom](https://github.com/testing-library/jest-dom) | Extra assertions | Adds matchers like `toBeInTheDocument()` and `toBeDisabled()` |
| [Hono `app.request()`](https://hono.dev/docs/guides/testing) | API route tests | Calls your routes in-process — no server, no port, no network |
| [MSW](https://mswjs.io/) | Network mocking | Intercepts real HTTP calls when mocking a module is too blunt |
| [`@vitest/coverage-v8`](https://vitest.dev/guide/coverage.html) | Coverage report | Shows which lines ran — not whether you asserted anything useful about them |

**Which runner?** Use Vitest for anything built with Vite. Use Jest if the project already has it — switching costs more than it gains.

## Practice

- [Testing the Backend](../../learning-guide/intermediate/3-testing-the-backend.md) — Vitest against your Hono API
- [Testing the Frontend](../../learning-guide/intermediate/4-testing-the-frontend.md) — Testing Library against your React components

## Content

*Coming soon...*
