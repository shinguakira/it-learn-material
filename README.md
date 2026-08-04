# IT Learning Material

A comprehensive web development learning resource available in multiple languages.

## Choose Your Language

| Language | Link |
|----------|------|
| English | [English](en/) |
| 日本語 (Japanese) | [日本語](ja/) |
| Filipino (Tagalog) | [Filipino](ph/) |

## Topics Covered

- **Frontend** — HTML, CSS, JavaScript, TypeScript, React
- **Backend** — Node.js, Express, Databases
- **Infrastructure** — AWS, Azure, Docker, CI/CD
- **Testing** — Unit Testing, E2E Testing
- **Learning Guide** — Beginner Tasks, Intermediate Tasks

## Contributing

Each language folder (`en/`, `ja/`, `ph/`) mirrors the same structure. Run the sync tool from the repository root to ensure all language folders stay in sync:

```bash
go run .
```

It creates any missing folders and a translation placeholder for every `en/` page that a language folder does not have yet, then reports orphaned entries (files that exist in `ja/` or `ph/` but no longer in `en/`). Existing translations are never overwritten. Requires [Go](https://go.dev/dl/) 1.26 or newer.

## Learners

| Learner | Country | URL |
|---------|---------|-----|
| Mark | 🇵🇭 Philippines | — |
| John Wanjiku | 🇰🇪 Kenya | [github.com/littlejohnny609-hash](https://github.com/littlejohnny609-hash) |
