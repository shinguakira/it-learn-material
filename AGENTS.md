# AGENTS.md

Instructions for AI agents working in this repository.

## What this repo is

A multi-language web development learning resource. Three language folders hold the same material:

| Folder | Language | Role |
|--------|----------|------|
| `en/` | English | **Source of truth** — structure is authored here first |
| `ja/` | Japanese | Translation |
| `ph/` | Filipino | Translation |

Inside each language folder, material is grouped by section, and `README.md` at the language root is a thin landing page that links to them:

| Folder | Holds |
|--------|-------|
| `dev/` | Web development — the learning guide and all reference pages |
| `job-market/` | What employers hire for, one folder per country — `japan/` and `uzbekistan/` |
| `product-idea/` | How to think about what to build, and how it earns |

`sync.go` mirrors the folder structure of `en/` into `ja/` and `ph/`, creating placeholder pages for anything not translated yet.

```bash
go run .
```

---

## The rule that matters most

**The language folders differ in language only. They never differ in what they cover.**

There is no such thing as content that "belongs" to one language folder. A page about Japanese services (Qiita, Zenn, connpass) is written in full in `en/`, `ja/`, **and** `ph/`. A page about Philippine or Kenyan services would likewise be written in all three. The subject of a page is never a reason to write it in some languages and skip others.

Do not make these decisions. They do not exist:

- ❌ "This is Japan-specific, so only `ja/` needs it."
- ❌ "Filipino readers won't need this one, leave `ph/` as a placeholder."
- ❌ "I'll translate `ja/` first and do `ph/` later."

**Sync has no exceptions.** When you add or change a page, you write it in all three languages in the same change. Never leave a file you authored as a placeholder in any language, and never propose doing one language folder only.

Filipino readers learn about Qiita in Filipino. Japanese readers learn about Philippine resources in Japanese. That is the entire point of the structure.

### Placeholders

`sync.go` writes `*Translation pending...*` stubs so that new `en/` pages show up in every language folder immediately. That marker means **"pre-existing backlog"**, not "acceptable end state for new work". Anything you create must be real content in all three folders before you are done.

### Pages left blank on purpose

A page the maintainer asked for but has not written yet carries `(blank)` in its filename — `portfolio(blank).md`, `resume(blank).md`. The body is the title, the breadcrumb, and one line saying it is not written. These are not placeholders to fill in: leave them blank until the maintainer asks for the content, and keep the `(blank)` suffix in all three language folders.

### Raw research notes

The Uzbekistan pages were written from Japanese research notes whose filenames began with `NEEDS-CHECK-`. **Those notes have been deleted; they survive only in git history.** No page cites them any more — every figure on those pages now carries a published source and the date it refers to, listed under a `## Sources` heading on the page itself.

Two of the notes named real individuals, one being a hiring assessment of a named interview candidate. Neither may be republished as teaching material.

`go run .` reports no orphans now. If it ever reports one again, that is a real problem and not an expected exception.

---

## Workflow for adding a page

1. Write the page in `en/dev/`.
2. Run `go run .` to create the `ja/` and `ph/` entries.
3. **Replace both generated placeholders with real translations.**
4. Update the indexes — all of them:
   - `README.md` (root) — "Topics Covered" list
   - `en/dev/README.md`, `ja/dev/README.md`, `ph/dev/README.md` — the section list
   - the parent folder's `README.md` in each language
5. Run `go run .` again and confirm `All language folders are in sync!` with no orphan warnings.

---

## Write only what was asked for

Pages carry facts. Nothing else. Length is not a measure of quality.

**Build exactly the set of pages the user named.** If they list files, that list is complete — do not add the ones you suggested and they left out. Ask before adding one.

**Do not add sections the user did not ask for.** No "What is not established here", no "What to confirm locally", no "Things to watch out for", no "Why this page exists", and no advice sections such as "how to judge a vendor", "how to read the numbers" or "how to choose your first job". A list of what you did not research is not content.

**Do not hedge in prose.** No "possibly", "presumably", "this is an inference", "we did not check this". If the source is unverified, one line under the title says so and that is the entire treatment.

**Do not restate.** One fact lives in one place; other pages link to it.

---

## Style conventions

Match the surrounding pages. Existing material is the reference, not this list.

**Breadcrumbs** — every page starts with a title, then a breadcrumb line:

| Language | Pattern |
|----------|---------|
| `en/` | `[← Back to Frontend](../README.md)` |
| `ja/` | `[← フロントエンドに戻る](../README.md)` |
| `ph/` | `[← Bumalik sa Frontend](../README.md)` |

The last hop of a breadcrumb inside a section is that section's own index, not "Home" — pages under `dev/` end at **Development** / **開発** / **Development**. Only a section's top-level `README.md` links back to Home, because only those sit directly under the language root.

**Section headings** — `## Topics` / `## トピック` / `## Mga Paksa`

**Filipino pages** keep technical terms in English (`component`, `deployment`, `unit testing`). Only the prose around them is translated.

**Content pages** follow `en/dev/common/languages.md`: shields.io badges under the title, `---` separators between groups, and entries of about three to four lines each. Keep it dense; this is reference material, not a tutorial.

---

## Windows notes

The maintainer works on Windows.

- Git Bash here has **no `pkill`, `pgrep`, or `killall`** — calling them fails with exit 127. Use PowerShell `Stop-Process` or `taskkill //F //PID <pid>`.
- Do not launch long-running processes with `(cmd &)`. It detaches them from the harness, which then cannot reap them. Use the Bash tool's `run_in_background`, or `preview_start` / `preview_stop` for dev servers.
- Never swallow the error from a kill with `2>/dev/null`. Verify the process is actually gone.
