# Task 4: Create, Update, Delete

[← Back to Beginner Tasks](../index.md)

Reading data is half an API. Now make it writable.

## Tasks

### Create a task (POST)

- [ ] Add the create endpoint to `src/index.ts`:
  ```typescript
  app.post("/api/tasks", async (c) => {
    const body = await c.req.json();
    const nextId = tasks.length > 0 ? Math.max(...tasks.map((t) => t.id)) + 1 : 1;

    const newTask: Task = {
      id: nextId,
      title: body.title,
      description: body.description ?? "",
      priority: body.priority ?? "medium",
      completed: false,
      dueDate: body.dueDate,
      notes: body.notes,
    };

    tasks.push(newTask);
    return c.json(newTask, 201);
  });
  ```
- [ ] Import the type at the top: `import type { Task } from "./types/task.js";`
- [ ] Create a task:
  ```bash
  curl -i -X POST http://localhost:3000/api/tasks -H "Content-Type: application/json" -d "{\"title\":\"Write the API\",\"priority\":\"high\"}"
  ```
- [ ] Confirm the status is `201 Created`, not `200`
- [ ] Confirm the response contains the **server-generated `id`** — the client never sends it
- [ ] Run `curl http://localhost:3000/api/tasks` and see your new task in the list

### Replace a task (PUT)

- [ ] Add the replace endpoint:
  ```typescript
  app.put("/api/tasks/:id", async (c) => {
    const id = Number(c.req.param("id"));
    const index = tasks.findIndex((t) => t.id === id);

    if (index === -1) {
      return c.json({ error: `Task ${id} not found` }, 404);
    }

    const body = await c.req.json();

    const updated: Task = {
      id,
      title: body.title,
      description: body.description ?? "",
      priority: body.priority ?? "medium",
      completed: body.completed ?? false,
      dueDate: body.dueDate,
      notes: body.notes,
    };

    tasks[index] = updated;
    return c.json(updated);
  });
  ```
- [ ] Test it:
  ```bash
  curl -X PUT http://localhost:3000/api/tasks/1 -H "Content-Type: application/json" -d "{\"title\":\"Learn REST properly\",\"priority\":\"low\",\"completed\":true}"
  ```
- [ ] Send the same request twice and confirm the result is identical both times — that is what **idempotent** means

### Update some fields (PATCH)

- [ ] Add the partial update endpoint:
  ```typescript
  app.patch("/api/tasks/:id", async (c) => {
    const id = Number(c.req.param("id"));
    const task = tasks.find((t) => t.id === id);

    if (!task) {
      return c.json({ error: `Task ${id} not found` }, 404);
    }

    const body = await c.req.json();

    if (body.title !== undefined) task.title = body.title;
    if (body.description !== undefined) task.description = body.description;
    if (body.priority !== undefined) task.priority = body.priority;
    if (body.completed !== undefined) task.completed = body.completed;
    if (body.dueDate !== undefined) task.dueDate = body.dueDate;
    if (body.notes !== undefined) task.notes = body.notes;

    return c.json(task);
  });
  ```
- [ ] Toggle just the `completed` flag without touching anything else:
  ```bash
  curl -X PATCH http://localhost:3000/api/tasks/2 -H "Content-Type: application/json" -d "{\"completed\":true}"
  ```
- [ ] Confirm the title and description survived — this is the difference between PATCH and PUT
- [ ] Your React app's checkbox will use exactly this endpoint

### Delete a task (DELETE)

- [ ] Add the delete endpoint:
  ```typescript
  app.delete("/api/tasks/:id", (c) => {
    const id = Number(c.req.param("id"));
    const index = tasks.findIndex((t) => t.id === id);

    if (index === -1) {
      return c.json({ error: `Task ${id} not found` }, 404);
    }

    tasks.splice(index, 1);
    return c.body(null, 204);
  });
  ```
- [ ] Test it:
  ```bash
  curl -i -X DELETE http://localhost:3000/api/tasks/1
  ```
- [ ] Confirm the status is `204 No Content` and the body is empty — there is nothing left to return
- [ ] Notice this handler is **not** `async`: it never reads a body, so there is nothing to await
- [ ] Confirm it's gone: `curl http://localhost:3000/api/tasks`

### Try the whole cycle

- [ ] Restart the server (`Ctrl + C`, then `npm run dev`)
- [ ] Notice your changes are gone and the seed data is back — everything lives in memory only. Task 6 fixes this.
- [ ] Run a full create → read → update → delete cycle with `curl` and watch each status code

### Save your progress

- [ ] Commit your changes: `git add . && git commit -m "Add create, update and delete endpoints"`

## What You Should Understand

- **CRUD** — Create, Read, Update, Delete — maps to POST, GET, PUT/PATCH, DELETE
- `201 Created` for a new resource, `204 No Content` for a successful delete, `200 OK` for everything else
- The **server** generates the `id`; trusting a client-supplied id lets clients overwrite each other's data
- **PUT replaces** the whole resource, **PATCH updates** only the fields you send
- **Idempotent** means repeating the same request gives the same result — GET, PUT and DELETE are, POST is not
- `c.body(null, 204)` sends an empty body, which is what `204` promises — `c.json()` would contradict the status
- Any handler that calls `await c.req.json()` must be `async`; handlers that don't, needn't be
- Data in a JavaScript array lives in the process's memory and dies with the process

> Next: [5. Validation & Error Handling](5-validation-and-errors.md)
