# Task 5: Validation & Error Handling

[← Back to Beginner Tasks](../index.md)

Your API currently believes everything it's told. Send it garbage and see.

## Tasks

### Break your own API

- [ ] With the server running, send a task with no title:
  ```bash
  curl -i -X POST http://localhost:3000/api/tasks -H "Content-Type: application/json" -d "{}"
  ```
- [ ] Confirm it returns `201` and stores a task whose title is `undefined` — a bug you just shipped
- [ ] Send an invalid priority:
  ```bash
  curl -X POST http://localhost:3000/api/tasks -H "Content-Type: application/json" -d "{\"title\":\"x\",\"priority\":\"URGENT!!!\"}"
  ```
- [ ] Confirm it's accepted even though your `Task` type only allows three values — **TypeScript types disappear at runtime**, they cannot check incoming data

### Write a validator

- [ ] Create `src/validation/validateTask.ts`:
  ```typescript
  const PRIORITIES = ["high", "medium", "low"];

  export function validateNewTask(body: unknown): string[] {
    const errors: string[] = [];
    const data = body as Record<string, unknown>;

    if (typeof data?.title !== "string" || data.title.trim() === "") {
      errors.push("title is required and must be a non-empty string");
    }

    if (data?.description !== undefined && typeof data.description !== "string") {
      errors.push("description must be a string");
    }

    if (data?.priority !== undefined && !PRIORITIES.includes(String(data.priority))) {
      errors.push(`priority must be one of: ${PRIORITIES.join(", ")}`);
    }

    if (data?.completed !== undefined && typeof data.completed !== "boolean") {
      errors.push("completed must be a boolean");
    }

    return errors;
  }
  ```
- [ ] Use it in your POST route, before creating anything:
  ```typescript
  const body = await c.req.json();

  const errors = validateNewTask(body);
  if (errors.length > 0) {
    return c.json({ error: "Invalid task", details: errors }, 400);
  }
  ```
- [ ] Import it: `import { validateNewTask } from "./validation/validateTask.js";`
- [ ] Retry both broken requests and confirm you now get `400 Bad Request` with a helpful list
- [ ] Confirm a valid request still returns `201`

### Handle a broken body

- [ ] Send something that isn't JSON at all:
  ```bash
  curl -i -X POST http://localhost:3000/api/tasks -H "Content-Type: application/json" -d "not json"
  ```
- [ ] You get a `500`, because `c.req.json()` threw before your validator ever ran — the client's mistake reported as your server's fault
- [ ] Catch it and answer honestly:
  ```typescript
  let body: unknown;
  try {
    body = await c.req.json();
  } catch {
    return c.json({ error: "Body must be valid JSON" }, 400);
  }
  ```
- [ ] Retry and confirm you now get `400`

### Handle bad ids

- [ ] Request a non-numeric id: `curl -i http://localhost:3000/api/tasks/abc`
- [ ] `Number("abc")` is `NaN`, so the `find` fails and you get a confusing 404 — say what's actually wrong instead:
  ```typescript
  const id = Number(c.req.param("id"));
  if (!Number.isInteger(id)) {
    return c.json({ error: "id must be a number" }, 400);
  }
  ```
- [ ] Add this guard to every route that reads `:id`

### Catch unknown routes

- [ ] Add a not-found handler after your routes:
  ```typescript
  app.notFound((c) => {
    return c.json({ error: `Route ${c.req.method} ${c.req.path} does not exist` }, 404);
  });
  ```
- [ ] Test with `curl -i http://localhost:3000/api/nope`
- [ ] Notice this is a dedicated hook, not a catch-all route — Hono calls it whenever nothing matched

### One place for unexpected errors

- [ ] Add an error handler:
  ```typescript
  app.onError((err, c) => {
    console.error(err);
    return c.json({ error: "Something went wrong" }, 500);
  });
  ```
- [ ] Add a route that deliberately throws, to prove the handler works:
  ```typescript
  app.get("/api/boom", () => {
    throw new Error("Deliberate failure");
  });
  ```
- [ ] Call it: `curl -i http://localhost:3000/api/boom`
- [ ] Confirm you get a clean `500` JSON response and the server **keeps running**
- [ ] Confirm the full stack trace appears in your terminal but **not** in the response — internal details are never sent to clients
- [ ] Make the thrown error `async` (`app.get("/api/boom", async () => { throw new Error("async failure"); })`) and confirm `onError` catches that too
- [ ] Delete the `/api/boom` route when you're done

### Save your progress

- [ ] Commit your changes: `git add . && git commit -m "Add validation and error handling"`

## What You Should Understand

- **Never trust the client.** Anyone can send any request to your API — the browser is not a gatekeeper
- TypeScript checks your code at compile time; it cannot validate data that arrives at runtime
- `400 Bad Request` means the client sent something wrong; `500` means your server broke — reporting one as the other sends people hunting the wrong bug
- A consistent error shape (`{ error, details }`) lets the frontend handle every failure the same way
- `app.notFound()` and `app.onError()` are Hono's two global hooks: nothing matched, and something threw
- `onError` catches synchronous and `async` failures alike, so one handler covers every route
- Log the details on the server, return a generic message to the client — stack traces leak information
- Libraries like [Zod](https://zod.dev/) with [`@hono/zod-validator`](https://hono.dev/docs/guides/validation) do this validation declaratively; you now know what they're doing for you

> Next: [6. Persist to a File](6-file-persistence.md)
