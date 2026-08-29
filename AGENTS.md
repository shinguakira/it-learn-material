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
| `job-market/` | What employers hire for, one folder per country — `japan/` so far |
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

### Raw research notes

`ja/job-market/uzbekistan/` holds unedited Japanese notes whose filenames begin with `NEEDS-CHECK-`. They are source material awaiting verification, not pages.

They deliberately exist in one language folder only, so `go run .` reports them as orphans under `[JA]`. **Those nine orphan warnings are expected** — they are the one exception to the "no orphan warnings" check below. Do not mirror them into `en/` or `ph/`, and do not translate them. When a note has been verified, write a real page from it in all three languages and delete the note.

Two of them name real individuals, one being a hiring assessment of a named interview candidate. Neither may be republished as teaching material.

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
