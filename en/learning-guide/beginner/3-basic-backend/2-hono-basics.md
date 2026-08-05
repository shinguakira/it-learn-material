# Task 2: Hono Basics

[← Back to Beginner Tasks](../index.md)

> Reference: [Node.js](../../../backend/typescript/nodejs/) | [Hono documentation](https://hono.dev/)

Replace your hand-written `if` chain with [Hono](https://hono.dev/), a small, fast, TypeScript-first web framework.

## Tasks

### Install Hono

- [ ] Install Hono and the Node.js adapter:
  ```bash
  npm install hono @hono/node-server
  ```
- [ ] Notice there is **no** `@types/...` package to install — Hono is written in TypeScript, so the types come with it
- [ ] Notice these are normal dependencies, not `--save-dev` — production needs them

### Rewrite the server

- [ ] Replace `src/index.ts`:
  ```typescript
  import { Hono } from "hono";
  import { serve } from "@hono/node-server";

  const app = new Hono();
  const PORT = 3000;

  app.get("/health", (c) => {
    return c.json({ status: "ok" });
  });

  app.get("/api/tasks", (c) => {
    return c.json([{ id: 1, title: "Learn backend basics" }]);
  });

  serve({ fetch: app.fetch, port: PORT }, (info) => {
    console.log(`Listening on http://localhost:${info.port}`);
  });
  ```
- [ ] Run `npm run dev` and test both routes with `curl`
- [ ] Compare with the previous task: no `if` chain, no manual `JSON.stringify`, no manual `Content-Type`
- [ ] Notice every handler takes one argument, `c` (the **context**), and **returns** a response instead of writing to one

### Read the request body

- [ ] Add a route that echoes back what it receives:
  ```typescript
  app.post("/api/echo", async (c) => {
    const body = await c.req.json();
    return c.json({ youSent: body });
  });
  ```
- [ ] Test it:
  ```bash
  curl -X POST http://localhost:3000/api/echo -H "Content-Type: application/json" -d "{\"title\":\"Try Hono\"}"
  ```
- [ ] Notice you did not install or register a body parser — `c.req.json()` reads and parses the body on demand
- [ ] Notice the handler is `async`, because reading a body is not instant
- [ ] Send a broken body and see what happens:
  ```bash
  curl -i -X POST http://localhost:3000/api/echo -H "Content-Type: application/json" -d "not json"
  ```
- [ ] You get a `500` — parsing threw. Task 5 turns that into a proper `400`.

### Route parameters and query strings

- [ ] Add a route with a URL parameter:
  ```typescript
  app.get("/api/tasks/:id", (c) => {
    return c.json({ requestedId: c.req.param("id") });
  });
  ```
- [ ] Test with `curl http://localhost:3000/api/tasks/42`
- [ ] Notice `c.req.param("id")` is the **string** `"42"`, not the number `42`
- [ ] Add a route that reads the query string:
  ```typescript
  app.get("/api/search", (c) => {
    return c.json({ keyword: c.req.query("keyword") });
  });
  ```
- [ ] Test with `curl "http://localhost:3000/api/search?keyword=urgent"`

### Set a status code

- [ ] Return something with an explicit status:
  ```typescript
  app.get("/api/teapot", (c) => {
    return c.json({ error: "I'm a teapot" }, 418);
  });
  ```
- [ ] Test with `curl -i http://localhost:3000/api/teapot` and check the status line
- [ ] The status is the **second argument** to `c.json()` — you'll use this constantly for `201`, `400` and `404`
- [ ] Delete the teapot route when you've seen it work

### Use built-in middleware

- [ ] Add Hono's request logger above your routes:
  ```typescript
  import { logger } from "hono/logger";

  app.use(logger());
  ```
- [ ] Make a few requests and watch each one appear in your terminal with its status and timing
- [ ] Notice it came from `hono/logger` — no package to install

### Write your own middleware

- [ ] Add a middleware that times every request:
  ```typescript
  app.use(async (c, next) => {
    const start = Date.now();
    await next();
    console.log(`${c.req.method} ${c.req.path} took ${Date.now() - start}ms`);
  });
  ```
- [ ] Make a request and confirm your line prints
- [ ] Remove the `await next()` call and send a request — you get a `404`, because nothing ever ran the route
- [ ] Put `await next()` back
- [ ] Notice code can run **after** `await next()`, once the route has produced its response. That is why Hono middleware is called an "onion": the request goes in through every layer and the response comes back out through them.

### Save your progress

- [ ] Commit your changes: `git add . && git commit -m "Rewrite the server with Hono"`

## What You Should Understand

- A **framework** gives you routing, body parsing, and error handling so you don't rebuild them every time
- `app.get()`, `app.post()`, `app.put()`, `app.patch()`, `app.delete()` map an HTTP method plus a path to a function
- A Hono handler **returns** a response object; forgetting the `return` is the most common beginner mistake
- `c` is the context: `c.req` is the request, and `c.json()` / `c.text()` / `c.body()` build the response
- `c.json(data, 201)` sets the status code as the second argument
- `c.req.json()` is `async` — the body arrives over the network, so reading it takes time
- `c.req.param()` reads URL segments (`/:id`), `c.req.query()` reads the `?key=value` part; both give you **strings**
- **Middleware** runs around your routes: everything before `await next()` happens on the way in, everything after on the way out
- Hono is built on the web-standard `Request` and `Response`, which is why the same code also runs on Bun, Deno and Cloudflare Workers

> Next: [3. REST API Design](3-rest-api-design.md)
