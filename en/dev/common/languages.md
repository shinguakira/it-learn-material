# Web Dev Languages — What's Used Where

[← Back to Common](README.md) | [← Back to Development](../README.md)

A quick map of programming languages used in modern web development: where they live in the stack, who picks them, and why. Each entry is ≤ 4 lines.

![TS](https://img.shields.io/badge/TypeScript-3178C6?style=flat-square&logo=typescript&logoColor=white)
![Python](https://img.shields.io/badge/Python-3776AB?style=flat-square&logo=python&logoColor=white)
![Java](https://img.shields.io/badge/Java-007396?style=flat-square&logo=openjdk&logoColor=white)
![Kotlin](https://img.shields.io/badge/Kotlin-7F52FF?style=flat-square&logo=kotlin&logoColor=white)
![Scala](https://img.shields.io/badge/Scala-DC322F?style=flat-square&logo=scala&logoColor=white)
![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)
![Rust](https://img.shields.io/badge/Rust-000000?style=flat-square&logo=rust&logoColor=white)
![C++](https://img.shields.io/badge/C%2B%2B-00599C?style=flat-square&logo=cplusplus&logoColor=white)
![Zig](https://img.shields.io/badge/Zig-F7A41D?style=flat-square&logo=zig&logoColor=white)
![C#](https://img.shields.io/badge/C%23-512BD4?style=flat-square&logo=csharp&logoColor=white)
![PHP](https://img.shields.io/badge/PHP-777BB4?style=flat-square&logo=php&logoColor=white)
![Ruby](https://img.shields.io/badge/Ruby-CC342D?style=flat-square&logo=ruby&logoColor=white)
![Haskell](https://img.shields.io/badge/Haskell-5D4F85?style=flat-square&logo=haskell&logoColor=white)

---

## Frontend & Full-Stack

### TypeScript (TS)
JavaScript with static types — compiles to JS, runs in any browser or Node.
**Default choice** for modern frontend (React, Next.js, Vue, Svelte) and JS-based backends.
Used by Microsoft, Airbnb, Slack, Vercel — basically everyone shipping web UI today.

---

## Backend

### Node.js (TypeScript)
Run TS on the server. Lets one team share types between frontend and backend.
Popular for APIs, real-time apps, serverless. Used by Netflix, PayPal, LinkedIn.

### Python
Easy to read, huge ecosystem. Frameworks: **Django, FastAPI, Flask**.
Dominant in data, ML, scripting, and startup MVPs. Instagram, Spotify (data), Dropbox.

### Java
Statically typed, JVM-based, very performant. Framework: **Spring Boot**.
Standard in enterprise — banks, fintech, insurance, telcos. Goldman Sachs, JPMorgan, Oracle.

### Kotlin
Modern, concise JVM language; fully Java-interop. Frameworks: Spring, Ktor.
Default for Android, increasingly chosen for server. JetBrains, Pinterest, Square.

### Scala
JVM language blending OOP and functional programming. Frameworks: **Play, Akka, http4s**.
Strong in big-data and high-concurrency systems (Spark is written in Scala). Twitter (X), LinkedIn, Netflix.

### Go (Golang)
Compiled, fast, simple. Built for concurrency and cloud services (CLIs, APIs, infra tools).
Used in DevOps and infra — Docker, Kubernetes, Terraform, Uber, Cloudflare.

### Rust
Compiled, memory-safe, extremely fast. Steep learning curve.
Picked for performance-critical services and tooling. Discord, Cloudflare, Figma, Vercel.

### C++
Decades-old systems language; manual memory management, max performance.
Used where every microsecond counts: browsers (Chrome, Firefox), game engines, HFT, embedded.

### Zig
New low-level language, simpler alternative to C/C++. No hidden control flow, manual memory.
Niche but growing — Bun's runtime is written in Zig. Used by perf-obsessed indie devs and tooling.

### C# (.NET)
Microsoft's enterprise language; framework: **ASP.NET Core**.
Strong in corporate/Windows shops and Unity game dev. Stack Overflow, Microsoft, banks.

### PHP
Powers a huge chunk of the existing web. Framework: **Laravel**.
WordPress runs on PHP — so ~40% of the web. Still common in agencies and CMS work.

### Ruby
Optimized for developer happiness; framework: **Ruby on Rails**.
Famous startup stack (Airbnb, Shopify, GitHub origins). Less trendy today but still solid.

### Haskell
Purely functional language with a powerful type system. Frameworks: **Yesod, Servant**.
Rare in product code; loved in finance, compilers, research. Used at Standard Chartered, Meta (parts).

---

## Pick by Goal

| You want to... | Use |
|---|---|
| Build any web UI | **TypeScript** (React / Next.js / Vue) |
| Ship a fast MVP | Node.js (TS) or Python (FastAPI) |
| Work in big enterprise | Java/Kotlin + Spring or C# + .NET |
| Do data / ML / scripting | Python |
| Build big-data / streaming systems | Scala |
| Build cloud infra or CLIs | Go |
| Squeeze max performance, safely | Rust |
| Go fully low-level | C++ or Zig |
| Touch legacy CMS / WordPress | PHP |
| Build for Android too | Kotlin |
| Write provably correct code | Haskell |
