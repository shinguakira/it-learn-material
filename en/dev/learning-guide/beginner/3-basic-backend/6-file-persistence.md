# Task 6: Persist to a File

[← Back to Beginner Tasks](../index.md)

Restart your server and every task you created disappears. Fix that by writing to disk.

## Tasks

### See the problem

- [ ] Create a task with `curl`, confirm it's in `GET /api/tasks`
- [ ] Stop the server (`Ctrl + C`) and start it again
- [ ] Confirm your task is gone — the array only ever lived in the process's memory

### Build a store

- [ ] Create `src/store/taskStore.ts`:
  ```typescript
  import { readFile, writeFile, mkdir } from "node:fs/promises";
  import { dirname } from "node:path";
  import type { Task } from "../types/task.js";

  const FILE = "data/tasks.json";

  let tasks: Task[] = [];

  export async function load(): Promise<void> {
    try {
      const text = await readFile(FILE, "utf-8");
      tasks = JSON.parse(text) as Task[];
      console.log(`Loaded ${tasks.length} tasks from ${FILE}`);
    } catch (err) {
      if ((err as NodeJS.ErrnoException).code === "ENOENT") {
        tasks = [];
        console.log(`No ${FILE} yet — starting empty`);
        return;
      }
      throw err;
    }
  }

  async function save(): Promise<void> {
    await mkdir(dirname(FILE), { recursive: true });
    await writeFile(FILE, JSON.stringify(tasks, null, 2), "utf-8");
  }

  export function getAll(): Task[] {
    return tasks;
  }

  export function getById(id: number): Task | undefined {
    return tasks.find((t) => t.id === id);
  }

  export async function add(task: Task): Promise<Task> {
    tasks.push(task);
    await save();
    return task;
  }

  export async function replace(id: number, updated: Task): Promise<Task | undefined> {
    const index = tasks.findIndex((t) => t.id === id);
    if (index === -1) return undefined;
    tasks[index] = updated;
    await save();
    return updated;
  }

  export async function remove(id: number): Promise<boolean> {
    const index = tasks.findIndex((t) => t.id === id);
    if (index === -1) return false;
    tasks.splice(index, 1);
    await save();
    return true;
  }

  export function nextId(): number {
    return tasks.length > 0 ? Math.max(...tasks.map((t) => t.id)) + 1 : 1;
  }
  ```

### Use the store in your routes

- [ ] Import it in `src/index.ts`:
  ```typescript
  import * as store from "./store/taskStore.js";
  ```
- [ ] Load the data **before** the server starts listening:
  ```typescript
  await store.load();

  serve({ fetch: app.fetch, port: PORT }, (info) => {
    console.log(`Listening on http://localhost:${info.port}`);
  });
  ```
- [ ] Replace every use of the old `tasks` array with a store call — for example:
  ```typescript
  app.get("/api/tasks", (c) => {
    return c.json(store.getAll());
  });

  app.post("/api/tasks", async (c) => {
    let body: unknown;
    try {
      body = await c.req.json();
    } catch {
      return c.json({ error: "Body must be valid JSON" }, 400);
    }

    const errors = validateNewTask(body);
    if (errors.length > 0) {
      return c.json({ error: "Invalid task", details: errors }, 400);
    }

    // Validation already guaranteed the shape; the defaults keep TypeScript happy.
    const input = body as Partial<Task>;

    const created = await store.add({
      id: store.nextId(),
      title: input.title ?? "",
      description: input.description ?? "",
      priority: input.priority ?? "medium",
      completed: false,
      dueDate: input.dueDate,
      notes: input.notes,
    });

    return c.json(created, 201);
  });
  ```
- [ ] Update PUT, PATCH and DELETE the same way — `await` the store call and return the result
- [ ] Delete the old `src/data/tasks.ts` import from `index.ts`

### Prove it works

- [ ] Create a task with `curl`
- [ ] Open `data/tasks.json` in VS Code and see it written to disk, nicely indented
- [ ] Restart the server and confirm the task is **still there**
- [ ] Delete a task and watch it disappear from the file
- [ ] Add `data/` to `.gitignore` — your local test data is not part of the project

### Save your progress

- [ ] Commit your changes: `git add . && git commit -m "Persist tasks to a JSON file"`

## What You Should Understand

- Anything in a variable is lost when the process stops; files survive restarts
- `node:fs/promises` gives you `async`/`await` file access instead of callbacks
- `await` pauses inside an `async` function until the operation finishes — file I/O is not instant
- Catching the `ENOENT` error code is how you handle "the file doesn't exist yet" without crashing
- `JSON.stringify(data, null, 2)` writes readable, indented JSON — great while learning
- The **store** hides *how* data is saved from the routes; swapping JSON for a database later touches only this file
- A JSON file is fine for one process and a handful of records. Real apps use a database for concurrent writes, searching, and relationships — that's the [Intermediate](../../intermediate/index.md) track
- Top-level `await` works because your project is an ES module (`"type": "module"`)

> Next: [7. Config, CORS & Ready to Connect](7-config-cors-ready.md)
