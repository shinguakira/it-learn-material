# Task 1: Read from the API

[← Back to Beginner Tasks](../index.md)

Replace localStorage with a real server as the source of truth. This is the moment the two halves connect.

## Tasks

### Point the client at the API

- [ ] In `client/`, create `src/api/config.ts`:
  ```typescript
  export const API_URL = "http://localhost:3000";
  ```
- [ ] Create `src/api/tasks.ts` with your first API call:
  ```typescript
  import { API_URL } from "./config.js";
  import type { Task } from "../types/task";

  export async function fetchTasks(): Promise<Task[]> {
    const res = await fetch(`${API_URL}/api/tasks`);

    if (!res.ok) {
      throw new Error(`Failed to load tasks (${res.status})`);
    }

    return res.json();
  }
  ```
- [ ] Note the client imports **without** the `.js` extension — Vite resolves it, unlike Node. Different tools, different rules.

### Load tasks when the app starts

- [ ] Open `src/App.tsx` (or wherever `useLocalStorage` is used)
- [ ] Replace the localStorage state with plain state plus a fetch:
  ```tsx
  import { useState, useEffect } from "react";
  import { fetchTasks } from "./api/tasks";
  import type { Task } from "./types/task";

  function App() {
    const [tasks, setTasks] = useState<Task[]>([]);

    useEffect(() => {
      fetchTasks().then(setTasks);
    }, []);

    // ...rest of your component
  }
  ```
- [ ] Make sure the dependency array is `[]` — it must run once on mount, not on every render
- [ ] Start both servers and open `http://localhost:5173`

### Debug what you see

- [ ] If the list is empty, create a task from the terminal and refresh:
  ```bash
  curl -X POST http://localhost:3000/api/tasks -H "Content-Type: application/json" -d "{\"title\":\"Hello from the API\",\"priority\":\"high\"}"
  ```
- [ ] Open DevTools → **Network** tab, refresh the page, and find the request to `/api/tasks`
- [ ] Click it and inspect **Headers** (status, method, URL) and **Response** (the JSON your server sent)
- [ ] This is the same data `curl` showed you — the browser is just another HTTP client

### Meet the CORS error

- [ ] In `server/.env`, change `CLIENT_ORIGIN` to `http://localhost:9999` and restart the API
- [ ] Refresh the frontend and read the console error — the request was blocked
- [ ] Look at the Network tab: the request was sent and the server answered, but the browser refused to hand the data to your page
- [ ] Set `CLIENT_ORIGIN` back to `http://localhost:5173`, restart, and confirm it works again
- [ ] You now know exactly what a CORS error looks like and what causes it

### Remove the old storage

- [ ] Delete `src/hooks/useLocalStorage.ts` and its imports
- [ ] Open DevTools → Application → Local Storage and delete the old `taskflow-tasks` entry
- [ ] Confirm the app still shows tasks — they now come from the server
- [ ] Open the app in a second browser window: both show the same list, because both read the same server. localStorage could never do this.

### Save your progress

- [ ] Commit: `git add . && git commit -m "Load tasks from the API instead of localStorage"`

## What You Should Understand

- `fetch()` sends an HTTP request from the browser and returns a **Promise**
- `await res.json()` parses the response body — it's a second async step, because the body arrives separately
- `res.ok` is `true` for 200-299; a `404` or `500` does **not** make `fetch` throw, so you must check it yourself
- `useEffect(..., [])` runs once after the first render — the right place for a "load on start" call
- The browser can only render what it has; while the request is in flight, your state is still the empty array
- Server state is shared between all users and devices; localStorage was private to one browser
- The Network tab is your most important debugging tool for anything client-server

> Next: [2. Write through the API](2-create-update-delete.md)
