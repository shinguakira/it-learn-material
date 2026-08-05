# Task 1: Your First HTTP Server

[← Back to Beginner Tasks](../index.md)

Before using a framework, build a server with nothing but Node's built-in tools. This shows you what a framework actually does for you.

## Tasks

### Serve a single response

- [ ] Replace `src/index.ts` with a minimal server:
  ```typescript
  import { createServer } from "node:http";

  const server = createServer((req, res) => {
    res.statusCode = 200;
    res.setHeader("Content-Type", "text/plain");
    res.end("Hello from TaskFlow API");
  });

  server.listen(3000, () => {
    console.log("Listening on http://localhost:3000");
  });
  ```
- [ ] Run `npm run dev`
- [ ] Open `http://localhost:3000` in your browser and confirm you see the text
- [ ] Notice the server keeps running — it waits for requests until you stop it

### Look at the request

- [ ] Log what the browser sends:
  ```typescript
  const server = createServer((req, res) => {
    console.log(req.method, req.url);
    res.end("Hello from TaskFlow API");
  });
  ```
- [ ] Refresh the browser and watch your terminal — you should see `GET /` and probably `GET /favicon.ico`
- [ ] Visit `http://localhost:3000/anything/you/want` and see the URL appear in the terminal

### Return JSON

- [ ] Send JSON instead of plain text:
  ```typescript
  const server = createServer((req, res) => {
    res.setHeader("Content-Type", "application/json");
    res.end(JSON.stringify({ status: "ok", service: "taskflow-api" }));
  });
  ```
- [ ] Refresh the browser — you should now see JSON
- [ ] Test it from the terminal instead of the browser:
  ```bash
  curl http://localhost:3000
  ```

### Route by hand

- [ ] Give different URLs different responses:
  ```typescript
  const server = createServer((req, res) => {
    res.setHeader("Content-Type", "application/json");

    if (req.method === "GET" && req.url === "/health") {
      res.statusCode = 200;
      res.end(JSON.stringify({ status: "ok" }));
      return;
    }

    if (req.method === "GET" && req.url === "/api/tasks") {
      res.statusCode = 200;
      res.end(JSON.stringify([{ id: 1, title: "Learn backend basics" }]));
      return;
    }

    res.statusCode = 404;
    res.end(JSON.stringify({ error: "Not found" }));
  });
  ```
- [ ] Test all three cases:
  ```bash
  curl http://localhost:3000/health
  curl http://localhost:3000/api/tasks
  curl http://localhost:3000/nope
  ```
- [ ] Check the status code of the last one:
  ```bash
  curl -i http://localhost:3000/nope
  ```
- [ ] Imagine adding 20 more routes with `id` parameters to this `if` chain — that pain is exactly why frameworks exist

### Save your progress

- [ ] Commit your changes: `git add . && git commit -m "Add a plain Node HTTP server"`

## What You Should Understand

- The client (browser, `curl`, or your React app) sends a **request**; the server sends back a **response**
- Every request has a **method** (`GET`, `POST`, ...) and a **URL** — together they decide what should happen
- A **port** (3000 here) is the numbered door on your machine where the server listens
- `localhost` means "this computer" — nobody else can reach it yet
- Status codes tell the client how it went: `200` OK, `404` Not Found, `500` Server Error
- The `Content-Type` header tells the client how to read the body — `application/json` vs `text/plain`
- The body is always text on the wire, so objects must go through `JSON.stringify()`
- A server process runs until you stop it, handling one request after another

> Next: [2. Hono Basics](2-hono-basics.md)
