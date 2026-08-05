# Task 6: Deploy the Whole App

[← Back to Beginner Tasks](../index.md)

In [1. Basic Frontend](../1-basic-frontend/5-deploy.md) you deployed static files. A full web app is harder: two programs, two hosts, and they have to find each other.

## Tasks

### Get ready

- [ ] Push `taskflow-app` to a new GitHub repository
- [ ] Confirm `node_modules/`, `dist/`, `.env` and `data/` are **not** in the repository — check on github.com, not just locally
- [ ] Confirm `client/.env.example` and `server/.env.example` **are** there

### Deploy the API first

The frontend needs the API's URL, so the backend goes first.

- [ ] Pick a host that runs Node processes — [Render](https://render.com/), [Railway](https://railway.app/) and [Fly.io](https://fly.io/) all have free or cheap tiers
- [ ] Create a new **Web Service** from your GitHub repository
- [ ] Set the root directory to `server`
- [ ] Set the build command: `npm install && npm run build`
- [ ] Set the start command: `npm start`
- [ ] Set environment variables in the host's dashboard (not in a file):
  - `PORT` — most hosts set this automatically; your code already reads `process.env.PORT`
  - `CLIENT_ORIGIN` — put a placeholder for now, you'll fix it once the frontend exists
- [ ] Deploy, then open `https://your-api.onrender.com/health` and confirm you get `{"status":"ok",...}`
- [ ] Test an endpoint from your own machine:
  ```bash
  curl https://your-api.onrender.com/api/tasks
  ```

> [!NOTE]
> Your data lives in `data/tasks.json` on the server's disk. Many hosts wipe that disk on every deploy and restart, so tasks may vanish. That is not a bug in your code — it's why real apps use a database, which is the [Intermediate](../../intermediate/index.md) track.

### Deploy the frontend

- [ ] Use [Vercel](https://vercel.com/) or [Netlify](https://www.netlify.com/) — both host static builds well
- [ ] Create a new project from the same repository
- [ ] Set the root directory to `client`
- [ ] Confirm the build command is `npm run build` and the output directory is `dist`
- [ ] Add the environment variable `VITE_API_URL` = `https://your-api.onrender.com`
- [ ] Deploy and open the URL

### Connect the two

- [ ] Your frontend is live but probably shows an error — open DevTools and read it
- [ ] If it's a CORS error, go back to the API host and set `CLIENT_ORIGIN` to your real frontend URL (for example `https://taskflow-yourname.vercel.app`)
- [ ] Redeploy or restart the API so it picks up the new value
- [ ] Refresh the frontend and confirm tasks load
- [ ] Add, toggle and delete a task on the live site
- [ ] Confirm from your terminal that the live API really changed:
  ```bash
  curl https://your-api.onrender.com/api/tasks
  ```

### Check it from another device

- [ ] Open the frontend URL on your phone
- [ ] Add a task there and refresh your laptop — the same data appears
- [ ] That's the difference a backend makes: the data is no longer trapped in one browser
- [ ] Send the URL to someone and let them use your app

### Finish the documentation

- [ ] Update your root `README.md` with:
  - [ ] The live frontend and API URLs
  - [ ] The endpoint table from [3. REST API Design](../3-basic-backend/3-rest-api-design.md)
  - [ ] Local setup steps for both halves
  - [ ] Which environment variables each half needs
- [ ] Commit and push: `git add . && git commit -m "Document deployment" && git push`

## What You Should Understand

- A static site host serves files; a backend needs a host that keeps a **process** running
- Deploy order matters — the frontend build needs the API URL, so the API goes first
- Environment variables are set in the host's dashboard, never committed
- `CLIENT_ORIGIN` on the server and `VITE_API_URL` on the client are two halves of the same connection
- A CORS error in production means those two values disagree
- Frontend env vars are baked in at build time, so changing one requires a **rebuild**, not just a restart
- Server disks are often temporary; durable data belongs in a database
- Free tiers usually sleep when idle — the first request after a pause can take many seconds

## Congratulations!

You've built and shipped a real web application. You can now:

- Run a frontend and a backend as two cooperating programs
- Replace browser storage with a server as the source of truth
- Read and write data over HTTP with `fetch`
- Handle loading, error and empty states like a real product
- Share one type definition across the whole stack
- Configure each environment instead of hardcoding URLs
- Deploy both halves and connect them in production

Ready for more? The [Intermediate](../../intermediate/index.md) track adds databases, authentication, and testing.

> Previous: [5. Config & the Vite Proxy](5-config-and-proxy.md)
