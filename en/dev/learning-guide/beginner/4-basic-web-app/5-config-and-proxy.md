# Task 5: Config & the Vite Proxy

[← Back to Beginner Tasks](../index.md)

`http://localhost:3000` is hardcoded in your client. That address will be wrong the moment you deploy.

## Tasks

### Move the API URL into the environment

- [ ] Create `client/.env`:
  ```
  VITE_API_URL=http://localhost:3000
  ```
- [ ] Create `client/.env.example` with the key and no value, and commit that one
- [ ] Confirm `.env` is in your `.gitignore`
- [ ] Read it in `client/src/api/config.ts`:
  ```typescript
  export const API_URL = import.meta.env.VITE_API_URL ?? "http://localhost:3000";
  ```
- [ ] Restart the Vite dev server — **env changes are only read at startup**
- [ ] Confirm the app still loads tasks
- [ ] Understand the `VITE_` prefix: Vite only exposes variables starting with it. Anything else stays hidden from the browser bundle.

> [!WARNING]
> Everything in a frontend env variable is **public** — it ships inside the JavaScript the browser downloads. Never put a password, API secret, or database URL in `client/.env`. Those belong in `server/.env` only.

### Use the proxy in development

- [ ] Add a proxy to `client/vite.config.ts`:
  ```typescript
  export default defineConfig({
    plugins: [react()],
    server: {
      proxy: {
        "/api": "http://localhost:3000",
      },
    },
  });
  ```
- [ ] Point the client at its own origin by setting `client/.env` to:
  ```
  VITE_API_URL=
  ```
- [ ] With `API_URL` empty, your calls become `fetch("/api/tasks")` — same origin as the page
- [ ] Restart the dev server and confirm the app still works
- [ ] Open the Network tab: the request now goes to `localhost:5173/api/tasks`, and Vite forwards it to the API
- [ ] Confirm no CORS header is involved at all — same origin means the rule never applies

### Compare the two approaches

- [ ] Understand what you now have:

  | | Direct call + CORS | Vite proxy |
  |---|---|---|
  | Client requests | `http://localhost:3000/api/tasks` | `/api/tasks` |
  | Needs CORS in dev | Yes | No |
  | Works in production | Yes, with the deployed URL | No — the proxy is a dev-server feature |

- [ ] Keep the `cors` middleware on the server. Production has no Vite dev server, so the deployed frontend will need it.

### Check the production build

- [ ] Build the client: `cd client && npm run build`
- [ ] Look inside `client/dist/` — plain HTML, CSS and JS, no React, no Vite, no proxy
- [ ] Preview the build: `npm run preview` and open the URL it prints (port 4173)
- [ ] Confirm the app **fails** to load tasks — `npm run preview` doesn't run your dev proxy
- [ ] Fix it by setting the real API URL for builds in `client/.env.production`:
  ```
  VITE_API_URL=http://localhost:3000
  ```
- [ ] Rebuild, preview again, and confirm it works
- [ ] Add `http://localhost:4173` to your server's `CLIENT_ORIGIN` handling, or temporarily set `CLIENT_ORIGIN=http://localhost:4173` to see the CORS rule from the other side

### Save your progress

- [ ] Commit: `git add . && git commit -m "Read the API URL from env and add a dev proxy"`

## What You Should Understand

- Hardcoded URLs are the number one reason an app works locally and breaks in production
- `import.meta.env.VITE_*` is how Vite exposes environment variables to browser code
- Frontend env values are baked into the build at **build time** and are visible to anyone — they are not secrets
- The Vite proxy makes the API look like it's on the same origin, which sidesteps CORS during development only
- `npm run build` produces static files; nothing from `vite.config.ts` runs in production
- `.env` for local values, `.env.production` for build values, `.env.example` committed as documentation
- Every environment (dev, preview, production) has its own URLs — that's exactly why the value is configurable

> Next: [6. Deploy the Whole App](6-deploy.md)
