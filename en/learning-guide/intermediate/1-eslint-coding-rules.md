# Task 1: Coding Rules with ESLint

[← Back to Intermediate Tasks](index.md)

The compiler decides what is *valid*. A linter decides what is *allowed on this team*. Those are different questions.

## Tasks

### Set up ESLint on the server

- [ ] Your client already has ESLint from [Prettier & ESLint](../beginner/2-basic-react/8-prettier-eslint.md). The server does not. Fix that:
  ```bash
  cd server
  npm install --save-dev eslint @eslint/js typescript-eslint
  ```
- [ ] Create `server/eslint.config.js` — ESLint 9 uses **flat config**, a plain JavaScript file that exports an array:
  ```javascript
  import js from "@eslint/js";
  import tseslint from "typescript-eslint";

  export default tseslint.config(
    { ignores: ["dist/**", "node_modules/**"] },
    js.configs.recommended,
    ...tseslint.configs.recommended,
  );
  ```
- [ ] Add the scripts to `server/package.json`:
  ```json
  "lint": "eslint .",
  "lint:fix": "eslint . --fix"
  ```
- [ ] Run `npm run lint` and read every complaint
- [ ] Fix them — do not silence them yet

### See what a rule is

- [ ] Write some deliberately sloppy code in a scratch file:
  ```typescript
  const unused = 42;
  let neverReassigned = "hello";
  console.log(neverReassigned);
  ```
- [ ] Run `npm run lint` and note which rules fired (`no-unused-vars`, `prefer-const`)
- [ ] Run `npm run lint:fix` and see `let` become `const` automatically
- [ ] Understand the split: some rules are **auto-fixable**, most are not. A rule that changes meaning can never be auto-fixed safely.
- [ ] Delete the scratch file

### Type-aware rules — the reason to lint TypeScript

- [ ] Enable rules that use type information in `server/eslint.config.js`:
  ```javascript
  export default tseslint.config(
    { ignores: ["dist/**", "node_modules/**"] },
    js.configs.recommended,
    ...tseslint.configs.recommendedTypeChecked,
    {
      languageOptions: {
        parserOptions: {
          projectService: true,
          tsconfigRootDir: import.meta.dirname,
        },
      },
    },
  );
  ```
- [ ] Write a bug that the compiler happily accepts:
  ```typescript
  async function saveIt() {
    await Promise.resolve();
  }

  function run() {
    saveIt(); // no await — errors here disappear silently
  }
  ```
- [ ] Run `npm run typecheck` — **it passes**
- [ ] Run `npm run lint` — `no-floating-promises` catches it
- [ ] Understand what you just proved: the linter found a real bug the compiler cannot see. That is what type-aware linting buys you.
- [ ] Delete the example

### Decide your team's rules

- [ ] Add a rules block and choose deliberately:
  ```javascript
  {
    rules: {
      "@typescript-eslint/no-explicit-any": "error",
      "@typescript-eslint/no-unused-vars": ["error", { argsIgnorePattern: "^_" }],
      "no-console": ["warn", { allow: ["warn", "error"] }],
      eqeqeq: ["error", "always"],
    },
  }
  ```
- [ ] Understand the three levels: `"off"`, `"warn"` (visible, not blocking), `"error"` (blocks CI)
- [ ] For each rule above, write one sentence in your README explaining *why* your team wants it. A rule nobody can justify will be disabled the first time it's inconvenient.
- [ ] Note the `argsIgnorePattern` — this is how you tell the linter that `_unused` is intentional

### Linting is not formatting

- [ ] Understand the boundary: ESLint judges **code quality**, Prettier decides **how it looks**. Overlapping them causes fights between the two tools.
- [ ] Install the bridge that switches off every formatting rule in ESLint:
  ```bash
  npm install --save-dev eslint-config-prettier
  ```
- [ ] Add it **last** in your config array, so it can override what came before:
  ```javascript
  import prettier from "eslint-config-prettier";

  export default tseslint.config(
    // ...everything else
    prettier,
  );
  ```
- [ ] Confirm `npm run lint` no longer complains about spacing or quotes

### Make it unavoidable

- [ ] Turn warnings into failures for CI:
  ```json
  "lint": "eslint . --max-warnings 0"
  ```
- [ ] Install the ESLint extension in VS Code and confirm errors appear underlined as you type
- [ ] Understand the feedback loop: editor (seconds) → `npm run lint` (before commit) → CI (before merge). Each layer is slower but harder to skip.
- [ ] Run `npm run lint` in **both** `client/` and `server/` and get both to zero

### Save your progress

- [ ] Commit: `git add . && git commit -m "Add ESLint with type-aware rules to the server"`

## What You Should Understand

- A **linter** enforces conventions and catches risky patterns; a **compiler** enforces correctness of types. They overlap very little
- ESLint 9's flat config is ordinary JavaScript — later entries override earlier ones, so order matters
- **Type-aware** rules read the type checker's output and catch bugs like unawaited promises that pure syntax rules cannot
- `"error"` blocks the pipeline, `"warn"` informs; `--max-warnings 0` removes the difference in CI
- Auto-fixable rules are the ones where the fix cannot change behavior
- Formatting belongs to Prettier; `eslint-config-prettier` prevents the two tools from disagreeing
- Rules exist to encode team decisions. Undocumented rules get deleted; documented ones get followed
- Every layer of feedback — editor, pre-commit, CI — catches what the previous layer let through

> Next: [2. Database & Migrations with Prisma](2-database-migrations-prisma.md)
