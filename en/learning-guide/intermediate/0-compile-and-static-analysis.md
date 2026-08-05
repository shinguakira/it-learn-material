# Task 0: Compile & Static Analysis

[← Back to Intermediate Tasks](index.md)

> Reference: [TypeScript](../../frontend/typescript/) — Learn about typed JavaScript

You have run `npm run build` many times without knowing what it does. Before adding tooling, understand what these tools actually are.

## Tasks

### What "compile" really means

- [ ] Understand the word: **compiling** is translating source code into another form. It does not always mean machine code.
- [ ] In `server/`, write a tiny file `src/demo.ts`:
  ```typescript
  const greeting: string = "hello";
  export const shout = (): string => greeting.toUpperCase();
  ```
- [ ] Run `npx tsc` and open the matching file in `dist/`
- [ ] Compare the two files and list what changed:
  - [ ] `: string` annotations are **gone**
  - [ ] The logic is otherwise nearly identical
- [ ] Understand what you just saw: TypeScript → JavaScript is **transpiling** — source to source, at the same level. The types are erased and nothing about them survives to runtime.
- [ ] This is why your API had to validate incoming JSON by hand in [Validation & Error Handling](../beginner/3-basic-backend/5-validation-and-errors.md): at runtime, the types no longer exist.

### Two jobs that look like one

- [ ] Understand that `tsc` does **two separate jobs**:
  - **Type checking** — is this code consistent?
  - **Emitting** — write the JavaScript out
- [ ] Run them separately and watch the difference:
  ```bash
  npx tsc --noEmit
  ```
- [ ] `--noEmit` checks without writing files. That's why your `typecheck` script uses it.

### Prove that your build does not check types

- [ ] In `client/src/App.tsx`, introduce a deliberate type error:
  ```tsx
  const wrong: number = "this is not a number";
  ```
- [ ] Run `npm run build` in `client/` — **the build succeeds**
- [ ] Run `npm run typecheck` in `client/` — it fails
- [ ] Understand why: Vite uses **esbuild**, which strips types and never checks them. Type checking is a separate step you must run yourself.
- [ ] This is the single most important reason your CI pipeline (Task 6) must run `typecheck` explicitly — a green build proves nothing about types
- [ ] Remove the deliberate error and confirm both commands pass

### Static vs dynamic analysis

- [ ] Understand the difference:
  - **Static analysis** — inspecting code **without running it**
  - **Dynamic analysis** — learning about code **by running it**
- [ ] Sort your tools into the two groups:

  | Tool | Kind | Catches |
  |------|------|---------|
  | `tsc --noEmit` | Static | Type mismatches, missing fields, impossible branches |
  | ESLint | Static | Risky patterns, unused code, project conventions |
  | Prettier | Static | Formatting only — never correctness |
  | Vitest | Dynamic | Wrong behavior, broken logic |
  | Playwright | Dynamic | Broken user flows across the real stack |

- [ ] Understand the trade-off: static analysis is instant and covers every line, but only sees what it can prove. Dynamic analysis sees real behavior, but only on the paths your tests actually run.
- [ ] Neither replaces the other. That's why the rest of this track adds both.

### Turn up the static checks

- [ ] Add stricter compiler options to `server/tsconfig.json`:
  ```json
  {
    "compilerOptions": {
      "strict": true,
      "noUnusedLocals": true,
      "noUnusedParameters": true,
      "noUncheckedIndexedAccess": true,
      "noImplicitOverride": true
    }
  }
  ```
- [ ] Run `npm run typecheck` and read every new error
- [ ] Look at what `noUncheckedIndexedAccess` found: `array[0]` is now `Task | undefined`, because index `0` might not exist. That is a real bug class, not pedantry.
- [ ] Fix the errors rather than disabling the flag
- [ ] Do the same in `client/`

### Save your progress

- [ ] Commit: `git add . && git commit -m "Tighten compiler options"`

## What You Should Understand

- **Compiling** means translating source into another form; TypeScript → JavaScript is *transpiling*, and it mainly deletes types
- Types are a **compile-time** tool only. Nothing checks them at runtime — that's what validation is for
- `tsc` type-checks *and* emits; `--noEmit` runs only the check
- Build tools like esbuild, SWC and Vite strip types **without checking them**, which is why they're fast and why a passing build means nothing about type safety
- **Static analysis** reads code; **dynamic analysis** runs it. You need both, and they find different bugs
- The compiler proves things about all code paths; tests prove things about the paths they exercise
- Compiler flags are free bug-finding — each one you enable removes a whole category of mistakes
- A "green build" is not a quality signal unless you know exactly which checks ran

> Next: [1. Coding Rules with ESLint](1-eslint-coding-rules.md)
