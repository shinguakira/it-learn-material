# Task 2: Database & Migrations with Prisma

[← Back to Intermediate Tasks](index.md)

> Reference: [Databases](../../backend/common/databases/) — Learn about data storage

Your API stores tasks in `data/tasks.json`. That was honest for learning and wrong for production. Replace it — and learn how schema changes are managed over time.

## Tasks

### Understand why the file has to go

- [ ] List the actual problems with the JSON file:
  - [ ] The whole file is rewritten on **every** write — two simultaneous requests can lose each other's changes
  - [ ] Finding one task means loading every task into memory
  - [ ] Most hosting platforms wipe the disk on deploy, as you saw in [Deploy the Whole App](../beginner/4-basic-web-app/6-deploy.md)
  - [ ] There is no way to relate tasks to anything else — users, projects, tags
- [ ] Notice the one thing you did right: routes never touch storage directly, they call `store`. That's the seam you're about to use.

### Install Prisma

- [ ] In `server/`, install Prisma:
  ```bash
  npm install --save-dev prisma
  npm install @prisma/client
  ```
- [ ] Initialize it with SQLite — a real SQL database that lives in a single file, perfect for learning:
  ```bash
  npx prisma init --datasource-provider sqlite
  ```
- [ ] Look at what appeared: `prisma/schema.prisma` and a `DATABASE_URL` line in `.env`
- [ ] Set the URL in `server/.env`:
  ```
  DATABASE_URL="file:./dev.db"
  ```
- [ ] Add `*.db` and `*.db-journal` to `.gitignore` — a local database is not source code

### Describe your data

- [ ] Write the model in `prisma/schema.prisma`:
  ```prisma
  model Task {
    id          Int      @id @default(autoincrement())
    title       String
    description String   @default("")
    priority    String   @default("medium")
    completed   Boolean  @default(false)
    dueDate     String?
    notes       String?
    createdAt   DateTime @default(now())
  }
  ```
- [ ] Notice `priority` is a `String`, not an enum — **SQLite has no enum type**, so Prisma cannot generate one here. Your runtime validation from [Validation & Error Handling](../beginner/3-basic-backend/5-validation-and-errors.md) is what keeps the values legal.
- [ ] Notice `?` marks a nullable column — the same meaning as optional in TypeScript

### Your first migration

- [ ] Create it:
  ```bash
  npx prisma migrate dev --name init
  ```
- [ ] Open the generated file under `prisma/migrations/<timestamp>_init/migration.sql` and **read the SQL**. Prisma wrote `CREATE TABLE` for you; it is not magic, and you should be able to read it.
- [ ] Understand what the command did, in order: generate SQL → apply it to `dev.db` → regenerate the typed client
- [ ] Confirm `prisma/migrations/` is committed to git. Migrations are source code — they are the history of your schema.

### Swap the store's insides

- [ ] Create the client in `src/db.ts`:
  ```typescript
  import { PrismaClient } from "@prisma/client";

  export const prisma = new PrismaClient();
  ```
- [ ] Rewrite `src/store/taskStore.ts` to use it, **keeping the same exported function names**:
  ```typescript
  import { prisma } from "../db.js";
  import type { Task } from "../../../shared/types/task.js";

  export async function getAll(): Promise<Task[]> {
    return prisma.task.findMany({ orderBy: { id: "asc" } }) as Promise<Task[]>;
  }

  export async function getById(id: number): Promise<Task | null> {
    return prisma.task.findUnique({ where: { id } }) as Promise<Task | null>;
  }

  export async function add(input: Omit<Task, "id">): Promise<Task> {
    return prisma.task.create({ data: input }) as Promise<Task>;
  }

  export async function update(id: number, changes: Partial<Task>): Promise<Task> {
    return prisma.task.update({ where: { id }, data: changes }) as Promise<Task>;
  }

  export async function remove(id: number): Promise<void> {
    await prisma.task.delete({ where: { id } });
  }
  ```
- [ ] Delete `load()`, `save()` and `nextId()` — the database handles loading, writing and id generation now
- [ ] Update your routes: every store call is `async`, and `getAll()` returns a promise
- [ ] Remove the `await store.load()` call before `serve(...)`
- [ ] Run `npm run dev` and exercise every endpoint with `curl`
- [ ] Notice how few route changes were needed. That is the payoff for hiding storage behind a module.

### Handle "not found" properly

- [ ] Delete a task that doesn't exist: `curl -i -X DELETE http://localhost:3000/api/tasks/9999`
- [ ] You get a `500` — Prisma throws when the row is missing
- [ ] Check first, then act:
  ```typescript
  const existing = await store.getById(id);
  if (!existing) {
    return c.json({ error: `Task ${id} not found` }, 404);
  }
  ```
- [ ] Retry and confirm you get `404`

### Seed some data

- [ ] Create `prisma/seed.ts`:
  ```typescript
  import { PrismaClient } from "@prisma/client";

  const prisma = new PrismaClient();

  await prisma.task.createMany({
    data: [
      { title: "Learn SQL basics", description: "SELECT, INSERT, UPDATE", priority: "high" },
      { title: "Run a migration", description: "Then read the generated SQL", priority: "medium" },
    ],
  });

  console.log("Seeded");
  await prisma.$disconnect();
  ```
- [ ] Register it in `package.json`:
  ```json
  "prisma": { "seed": "tsx prisma/seed.ts" }
  ```
- [ ] Run `npx prisma db seed` and confirm the rows exist: `curl http://localhost:3000/api/tasks`

### Change the schema — the real lesson

- [ ] Add a field to the model:
  ```prisma
  tags String @default("")
  ```
- [ ] Create a second migration:
  ```bash
  npx prisma migrate dev --name add_tags
  ```
- [ ] Confirm your existing rows **survived** and got the default value — this is why migrations exist instead of "delete the database and start over"
- [ ] Look at `prisma/migrations/` — you now have a numbered history that any teammate can replay from scratch
- [ ] Add `tags` to the shared `Task` type and confirm both halves still typecheck

### Inspect and reset

- [ ] Open the visual browser: `npx prisma studio`
- [ ] Edit a row there and confirm the change appears through your API
- [ ] Learn the escape hatch for local mistakes: `npx prisma migrate reset` — drops everything, replays every migration, re-seeds. **Local only.**
- [ ] Learn the production command: `npx prisma migrate deploy` — applies pending migrations without generating or resetting anything. You'll use it in Task 6.

### Save your progress

- [ ] Commit: `git add . && git commit -m "Replace the JSON file store with Prisma and SQLite"`

## What You Should Understand

- A database gives you concurrent writes, indexed lookups, and durability — a JSON file gives you none of them
- **Prisma** is an ORM: you describe models, it generates a typed client and the SQL
- The **schema** is what you want; a **migration** is the numbered, reviewable step that gets an existing database there
- Migrations are committed source code — that's how a teammate's empty database becomes identical to yours
- `migrate dev` is for development (creates + applies + regenerates), `migrate deploy` is for production (applies only), `migrate reset` destroys data
- Never edit an applied migration; write a new one. The history has to stay replayable
- SQLite has no enum type, so some Prisma features are provider-specific — switching to PostgreSQL later means changing `provider` and re-generating
- Prisma's generated types are only as true as your schema; incoming JSON still needs runtime validation
- Because the routes only ever called `store`, swapping the entire storage engine touched one file

> Next: [3. Testing the Backend](3-testing-the-backend.md)
