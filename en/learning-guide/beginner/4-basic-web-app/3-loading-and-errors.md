# Task 3: Loading, Errors & Empty States

[← Back to Beginner Tasks](../index.md)

localStorage was instant and never failed. The network is neither. Handle that.

## Tasks

### See the app with no server

- [ ] Stop the API server (`Ctrl + C` in the server terminal)
- [ ] Refresh the frontend — the page is blank or empty and the console shows a failed fetch
- [ ] A user would have no idea what went wrong. That's the bug you're fixing in this task.
- [ ] Start the API again

### Track loading and error state

- [ ] Add two more pieces of state next to your tasks:
  ```tsx
  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  ```
- [ ] Handle all three outcomes when loading:
  ```tsx
  useEffect(() => {
    fetchTasks()
      .then((data) => {
        setTasks(data);
        setError(null);
      })
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);
  ```
- [ ] Render each state:
  ```tsx
  if (loading) return <p>Loading tasks...</p>;
  if (error) return <p style={{ color: "crimson" }}>{error}</p>;
  ```

### Test each state deliberately

- [ ] **Error:** stop the API, refresh, and confirm you see a readable message instead of a blank page
- [ ] **Loading:** open DevTools → Network → set throttling to "Slow 3G", refresh, and watch the loading text
- [ ] Turn throttling back off
- [ ] **Empty:** delete every task and show a proper empty state instead of a bare list:
  ```tsx
  {tasks.length === 0 && <p>No tasks yet. Add your first one above.</p>}
  ```
- [ ] Understand the difference: *loading* means you don't know yet, *empty* means you know there is nothing

### Add a retry

- [ ] Move the loading logic into a function you can call again:
  ```tsx
  function loadTasks() {
    setLoading(true);
    fetchTasks()
      .then((data) => {
        setTasks(data);
        setError(null);
      })
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false));
  }

  useEffect(() => {
    loadTasks();
  }, []);
  ```
- [ ] Render a retry button with the error:
  ```tsx
  if (error) {
    return (
      <div>
        <p style={{ color: "crimson" }}>{error}</p>
        <button onClick={loadTasks}>Try again</button>
      </div>
    );
  }
  ```
- [ ] Test it: stop the API, refresh, start the API, click **Try again**, and watch the app recover

### Handle failing writes

- [ ] Wrap your add handler so a failure doesn't disappear silently:
  ```tsx
  async function handleAddTask(input: { title: string; description: string; priority: Task["priority"] }) {
    try {
      const created = await createTask(input);
      setTasks((prev) => [...prev, created]);
    } catch (err) {
      setError((err as Error).message);
    }
  }
  ```
- [ ] Do the same for toggle, edit and delete
- [ ] Test it: stop the API, try to add a task, and confirm you get a message rather than nothing
- [ ] Confirm the task does **not** appear in the list — never show data the server rejected

### Disable buttons while saving

- [ ] Add a `saving` state, set it around the request, and use it:
  ```tsx
  <button type="submit" disabled={saving}>
    {saving ? "Saving..." : "Add Task"}
  </button>
  ```
- [ ] With Slow 3G throttling on, confirm you can no longer double-submit by clicking twice

### Save your progress

- [ ] Commit: `git add . && git commit -m "Add loading, error and empty states"`

## What You Should Understand

- Every network call has three outcomes — pending, success, failure — and your UI needs all three
- A blank screen is a bug: the user cannot tell "loading" from "broken" from "nothing here"
- `.catch()` and `try`/`catch` are where user-facing error messages come from
- `.finally()` runs whether the call succeeded or failed — the right place to stop a spinner
- Empty is not the same as loading; showing "No tasks yet" while still fetching is misleading
- Never optimistically add data to the UI unless you also undo it when the server says no
- Disabling a submit button during a request prevents duplicate records from double-clicks
- Throttling in DevTools is how you test slow connections without owning a slow connection

> Next: [4. One Type for Both Sides](4-shared-types.md)
