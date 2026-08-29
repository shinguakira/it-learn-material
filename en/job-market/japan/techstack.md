# Tech Stack — Japan

[← Back to Japan](README.md) | [← Back to Job Market](../README.md)

![Java](https://img.shields.io/badge/Java-007396?style=flat-square&logo=openjdk&logoColor=white)
![PHP](https://img.shields.io/badge/PHP-777BB4?style=flat-square&logo=php&logoColor=white)
![Ruby](https://img.shields.io/badge/Ruby-CC342D?style=flat-square&logo=ruby&logoColor=white)
![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)
![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?style=flat-square&logo=typescript&logoColor=white)
![React](https://img.shields.io/badge/React-61DAFB?style=flat-square&logo=react&logoColor=black)
![Vue.js](https://img.shields.io/badge/Vue.js-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white)
![AWS](https://img.shields.io/badge/AWS-232F3E?style=flat-square&logo=amazonwebservices&logoColor=white)

What Japanese employers hire for. The stack matters less than the **type of company** you join — the same job title means very different work at an SIer and at a product company, so start there.

---

## Company types

### SIer / SES — 受託開発・客先常駐
Contractors building systems for other companies, often stationed on the client's site. The largest employer group by headcount.
Java on Spring Boot, Oracle or SQL Server, waterfall process, long-lived legacy code.
Lowest barrier to entry; least exposure to modern tooling.

### 自社サービス — product companies
Companies running their own product, so the stack is theirs to choose.
Ruby on Rails, PHP/Laravel, Go, TypeScript. Git, code review, and CI are normal here.
Where most modern web work is, and what most career changers aim for.

### メガベンチャー — large tech firms
Mercari, CyberAgent, DeNA, LINEヤフー, Rakuten and similar.
Go and Kotlin on the backend, TypeScript and React on the front, Kubernetes underneath.
Hardest to enter, strongest engineering culture, highest pay outside 外資系.

### 外資系 — foreign-affiliated
Google, AWS, Microsoft, Indeed and others with Japan offices.
Standard global stacks; **English is the real requirement**, not any specific framework.
Highest compensation, smallest number of openings.

---

## Backend

### Java
The most-requested backend language in Japan, almost entirely through SIer work.
**Spring Boot** is the assumed framework; expect Oracle or SQL Server and on-prem deployment.
Reliable employment, but the day-to-day is often maintenance rather than new build.

### PHP
The long-standing web workhorse for small and mid-size companies. **Laravel** for new work, CakePHP in older codebases.
Plentiful openings and a gentle entry point.
Rarely the stack at companies competing on engineering.

### Ruby
Unusually strong in Japan — Ruby was created here, and Rails took hold early.
**Ruby on Rails** runs many well-known product companies: Cookpad, freee, SmartHR, Money Forward.
A practical target if you want product work rather than contracting.

### Go
The default for new backend services at メガベンチャー and SaaS companies.
Wanted for microservices and APIs, usually paired with Kubernetes.
Few junior openings — most postings expect prior backend experience.

### Python
Hired for data, ML, and analytics far more often than for web APIs.
**Django** and **FastAPI** do appear, but rarely as a company's primary web stack.
Strongest signal when paired with a data or ML background.

### TypeScript (Node.js)
Increasingly used server-side at newer startups, often sharing a repository with the frontend.
Common in serverless work on AWS Lambda.
Most valuable when you can cover both ends of the stack.

---

## Frontend

### React + TypeScript
The default for new frontend work, usually with **Next.js**.
Assume TypeScript, not plain JavaScript — untyped React reads as legacy.
The highest-leverage frontend skill for this market.

### Vue.js
Materially more common in Japan than in the US or Europe; **Nuxt** for full-stack use.
Well established at mid-size product companies, with good Japanese-language documentation.
Worth knowing it exists; React is still the safer first choice.

### jQuery
Still present in SIer work and legacy corporate sites, and still named in job postings.
Not worth learning deliberately — you will pick it up if a job needs it.

---

## Mobile

### Swift / Kotlin
Native iOS and Android. Steady demand at product companies running their own apps.

### Flutter
Growing where one team has to ship both platforms; common at startups and in contract work.

---

## Infrastructure

### AWS
The dominant cloud in Japan by a wide margin.
**AWS certifications carry real weight** with Japanese recruiters — more than in many other markets.

### Azure / Google Cloud
Azure follows Microsoft-centric enterprises. Google Cloud appears at メガベンチャー and on data-heavy teams.

### Docker, Kubernetes, Terraform
Expected at product companies and メガベンチャー. Largely absent from traditional SIer work.

---

## If you are starting from zero

Aim at 自社サービス companies, and learn in this order:

1. **TypeScript + React** — the widest frontend demand
2. **One backend language** — Ruby for Rails product companies, Go for メガベンチャー
3. **AWS** — the Solutions Architect Associate certification is genuinely read here
4. **Git, testing, CI** — [Development](../../dev/) covers all three

Japanese ability matters more than any of the above for most openings. 外資系 and a small number of メガベンチャー hire in English.
