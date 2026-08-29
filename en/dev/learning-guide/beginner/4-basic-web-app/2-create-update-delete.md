# Task 2: Write through the API

[← Back to Beginner Tasks](../index.md)

Reading works. Now make every button in your UI change data on the server.

## Tasks

### Finish the API module

- [ ] Add the write calls to `client/src/api/tasks.ts`:
  ```typescript
  export async function createTask(input: {
    title: string;
    description: string;
    priority: Task["priority"];
  }): Promise<Task> {
    const res = await fetch(`${API_URL}/api/tasks`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input),
    });

    if (!res.ok) {
      throw new Error(`Failed to create task (${res.status})`);
    }

    return res.json();
  }

  export async function updateTask(id: number, changes: Partial<Task>): Promise<Task> {
    const res = await fetch(`${API_URL}/api/tasks/${id}`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(changes),
    });

    if (!res.ok) {
      throw new Error(`Failed to update task ${id} (${res.status})`);
    }

    return res.json();
  }

  export async function deleteTask(id: number): Promise<void> {
    const res = await fetch(`${API_URL}/api/tasks/${id}`, { method: "DELETE" });

    if (!res.ok) {
      throw new Error(`Failed to delete task ${id} (${res.status})`);
    }
  }
  ```
- [ ] Notice `deleteTask` returns nothing — your server answers `204 No Content`, so there is no JSON to parse. Calling `res.json()` there would throw.

### Create

- [ ] Change your add-task handler to call the API and use the **server's** response:
  ```tsx
  async function handleAddTask(input: { title: string; description: string; priority: Task["priority"] }) {
    const created = await createTask(input);
    setTasks((prev) => [...prev, created]);
  }
  ```
- [ ] Delete any leftover client-side id generation (`Date.now()`, `tasks.length + 1`, ...) — the server owns ids now
- [ ] Add a task in the UI, then verify it from the terminal: `curl http://localhost:3000/api/tasks`
- [ ] Refresh the page and confirm it's still there

### Toggle and edit

- [ ] Change your toggle handler to PATCH only what changed:
  ```tsx
  async function handleToggle(id: number) {
    const task = tasks.find((t) => t.id === id);
    if (!task) return;

    const updated = await updateTask(id, { completed: !task.completed });
    setTasks((prev) => prev.map((t) => (t.id === id ? updated : t)));
  }
  ```
- [ ] Change your edit handler the same way, sending only the edited fields
- [ ] Toggle a task, refresh the page, and confirm the change survived
- [ ] Watch each PATCH appear in the Network tab

### Delete

- [ ] Change your delete handler:
  ```tsx
  async function handleDelete(id: number) {
    await deleteTask(id);
    setTasks((prev) => prev.filter((t) => t.id !== id));
  }
  ```
- [ ] Delete a task in the UI and confirm with `curl` that it's gone from the server too

### Check the whole flow

- [ ] Open the app in two browser windows side by side
- [ ] Add a task in window A, refresh window B, and see it appear
- [ ] Understand why B didn't update on its own: it only fetches on mount. Live updates need polling or WebSockets — that's beyond this section.

### Save your progress

- [ ] Commit: `git add . && git commit -m "Create, update and delete tasks through the API"`

## What You Should Understand

- `fetch` defaults to `GET`; anything else needs `method`, and a JSON body needs the `Content-Type` header
- The body must be a string — `JSON.stringify()` on the way out, `res.json()` on the way back
- Use the object the **server returns** to update state; it holds the real id and any defaults the server filled in
- PATCH sends only what changed, which is why the toggle doesn't need to resend the title
- Keeping all `fetch` calls in `src/api/` means your components never contain URLs — one place to change when the API moves
- Your UI state is now a **copy** of server state; every write must update both, or they drift apart
- Two browsers only agree because they both ask the same server — that is the whole point of a backend

> Next: [3. Loading, Errors & Empty States](3-loading-and-errors.md)
