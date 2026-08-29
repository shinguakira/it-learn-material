# Task 0: One Repo, Two Apps

[← Back to Beginner Tasks](../index.md)

You have two finished projects: the React app from [2. Basic React](../2-basic-react/0-setup-vite-react.md) and the API from [3. Basic Backend](../3-basic-backend/0-setup-node-typescript.md). They have never spoken to each other. Put them side by side first.

## Tasks

### Build the folder structure

- [ ] Create a new folder for the combined app:
  ```bash
  mkdir taskflow-app
  cd taskflow-app
  ```
- [ ] Copy your React project into `client/` and your API project into `server/`, so you get:
  ```
  taskflow-app/
  ├── client/          # React + Vite + TypeScript  (port 5173)
  │   ├── src/
  │   └── package.json
  ├── server/          # Hono + TypeScript           (port 3000)
  │   ├── src/
  │   └── package.json
  └── README.md
  ```
- [ ] Do **not** copy `node_modules/` — run `npm install` inside `client/` and inside `server/` instead
- [ ] Confirm each still has its own `package.json`; they are two separate programs with separate dependencies

### Run both at once

- [ ] Open two terminals in VS Code (`Ctrl + Shift + ~` opens another)
- [ ] Terminal 1: `cd server` then `npm run dev` — API on `http://localhost:3000`
- [ ] Terminal 2: `cd client` then `npm run dev` — app on `http://localhost:5173`
- [ ] Open both URLs in your browser and confirm each works on its own
- [ ] Understand what you're looking at: two independent processes, on two ports, that don't know about each other yet

### One git repository

- [ ] Delete the `.git` folder inside `client/` and inside `server/` (the combined project gets one history)
- [ ] From `taskflow-app/`, run `git init`
- [ ] Create a root `.gitignore`:
  ```
  node_modules/
  dist/
  .env
  data/
  ```
- [ ] Write a root `README.md` explaining how to run both halves:
  ```markdown
  # TaskFlow

  A task manager: React frontend + Hono API.

  ## Run it

  Terminal 1 — API:      cd server && npm install && npm run dev
  Terminal 2 — frontend: cd client && npm install && npm run dev

  Frontend: http://localhost:5173
  API:      http://localhost:3000
  ```
- [ ] Commit: `git add . && git commit -m "Combine client and server into one repository"`

### Optional: one command to start both

- [ ] In `taskflow-app/`, run `npm init -y` and install a runner:
  ```bash
  npm install --save-dev concurrently
  ```
- [ ] Add a script to the root `package.json`:
  ```json
  "scripts": {
    "dev": "concurrently \"npm --prefix server run dev\" \"npm --prefix client run dev\""
  }
  ```
- [ ] Run `npm run dev` from the root and confirm both servers start in one terminal

## What You Should Understand

- A web app is normally **two programs**: a frontend the browser downloads, and a backend that holds the data
- They run on different ports, start separately, and can be deployed to completely different places
- The browser only ever runs the frontend — it reaches the backend over HTTP, exactly like `curl` did
- Keeping them in one repository ("monorepo") is convenient for learning and for keeping the two in sync
- Each half keeps its own `package.json`, because they need different dependencies
- Nothing is connected yet: the frontend still reads from localStorage, and the API still has no clients

> Next: [1. Read from the API](1-fetch-tasks-from-api.md)
