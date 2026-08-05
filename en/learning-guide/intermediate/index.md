# Intermediate Tasks

[← Back to Learning Guide](../README.md)

You have a working TaskFlow app from the [Beginner](../beginner/index.md) track: a React frontend, a Hono API, and a shared type between them. It works — but nothing stops you from breaking it.

This track is about everything that turns working code into code a team can maintain: knowing what your tools actually check, enforcing rules, storing data properly, testing at three levels, and automating all of it.

Complete these tasks in order. Each one continues the same project.

## Tasks

- [0. Compile & Static Analysis](0-compile-and-static-analysis.md) — What `tsc` really does, and why a green build proves nothing
- [1. Coding Rules with ESLint](1-eslint-coding-rules.md) — Flat config, type-aware rules, and where formatting stops
- [2. Database & Migrations with Prisma](2-database-migrations-prisma.md) — Replace the JSON file, then evolve the schema safely
- [3. Testing the Backend](3-testing-the-backend.md) — Vitest, in-process route tests, isolated test data
- [4. Testing the Frontend](4-testing-the-frontend.md) — Testing Library, mocked APIs, the states users actually hit
- [5. E2E Testing](5-e2e-testing.md) — Playwright against the real browser, real API and real database
- [6. CI/CD](6-ci-cd.md) — Run every check on every push, and deploy only what passes

## What You'll Add to TaskFlow

| Area | Before | After |
|------|--------|-------|
| Type safety | `npm run build` ignores type errors | `typecheck` runs separately and blocks merges |
| Code rules | Formatting only | Type-aware linting that catches real bugs |
| Storage | `data/tasks.json` | SQLite via Prisma, with a migration history |
| Backend tests | `curl` by hand | Vitest, including every error path |
| Frontend tests | Clicking around | Testing Library, including loading and error states |
| Full-stack tests | Hoping | Playwright driving a real browser |
| Release | Manual, when you remember | Automatic on every push, gated by every check |

## Where to Go Next

Once these are done, the natural next steps are authentication and authorization, structured logging and monitoring, caching, and running the app in [Docker](../../infrastructure/docker/).
