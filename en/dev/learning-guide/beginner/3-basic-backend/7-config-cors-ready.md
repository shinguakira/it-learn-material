# Task 7: Config, CORS & Ready to Connect

[← Back to Beginner Tasks](../index.md)

Final backend task: make the server configurable and allow your future React app to talk to it.

## Tasks

### Move settings out of the code

- [ ] Create a `.env` file in the project root:
  ```
  PORT=3000
  CLIENT_ORIGIN=http://localhost:5173
  ```
- [ ] Confirm `.env` is already in your `.gitignore` — secrets never go into git
- [ ] Create `.env.example` with the same keys but no real values, and **do** commit that:
  ```
  PORT=
  CLIENT_ORIGIN=
  ```
- [ ] Read the values in `src/index.ts`:
  ```typescript
  const PORT = Number(process.env.PORT ?? 3000);
  const CLIENT_ORIGIN = process.env.CLIENT_ORIGIN ?? "http://localhost:5173";
  ```
- [ ] Load the file by adding `--env-file=.env` to your scripts in `package.json`:
  ```json
  "scripts": {
    "dev": "tsx watch --env-file=.env src/index.ts",
    "build": "tsc",
    "start": "node --env-file=.env dist/index.js",
    "typecheck": "tsc --noEmit"
  }
  ```
- [ ] Change `PORT` to `4000` in `.env`, restart, and confirm the server moves to `http://localhost:4000`
- [ ] Change it back to `3000`

### Understand CORS before you fix it

- [ ] Start your API and open **any** other website (for example `https://example.com`)
- [ ] Open DevTools → Console and run:
  ```js
  fetch("http://localhost:3000/api/tasks").then((r) => r.json()).then(console.log);
  ```
- [ ] Read the red error — the browser blocked it. Your server replied fine; the **browser** refused to hand the response to a page from a different origin
- [ ] Note that `curl` never had this problem — CORS is a browser rule, not a server rule

### Allow your frontend

- [ ] Enable Hono's built-in CORS middleware **above** your routes in `src/index.ts` — there is nothing to install:
  ```typescript
  import { cors } from "hono/cors";

  app.use("/api/*", cors({ origin: CLIENT_ORIGIN }));
  ```
- [ ] Notice the path pattern: only `/api/*` needs CORS, because that's what the browser will call
- [ ] Restart and confirm `curl` still works exactly as before
- [ ] Check the header is now sent:
  ```bash
  curl -i -H "Origin: http://localhost:5173" http://localhost:3000/api/tasks
  ```
- [ ] Confirm the response contains `Access-Control-Allow-Origin: http://localhost:5173`
- [ ] Understand why you did **not** write `origin: "*"` — that would let every website on the internet call your API from a user's browser

### Add a health check

- [ ] Make sure this route exists:
  ```typescript
  app.get("/health", (c) => {
    return c.json({ status: "ok", tasks: store.getAll().length });
  });
  ```
- [ ] Hosting platforms call an endpoint like this to know your server is alive

### Verify the production build

- [ ] Run `npm run typecheck` and fix any errors
- [ ] Run `npm run build`, then `npm start`
- [ ] Test every endpoint against the compiled version — `dist/` is what a real server runs, so it must work too
- [ ] Stop the server

### Document your API

- [ ] Finish the endpoint table in your project `README.md`, adding an example request and response for each route
- [ ] Include how to run it: `npm install`, copy `.env.example` to `.env`, `npm run dev`

### Save your progress

- [ ] Commit your changes: `git add . && git commit -m "Add env config, CORS and health check"`

## What You Should Understand

- Configuration that changes per environment (port, origins, credentials) belongs in the environment, not in code
- `process.env` holds those values; Node loads `.env` files with the built-in `--env-file` flag
- `.env` is ignored by git and `.env.example` is committed, so teammates know which keys they need
- **CORS** is a browser security rule: a page from one origin cannot read a response from another origin unless the server allows it
- An **origin** is scheme + host + port — `http://localhost:5173` and `http://localhost:3000` are different origins
- `curl` and other non-browser clients ignore CORS entirely; it protects users, not servers
- A health endpoint is how hosting platforms and monitoring tools check your service

## Congratulations!

You've built a complete backend API on its own. You can now:

- Set up a Node.js + TypeScript project from scratch
- Explain what an HTTP request and response actually contain
- Build REST endpoints with Hono for the full CRUD cycle
- Return the right status codes and validate incoming data
- Handle errors in one place without crashing the server
- Persist data so it survives a restart
- Configure the server per environment and allow a specific frontend origin

Your API is running and reachable — but nothing is using it yet. That's next.

> Next section: [4. Basic Web App](../4-basic-web-app/0-combine-projects.md)
