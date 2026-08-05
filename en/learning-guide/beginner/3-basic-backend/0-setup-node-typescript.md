# Task 0: Setup Node.js + TypeScript

[← Back to Beginner Tasks](../index.md)

> Reference: [Node.js](../../../backend/typescript/nodejs/) — Learn about the server-side runtime

Build the **backend** for TaskFlow: a server that stores tasks and answers requests. In this whole section there is **no frontend** — you will test everything with your terminal and browser. Connecting it to React comes in the next section.

## Tasks

### Check your tools

- [ ] Check your Node.js version: `node --version` — you need **20 or newer**
- [ ] If it's older, install the current LTS from [nodejs.org](https://nodejs.org/)

### Create the project

- [ ] Create a folder and enter it:
  ```bash
  mkdir taskflow-api
  cd taskflow-api
  ```
- [ ] Create `package.json`: `npm init -y`
- [ ] Install the TypeScript tools (all dev-only — the server runs plain JavaScript in production):
  ```bash
  npm install --save-dev typescript tsx @types/node
  ```
- [ ] Open `package.json` and add `"type": "module"` at the top level:
  ```json
  {
    "name": "taskflow-api",
    "version": "1.0.0",
    "type": "module"
  }
  ```

### Configure TypeScript

- [ ] Create `tsconfig.json` in the project root:
  ```json
  {
    "compilerOptions": {
      "target": "ES2022",
      "module": "nodenext",
      "moduleResolution": "nodenext",
      "rootDir": "src",
      "outDir": "dist",
      "strict": true,
      "esModuleInterop": true,
      "skipLibCheck": true
    },
    "include": ["src"]
  }
  ```
- [ ] Create the source folder and your first file, `src/index.ts`:
  ```typescript
  const message: string = "TaskFlow API is alive";
  console.log(message);
  ```

### Add scripts

- [ ] Replace the `"scripts"` section of `package.json`:
  ```json
  "scripts": {
    "dev": "tsx watch src/index.ts",
    "build": "tsc",
    "start": "node dist/index.js",
    "typecheck": "tsc --noEmit"
  }
  ```
- [ ] Run `npm run dev` — you should see `TaskFlow API is alive`
- [ ] Leave it running, change the message in `src/index.ts`, and save — `tsx watch` restarts automatically
- [ ] Stop it with `Ctrl + C`
- [ ] Run `npm run build`, then look inside the new `dist/` folder — that's your TypeScript compiled to JavaScript
- [ ] Run `npm start` and confirm the compiled version prints the same message

### Save your progress

- [ ] Create a `.gitignore` file:
  ```
  node_modules/
  dist/
  .env
  ```
- [ ] Initialize git and commit: `git init` then `git add .` and `git commit -m "Setup TaskFlow API with TypeScript"`

## What You Should Understand

- A **backend** is a program that runs on a server, not in the browser — it has no HTML, no CSS, no DOM
- Node.js is the runtime that lets you execute JavaScript outside a browser
- `tsx` runs TypeScript directly during development; `tsc` compiles it to JavaScript for production
- `--save-dev` means the package is only needed while developing — production runs the compiled `dist/` output
- `"type": "module"` tells Node to use modern `import`/`export` syntax instead of `require()`
- `outDir` and `rootDir` keep source (`src/`) and build output (`dist/`) separate
- `dist/` is generated, so it belongs in `.gitignore` — never commit build output

> Next: [1. Your First HTTP Server](1-http-server.md)
