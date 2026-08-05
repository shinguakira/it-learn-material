# Task 3: Testing the Backend

[← Back to Intermediate Tasks](index.md)

> Reference: [Unit Testing](../../testing/unit-testing/) — Learn about automated tests

Until now you have tested by hand with `curl`. That works exactly once, then you forget to do it.

## Tasks

### Set up Vitest

- [ ] In `server/`, install the test runner:
  ```bash
  npm install --save-dev vitest
  ```
- [ ] Add the scripts:
  ```json
  "test": "vitest run",
  "test:watch": "vitest",
  "test:coverage": "vitest run --coverage"
  ```
- [ ] Write a throwaway test in `src/demo.test.ts` to prove the setup works:
  ```typescript
  import { describe, it, expect } from "vitest";

  describe("math", () => {
    it("adds numbers", () => {
      expect(1 + 1).toBe(2);
    });
  });
  ```
- [ ] Run `npm test` and see it pass
- [ ] Change `toBe(2)` to `toBe(3)` and read the failure output carefully — a good failure message tells you expected vs received
- [ ] Delete the demo file

### Test pure logic first

- [ ] Test your validator, which needs no database and no server:
  ```typescript
  import { describe, it, expect } from "vitest";
  import { validateNewTask } from "./validation/validateTask.js";

  describe("validateNewTask", () => {
    it("accepts a valid task", () => {
      expect(validateNewTask({ title: "Write tests", priority: "high" })).toEqual([]);
    });

    it("rejects a missing title", () => {
      const errors = validateNewTask({});
      expect(errors).toHaveLength(1);
      expect(errors[0]).toContain("title");
    });

    it("rejects an empty title", () => {
      expect(validateNewTask({ title: "   " })).not.toEqual([]);
    });

    it("rejects an unknown priority", () => {
      expect(validateNewTask({ title: "x", priority: "URGENT" })).not.toEqual([]);
    });
  });
  ```
- [ ] Run `npm test` and confirm all four pass
- [ ] Notice the shape of every test: **arrange** the input, **act** by calling the function, **assert** on the result

### Test your routes

- [ ] Export your app so tests can reach it. In `src/index.ts`, split creating the app from starting the server:
  ```typescript
  export const app = new Hono();
  // ...all your routes

  if (process.env.NODE_ENV !== "test") {
    serve({ fetch: app.fetch, port: PORT }, (info) => {
      console.log(`Listening on http://localhost:${info.port}`);
    });
  }
  ```
- [ ] Write route tests using Hono's built-in request helper — **no running server, no port, no `fetch`**:
  ```typescript
  import { describe, it, expect } from "vitest";
  import { app } from "./index.js";

  describe("GET /api/tasks", () => {
    it("returns a list", async () => {
      const res = await app.request("/api/tasks");

      expect(res.status).toBe(200);
      expect(Array.isArray(await res.json())).toBe(true);
    });
  });

  describe("POST /api/tasks", () => {
    it("creates a task and returns 201", async () => {
      const res = await app.request("/api/tasks", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title: "From a test", priority: "low" }),
      });

      expect(res.status).toBe(201);
      const created = await res.json();
      expect(created.id).toBeGreaterThan(0);
      expect(created.title).toBe("From a test");
    });

    it("rejects a task with no title", async () => {
      const res = await app.request("/api/tasks", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({}),
      });

      expect(res.status).toBe(400);
    });
  });
  ```
- [ ] Run `npm test` and confirm they pass
- [ ] Understand why this is fast: `app.request()` calls your app directly. There is no network, no port conflict, nothing to start or stop.

### Test the failures, not just the successes

- [ ] Add tests for the paths users hit when things go wrong:
  - [ ] `GET /api/tasks/9999` returns `404`
  - [ ] `GET /api/tasks/abc` returns `400`
  - [ ] `DELETE /api/tasks/9999` returns `404`
  - [ ] `POST /api/tasks` with a body of `"not json"` returns `400`
- [ ] Understand the priority: happy paths get exercised constantly during development. Error paths only run when something is already going wrong, which is exactly when you need them correct.

### Isolate the test database

- [ ] Run your tests twice and notice the database keeps growing — tests are polluting your dev data
- [ ] Point tests at their own database with `server/.env.test`:
  ```
  DATABASE_URL="file:./test.db"
  ```
- [ ] Create `server/vitest.config.ts`:
  ```typescript
  import { defineConfig } from "vitest/config";

  export default defineConfig({
    test: {
      env: { NODE_ENV: "test" },
      setupFiles: ["./src/test/setup.ts"],
    },
  });
  ```
- [ ] Create `src/test/setup.ts` to give every run a clean slate:
  ```typescript
  import { beforeEach } from "vitest";
  import { prisma } from "../db.js";

  beforeEach(async () => {
    await prisma.task.deleteMany();
  });
  ```
- [ ] Prepare the test database once: `npx dotenv -e .env.test -- npx prisma migrate deploy`, or simply set `DATABASE_URL` for one command in your shell
- [ ] Add `test.db` to `.gitignore`
- [ ] Run `npm test` twice in a row and confirm the results are identical both times
- [ ] Understand the rule: a test that passes only on a fresh machine, or only the first time, is worse than no test

### Check coverage honestly

- [ ] Install the coverage provider: `npm install --save-dev @vitest/coverage-v8`
- [ ] Run `npm run test:coverage` and open the report
- [ ] Find one uncovered branch and write a test for it
- [ ] Understand what the number means: coverage shows which lines **ran**, not whether you asserted anything useful about them. 100% coverage with weak assertions is a lie you tell yourself.

### Save your progress

- [ ] Commit: `git add . && git commit -m "Add backend tests with Vitest"`

## What You Should Understand

- Manual `curl` testing verifies today's code once; automated tests verify every future change forever
- **Arrange, act, assert** is the shape of nearly every good test
- Test pure functions directly — they need no setup and give the fastest feedback
- Hono's `app.request()` runs your whole routing stack in-process, with no server and no network
- Exporting the app separately from starting it is what makes the app testable at all
- Error paths deserve more test attention than happy paths, because they get less manual attention
- Tests must be **isolated** and **repeatable**: a separate database, reset between tests
- Coverage measures execution, not correctness — use it to find blind spots, never as a score to hit

> Next: [4. Testing the Frontend](4-testing-the-frontend.md)
