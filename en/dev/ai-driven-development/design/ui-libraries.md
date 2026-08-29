# UI Libraries — Raising the Design Floor

[← Back to Design](README.md) | [← Back to Development](../../README.md)

![shadcn/ui](https://img.shields.io/badge/shadcn%2Fui-000000?style=flat-square&logo=shadcnui&logoColor=white)
![MUI](https://img.shields.io/badge/MUI-007FFF?style=flat-square&logo=mui&logoColor=white)
![Chakra UI](https://img.shields.io/badge/Chakra_UI-319795?style=flat-square&logo=chakraui&logoColor=white)

Ask an AI agent to "make it look nicer" and it writes CSS from scratch every time — a slightly different blue, a slightly different padding, a slightly different button on every screen. A UI library replaces that guesswork with a fixed vocabulary, so both you and the agent build from the same parts.

---

## Why a UI library improves design

- **Consistency** — one spacing, color, and type scale across every screen, instead of per-file invention.
- **Accessibility for free** — keyboard navigation, focus rings, and ARIA roles are already correct.
- **Responsive and dark mode** — handled by the components, not re-derived each time.
- **Less to review** — `<Button variant="destructive">` is easier to check than 30 lines of CSS.
- **A better prompt** — "use the existing Card component" beats describing a card in words.

---

## The three representative libraries

### shadcn/ui
Not an npm dependency — a CLI copies the component **source into your repo**. Tailwind CSS + Radix UI underneath.
Because the code lives in your project, an agent can read and edit it like any other file. **Best fit for AI-driven development.**
React only. The default pick for new Next.js projects; used by Vercel.

### Material UI (MUI)
React implementation of Google's Material Design. The largest component set of the three, mature and thoroughly documented.
Opinionated look — you ship Google's design language unless you invest in theming.
Strong choice for admin dashboards and enterprise apps that need breadth on day one.

### Chakra UI
Style-props API — `<Box p={4} bg="gray.100">`. Accessible defaults and simple theming.
Gentler learning curve than MUI and visually neutral, so it doesn't stamp a brand on your app.
A good middle ground when you want speed without Material's appearance.

---

## Comparison

| | shadcn/ui | MUI | Chakra UI |
|---|---|---|---|
| Install model | Copied into your repo | npm dependency | npm dependency |
| Styling | Tailwind CSS | Emotion / `sx` | Style props |
| Customization | Full — you own the code | Theme API | Theme API |
| Default look | Neutral | Material Design | Neutral |
| Component count | Moderate | Very large | Large |
| Agent-friendliness | High — source is readable in-repo | Medium | Medium |

---

## Choosing one

- Already on Tailwind, want full control, agent writes most of the code → **shadcn/ui**
- Need a wide component set immediately, enterprise or admin UI → **MUI**
- Want simple theming and a fast start → **Chakra UI**

Pick one per project and stay with it. Mixing libraries brings back exactly the inconsistency you adopted one to avoid — and gives the agent two competing vocabularies to choose from.
