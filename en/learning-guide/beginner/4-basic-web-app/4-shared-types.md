# Task 4: One Type for Both Sides

[← Back to Beginner Tasks](../index.md)

Right now `Task` is defined twice — once in `client/src/types/task.ts`, once in `server/src/types/task.ts`. Two copies drift apart. Make it one.

## Tasks

### Prove the problem

- [ ] In `server/src/types/task.ts`, rename `title` to `name` and restart the API
- [ ] Refresh the frontend — the list renders empty titles, and **TypeScript never complained**
- [ ] Understand why: the client compiled against its own copy of the type. It has no idea what the server actually sends.
- [ ] Undo the rename

### Create the shared folder

- [ ] Create `shared/types/task.ts` at the root of `taskflow-app/`:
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

  export type NewTask = Omit<Task, "id" | "completed">;
  export type TaskChanges = Partial<Omit<Task, "id">>;
  ```
- [ ] Your folders now look like:
  ```
  taskflow-app/
  ├── client/
  ├── server/
  └── shared/
      └── types/task.ts
  ```

### Use it in the server

- [ ] Delete `server/src/types/task.ts`
- [ ] Import from the shared folder instead:
  ```typescript
  import type { Task } from "../../../shared/types/task.js";
  ```
- [ ] Allow files outside `src/` in `server/tsconfig.json`:
  ```json
  {
    "compilerOptions": {
      "rootDir": "..",
      "outDir": "dist"
    },
    "include": ["src", "../shared"]
  }
  ```
- [ ] Run `npm run typecheck` in `server/` and fix any import paths
- [ ] Run `npm run build` and check where the output landed — with `rootDir: ".."` the compiler mirrors the folder structure, so your entry point is now `dist/server/src/index.js`
- [ ] Update the `start` script to match: `"start": "node --env-file=.env dist/server/src/index.js"`
- [ ] Confirm `npm start` still runs the API

### Use it in the client

- [ ] Delete `client/src/types/task.ts`
- [ ] Import from the shared folder:
  ```typescript
  import type { Task } from "../../shared/types/task";
  ```
- [ ] Add the folder to `client/tsconfig.json`:
  ```json
  "include": ["src", "../shared"]
  ```
- [ ] Optional — make the import readable with an alias in `client/vite.config.ts`:
  ```typescript
  import { defineConfig } from "vite";
  import react from "@vitejs/plugin-react";
  import { fileURLToPath, URL } from "node:url";

  export default defineConfig({
    plugins: [react()],
    resolve: {
      alias: {
        "@shared": fileURLToPath(new URL("../shared", import.meta.url)),
      },
    },
  });
  ```
  and the matching path in `client/tsconfig.json`:
  ```json
  "baseUrl": ".",
  "paths": { "@shared/*": ["../shared/*"] }
  ```
- [ ] With the alias set up, imports become `import type { Task } from "@shared/types/task";`
- [ ] Run `npm run dev` in `client/` and confirm the app still works

### Prove it's fixed

- [ ] Rename `title` to `name` in `shared/types/task.ts`
- [ ] Run `npm run typecheck` in **both** `client/` and `server/`
- [ ] Confirm **both** now fail to compile — one change, both sides caught it. That's the whole point.
- [ ] Undo the rename and confirm both typecheck cleanly again

### Use the helper types

- [ ] In the server, type your create handler input as `NewTask` and your patch input as `TaskChanges`
- [ ] In the client, use the same types in `src/api/tasks.ts` instead of the inline object shapes
- [ ] Confirm both sides typecheck

### Save your progress

- [ ] Commit: `git add . && git commit -m "Share the Task type between client and server"`

## What You Should Understand

- Frontend and backend agree on a **contract**: the exact shape of the JSON crossing between them
- Duplicated types are a contract nobody enforces — they stay correct only until someone edits one copy
- A shared file makes the contract real: break it, and both sides fail to compile before you ever run the app
- `Omit<Task, "id">` and `Partial<Task>` derive new types from one source instead of retyping fields
- Types are a **compile-time** guarantee only. The server must still validate incoming JSON at runtime — see [Validation & Error Handling](../3-basic-backend/5-validation-and-errors.md)
- `rootDir` controls the shape of the build output; widening it to include `shared/` changes your entry-point path
- Bigger teams publish the shared types as a package instead of importing across folders — same idea, more ceremony

> Next: [5. Config & the Vite Proxy](5-config-and-proxy.md)
