# Task 3: REST API Design

[← Back to Beginner Tasks](../index.md)

Design the real TaskFlow API and build its read endpoints. This is the same `Task` shape your React app already uses — that is what makes the two halves fit together later.

## Tasks

### Define the data

- [ ] Create `src/types/task.ts` — the same type as your React project:
  ```typescript
  export type Task = {
    id: number;
    title: string;
    description: string;
    priority: "high" | "medium" | "low";
    completed: boolean;
    dueDate?: string;
    notes?: string;
  };
  ```
- [ ] Create `src/data/tasks.ts` with some seed data:
  ```typescript
  import type { Task } from "../types/task.js";

  export const tasks: Task[] = [
    {
      id: 1,
      title: "Learn REST",
      description: "Understand resources and HTTP methods",
      priority: "high",
      completed: false,
    },
    {
      id: 2,
      title: "Build the API",
      description: "GET, POST, PUT, DELETE",
      priority: "medium",
      completed: false,
    },
  ];
  ```
- [ ] Notice the import ends in `.js` even though the file is `task.ts` — in Node's ES modules you import the **compiled** filename. TypeScript understands this and it is the correct style here.

### Plan the endpoints

- [ ] Write this table into your project `README.md` — designing before coding is the point of this task:

  | Method | Path | Purpose | Success |
  |--------|------|---------|---------|
  | GET | `/api/tasks` | List all tasks | 200 |
  | GET | `/api/tasks/:id` | Get one task | 200 |
  | POST | `/api/tasks` | Create a task | 201 |
  | PUT | `/api/tasks/:id` | Replace a task | 200 |
  | PATCH | `/api/tasks/:id` | Update some fields | 200 |
  | DELETE | `/api/tasks/:id` | Remove a task | 204 |

- [ ] Notice the path never contains a verb — `/api/getTasks` would be wrong. The **method** is the verb, the **path** is the thing.

### Build the read endpoints

- [ ] Import your data in `src/index.ts`:
  ```typescript
  import { tasks } from "./data/tasks.js";
  ```
- [ ] Return the whole list:
  ```typescript
  app.get("/api/tasks", (c) => {
    return c.json(tasks);
  });
  ```
- [ ] Return one task, or 404 when it doesn't exist:
  ```typescript
  app.get("/api/tasks/:id", (c) => {
    const id = Number(c.req.param("id"));
    const task = tasks.find((t) => t.id === id);

    if (!task) {
      return c.json({ error: `Task ${id} not found` }, 404);
    }

    return c.json(task);
  });
  ```
- [ ] Test all three cases:
  ```bash
  curl http://localhost:3000/api/tasks
  curl http://localhost:3000/api/tasks/1
  curl -i http://localhost:3000/api/tasks/999
  ```
- [ ] Confirm the last one really returns status `404`, not `200` with an error message inside

### Filter with query parameters

- [ ] Support `?completed=true` and `?priority=high`:
  ```typescript
  app.get("/api/tasks", (c) => {
    let result = tasks;

    const completed = c.req.query("completed");
    if (completed !== undefined) {
      result = result.filter((t) => t.completed === (completed === "true"));
    }

    const priority = c.req.query("priority");
    if (priority !== undefined) {
      result = result.filter((t) => t.priority === priority);
    }

    return c.json(result);
  });
  ```
- [ ] Test the filters:
  ```bash
  curl "http://localhost:3000/api/tasks?completed=false"
  curl "http://localhost:3000/api/tasks?priority=high"
  ```
- [ ] Confirm that `/api/tasks` with no query still returns everything

### Save your progress

- [ ] Commit your changes: `git add . && git commit -m "Add REST read endpoints for tasks"`

## What You Should Understand

- **REST** models your data as *resources* (tasks) addressed by URL, acted on by HTTP methods
- The path names the resource (`/api/tasks/1`); the method says what to do with it
- A collection endpoint (`/api/tasks`) returns an array; an item endpoint (`/api/tasks/1`) returns an object
- Status codes are part of your API's contract — `404` for a missing item is not optional politeness
- Query parameters (`?completed=true`) filter a collection; they are always strings, never booleans
- `return c.json(..., 404)` both sends the response and ends the handler — in Hono the response *is* the return value
- In Node ES modules, relative imports of your own files end in `.js`, even from TypeScript

> Next: [4. Create, Update, Delete](4-crud-endpoints.md)
