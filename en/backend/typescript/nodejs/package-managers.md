# Node Package Managers: npm, Yarn, pnpm, Bun, Deno

[← Back to Node.js](README.md)

![npm](https://img.shields.io/badge/npm-CB3837?style=for-the-badge&logo=npm&logoColor=white)
![Yarn](https://img.shields.io/badge/Yarn-2C8EBB?style=for-the-badge&logo=yarn&logoColor=white)
![pnpm](https://img.shields.io/badge/pnpm-F69220?style=for-the-badge&logo=pnpm&logoColor=white)
![Bun](https://img.shields.io/badge/Bun-FBF0DF?style=for-the-badge&logo=bun&logoColor=black)
![Deno](https://img.shields.io/badge/Deno-000000?style=for-the-badge&logo=deno&logoColor=white)

A **package manager** installs JavaScript/TypeScript dependencies, manages versions via a lockfile, and runs scripts (`build`, `test`, `dev`). Bun and Deno go further — they are full **runtimes** that replace Node.js.

> [!TIP]
> **TL;DR** — Use **pnpm** for most new projects (fast, disk-efficient). Use **npm** if you want zero setup. Use **Bun** if you want raw speed and don't mind bleeding edge. **Yarn** is fine if you're already on it. **Deno** is its own ecosystem.

## Quick Comparison

| Feature | npm | Yarn | pnpm | Bun | Deno |
|---|---|---|---|---|---|
| First released | 2010 | 2016 | 2017 | 2022 | 2020 |
| Ships with Node.js | Yes | No | No | No (own runtime) | No (own runtime) |
| Lockfile | `package-lock.json` | `yarn.lock` | `pnpm-lock.yaml` | `bun.lockb` (binary) | `deno.lock` |
| Install speed | Slow | Fast | Very fast | Fastest | Fast |
| Disk usage | High (duplicates) | High | Low (content-addressed store) | Medium | Low |
| Monorepo / workspaces | Yes | Yes | Yes (best) | Yes | Limited |
| Also a runtime? | No | No | No | Yes | Yes |
| Real-world usage | Most common | Common | Growing fast | Trending | Niche |

---

## npm

![npm](https://img.shields.io/badge/Package_Manager-npm-CB3837?style=flat-square&logo=npm&logoColor=white)
![Since](https://img.shields.io/badge/Since-2010-blue?style=flat-square)
![Bundled](https://img.shields.io/badge/Ships_with-Node.js-339933?style=flat-square&logo=node.js&logoColor=white)

The **default** package manager bundled with Node.js. Hosts the public registry at [npmjs.com](https://www.npmjs.com).

```bash
npm install express
npm run dev
npm install --save-dev typescript
```

### Strengths
- Zero setup — installed with Node.js.
- The official registry; every other tool resolves from it.
- Stable, predictable, well-documented.

### Weaknesses
- Slowest installs of the modern bunch.
- `node_modules` duplicates packages across projects → big disk usage.

### Who uses it
- Default everywhere — most tutorials, CI templates, and corporate setups.
- Companies that prefer the "boring, bundled" option.

---

## Yarn

![Yarn](https://img.shields.io/badge/Package_Manager-Yarn-2C8EBB?style=flat-square&logo=yarn&logoColor=white)
![Since](https://img.shields.io/badge/Since-2016-blue?style=flat-square)
![By](https://img.shields.io/badge/By-Meta-1877F2?style=flat-square&logo=meta&logoColor=white)

Created by Meta (Facebook) to fix npm's old performance and lockfile issues. Yarn 2+ (aka **Berry**) introduced Plug'n'Play (PnP), removing `node_modules` entirely.

```bash
yarn add express
yarn dev
yarn add -D typescript
```

### Strengths
- Faster than legacy npm; deterministic installs.
- Strong **workspaces** for monorepos.
- Yarn Berry's PnP is innovative (no `node_modules` at all).

### Weaknesses
- Two major flavors (Classic v1 vs Berry v2+) — confusing.
- PnP breaks some tools that assume `node_modules` exists.
- npm has closed most of the speed gap.

### Who uses it
- **Meta (Facebook)**, **Atlassian**, many React-era codebases.
- Older monorepos that adopted Yarn before pnpm was mature.

---

## pnpm

![pnpm](https://img.shields.io/badge/Package_Manager-pnpm-F69220?style=flat-square&logo=pnpm&logoColor=white)
![Since](https://img.shields.io/badge/Since-2017-blue?style=flat-square)
![Disk](https://img.shields.io/badge/Disk-Content_Addressed-green?style=flat-square)

**p**erformant **npm**. Uses a single content-addressed store on disk and **hard-links** packages into each project's `node_modules`. Same package version is downloaded **once per machine**.

```bash
pnpm add express
pnpm dev
pnpm add -D typescript
```

### Strengths
- Massive disk savings — every package version stored once globally.
- Faster than npm and Yarn Classic.
- Strict `node_modules` layout catches phantom dependencies.
- **Best-in-class monorepo support** (`pnpm-workspace.yaml`).

### Weaknesses
- Strict linking sometimes breaks tools that assume flat `node_modules`.
- Less common than npm in tutorials and corporate environments.

### Who uses it
- **Vercel, Vite, Vue.js team, Microsoft (parts of)**, many modern monorepos.
- Frontend frameworks (Vue, SvelteKit, Astro often recommend it).
- Default in many 2024+ greenfield TS projects.

---

## Bun

![Bun](https://img.shields.io/badge/Runtime_+_PM-Bun-FBF0DF?style=flat-square&logo=bun&logoColor=black)
![Since](https://img.shields.io/badge/Since-2022-blue?style=flat-square)
![Speed](https://img.shields.io/badge/Install-Fastest-success?style=flat-square)

A new **JavaScript runtime + bundler + package manager + test runner**, all in one binary, written in Zig. Drop-in replacement for Node + npm in many cases.

```bash
bun add express
bun run dev
bun add -d typescript
bun install   # installs from package.json — way faster than npm
```

### Strengths
- **Fastest installs**, often 10–25× faster than npm.
- Native TypeScript and JSX execution — no `tsc` or `ts-node` needed.
- Built-in test runner, bundler, `.env` loader.
- Compatible with `package.json` and most npm packages.

### Weaknesses
- Still maturing — some Node APIs are missing or behave subtly differently.
- Binary lockfile (`bun.lockb`) is not human-diffable (text mode now exists but isn't default).
- Smaller production track record than Node.

### Who uses it
- **Early adopters, startups, indie devs** chasing speed.
- Teams shipping serverless or edge workloads where cold-start matters.
- Increasingly seen in 2025–2026 greenfield TypeScript projects.

---

## Deno

![Deno](https://img.shields.io/badge/Runtime_+_PM-Deno-000000?style=flat-square&logo=deno&logoColor=white)
![Since](https://img.shields.io/badge/Since-2020-blue?style=flat-square)
![Security](https://img.shields.io/badge/Permissions-Sandboxed-success?style=flat-square)

Made by **Ryan Dahl** (the original creator of Node.js) as a redesign with modern defaults: secure-by-default permissions, native TS, web-standard APIs. Deno 2 (2024) added full npm compatibility.

```bash
deno add npm:express
deno run --allow-net server.ts
deno task dev
```

### Strengths
- **Security by default** — code can't read files, network, or env without explicit `--allow-*` flags.
- Native TypeScript, no `tsconfig.json` needed to run a `.ts` file.
- Standard library maintained by the Deno team.
- Web-standard APIs (`fetch`, `Request`, `Response`) match the browser.

### Weaknesses
- Different ecosystem mindset — adoption is slower outside its niche.
- Some Node-only libraries still don't work perfectly.
- Fewer tutorials and hiring pool than Node + npm.

### Who uses it
- **Deno Deploy, Netlify Edge Functions, Supabase Edge Functions**.
- Security-conscious teams and edge-runtime products.
- Niche but growing — strongest in serverless/edge spaces.

---

## How to Choose

> [!NOTE]
> - **New TypeScript project, want it fast and modern** → **pnpm** (or **Bun** if you like bleeding edge).
> - **Just learning, want zero friction** → **npm**.
> - **Monorepo** → **pnpm** (best) or **Yarn**.
> - **Maximum install speed / all-in-one tooling** → **Bun**.
> - **Edge functions / security-critical / want to escape `node_modules`** → **Deno**.
> - **Existing project** → match whatever the team uses; don't switch on a whim.

## Cheat Sheet — Same Command, Different Tools

| Action | npm | Yarn | pnpm | Bun | Deno |
|---|---|---|---|---|---|
| Install all | `npm install` | `yarn` | `pnpm install` | `bun install` | `deno install` |
| Add dep | `npm i pkg` | `yarn add pkg` | `pnpm add pkg` | `bun add pkg` | `deno add npm:pkg` |
| Add dev dep | `npm i -D pkg` | `yarn add -D pkg` | `pnpm add -D pkg` | `bun add -d pkg` | `deno add -D npm:pkg` |
| Remove | `npm uninstall pkg` | `yarn remove pkg` | `pnpm remove pkg` | `bun remove pkg` | `deno remove pkg` |
| Run script | `npm run dev` | `yarn dev` | `pnpm dev` | `bun dev` | `deno task dev` |
| Execute binary | `npx <cmd>` | `yarn dlx <cmd>` | `pnpm dlx <cmd>` | `bunx <cmd>` | `deno run <url>` |

## Further Reading

- [npm Docs](https://docs.npmjs.com/)
- [Yarn Docs](https://yarnpkg.com/)
- [pnpm Docs](https://pnpm.io/)
- [Bun Docs](https://bun.sh/docs)
- [Deno Manual](https://docs.deno.com/)
