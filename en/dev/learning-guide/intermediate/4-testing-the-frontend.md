# Task 4: Testing the Frontend

[← Back to Intermediate Tasks](index.md)

> Reference: [Unit Testing](../../testing/unit-testing/) | [React](../../frontend/typescript/react/)

Backend tests call functions. Frontend tests have to pretend to be a person clicking things.

## Tasks

### Set up Vitest and Testing Library

- [ ] In `client/`, install the tools:
  ```bash
  npm install --save-dev vitest jsdom @testing-library/react @testing-library/user-event @testing-library/jest-dom
  ```
- [ ] Understand each one:
  - **vitest** — the runner, same as the server
  - **jsdom** — a fake DOM, because there is no browser in a terminal
  - **@testing-library/react** — renders components and finds elements the way a user would
  - **@testing-library/user-event** — realistic typing and clicking
  - **@testing-library/jest-dom** — assertions like `toBeInTheDocument()`
- [ ] Create `client/vitest.config.ts`:
  ```typescript
  import { defineConfig } from "vitest/config";
  import react from "@vitejs/plugin-react";

  export default defineConfig({
    plugins: [react()],
    test: {
      environment: "jsdom",
      globals: true,
      setupFiles: ["./src/test/setup.ts"],
    },
  });
  ```
- [ ] Create `client/src/test/setup.ts`:
  ```typescript
  import "@testing-library/jest-dom/vitest";
  ```
- [ ] Add the scripts to `client/package.json`:
  ```json
  "test": "vitest run",
  "test:watch": "vitest"
  ```

### Test one component

- [ ] Write `src/components/TaskCard.test.tsx`:
  ```tsx
  import { describe, it, expect, vi } from "vitest";
  import { render, screen } from "@testing-library/react";
  import userEvent from "@testing-library/user-event";
  import TaskCard from "./TaskCard";
  import type { Task } from "@shared/types/task";

  const task: Task = {
    id: 1,
    title: "Write a test",
    description: "A real one",
    priority: "high",
    completed: false,
  };

  describe("TaskCard", () => {
    it("shows the task title and description", () => {
      render(<TaskCard task={task} onToggle={vi.fn()} onDelete={vi.fn()} onEdit={vi.fn()} />);

      expect(screen.getByText("Write a test")).toBeInTheDocument();
      expect(screen.getByText("A real one")).toBeInTheDocument();
    });

    it("calls onDelete with the task id when the delete button is clicked", async () => {
      const onDelete = vi.fn();
      render(<TaskCard task={task} onToggle={vi.fn()} onDelete={onDelete} onEdit={vi.fn()} />);

      await userEvent.click(screen.getByRole("button", { name: /delete/i }));

      expect(onDelete).toHaveBeenCalledWith(1);
    });
  });
  ```
- [ ] Run `npm test` and fix whatever doesn't match your actual component
- [ ] Understand `vi.fn()`: a **mock function** that records how it was called, so you can assert on it

### Query like a user, not like a developer

- [ ] Understand the priority order for finding elements:
  1. `getByRole("button", { name: /delete/i })` — how assistive technology sees it
  2. `getByLabelText("Title")` — how a form field is labelled
  3. `getByText("Write a test")` — visible content
  4. `getByTestId("task-card")` — last resort
- [ ] Deliberately break a CSS class name in your component and re-run the tests — they still pass, because they never depended on styling
- [ ] Now change the delete button's visible label to "Remove" and re-run — the test fails
- [ ] Understand which failure you want: tests should break when **behavior users can see** changes, not when internals are refactored

### Mock the network

- [ ] Understand the problem: `App` calls the API on mount. A unit test must not depend on a running server.
- [ ] Replace the API module with a fake in `src/App.test.tsx`:
  ```tsx
  import { describe, it, expect, vi, beforeEach } from "vitest";
  import { render, screen } from "@testing-library/react";
  import App from "./App";

  vi.mock("./api/tasks", () => ({
    fetchTasks: vi.fn(),
    createTask: vi.fn(),
    updateTask: vi.fn(),
    deleteTask: vi.fn(),
  }));

  import { fetchTasks } from "./api/tasks";

  beforeEach(() => {
    vi.clearAllMocks();
  });

  describe("App", () => {
    it("shows the tasks returned by the API", async () => {
      vi.mocked(fetchTasks).mockResolvedValue([
        { id: 1, title: "From the fake API", description: "", priority: "low", completed: false },
      ]);

      render(<App />);

      expect(await screen.findByText("From the fake API")).toBeInTheDocument();
    });
  });
  ```
- [ ] Note `findByText` (async, waits) versus `getByText` (immediate) — data arrives after a promise resolves, so you must wait for it

### Test the states you built in beginner Task 3

- [ ] Add a test for each state from [Loading, Errors & Empty States](../beginner/4-basic-web-app/3-loading-and-errors.md):
  - [ ] **Loading** — assert the loading text is visible before the promise resolves
  - [ ] **Error** — `mockRejectedValue(new Error("Network down"))`, assert the message and the retry button appear
  - [ ] **Empty** — `mockResolvedValue([])`, assert the "No tasks yet" message appears
- [ ] Understand why this matters: these three states are nearly impossible to check by hand every release, and they're what users see on their worst day

### Save your progress

- [ ] Commit: `git add . && git commit -m "Add frontend component tests"`

## What You Should Understand

- Frontend tests run in **jsdom**, a fake DOM — fast, but it is not a real browser (Task 5 covers that)
- Test what the user experiences: rendered text, roles, and what happens on click
- Query by **role and label** first; querying by CSS class ties tests to styling and makes refactoring painful
- A test that breaks when you rename a class is a bad test; a test that breaks when you rename a button is a good one
- `vi.fn()` records calls so you can assert a handler fired with the right arguments
- `vi.mock()` swaps a whole module — the standard way to keep the network out of unit tests
- `findBy*` waits for async updates; `getBy*` does not. Using the wrong one is the most common flaky-test cause
- Loading, error and empty states are exactly what manual testing skips and users find

> Next: [5. E2E Testing](5-e2e-testing.md)
