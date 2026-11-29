# Country-Specific Factors — Japan

[← Back to Japan](README.md)

The company classification, the contract forms and the subcontracting structure that exist only in the Japanese job market. The stack is on [Tech Stack Trend](techstack-trend.md).

![Data](https://img.shields.io/badge/data-sourced-brightgreen?style=flat-square)

---

## Company types

> This section is not from a public document.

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

## SES — stationed at the client, directed by the employer

SES (システムエンジニアリングサービス) is a term from job ads and the industry, not a contract type in law. The contract underneath is 準委任, a quasi-mandate. The engineer works at the client's site, but the instructions and the time-keeping come from their own employer.

| Form | Who directs the worker | Liable for completing a deliverable |
|---|---|---|
| 労働者派遣 — worker dispatch | the client | no |
| 請負 — contracting for a result | the employer | yes |
| 準委任 — quasi-mandate (SES) | the employer | no |

請負 and 準委任 differ over liability for completing the work; on direction they are treated the same. Dispatch is the only form where the client may instruct the worker directly.

The Ministry of Health, Labour and Welfare states that whether an arrangement is dispatch or contracting is judged **on the actual circumstances, not on the form of the contract**. The criteria are 「労働者派遣事業と請負により行われる事業との区分に関する基準」 (Ministry of Labour Notification No. 37 of 1986, the 37号告示). Three volumes of a Q&A are published; Q8 was added to the third volume on 25 May 2026. Cases that differ from the published examples are judged individually by each prefectural labour bureau.

For system development performed under a 請負 contract, a notice was issued to the prefectural labour bureaux on 13 May 2021.

Dispatch and contracting place different responsibilities on the employer, the client and the orderer for workplace safety and for working-time management. That is why the distinction is drawn.

### 偽装請負 — disguised contracting

Being stationed at the client's site is not itself the problem. What is tested is who gives the instructions. Under a 準委任 or 請負 contract, if the client instructs the stationed engineer directly, the arrangement is treated as worker dispatch regardless of what the contract is called. That is 偽装請負.

---

## 多重下請け — multi-tier subcontracting

Work won by the prime contractor flows down to a first-tier subcontractor, then a second, then further down. Each tier takes a margin, so the unit price falls the further down you are. The employer of an engineer stationed at a client can sit several tiers below that client.

The Japan Fair Trade Commission names this as a feature of the industry. In the purpose statement of its survey report 「ソフトウェア業の下請取引等に関する実態調査報告書」, published 29 June 2022, it describes the software industry as a 「多重下請構造型のサプライチェーン」 and says that within it there is concern about violations under the Subcontract Act such as 買いたたき (beating down prices) and demands for unpaid work on specification changes. The survey covered 21,000 companies capitalised at 300 million yen or less, by questionnaire and by hearings with businesses and industry bodies.

Figures as reported by an article covering the report (i Magazine):

| Item | Value |
|---|---|
| Responses | 4,739 companies, 540 freelance SEs, 1,776 employee SEs |
| Survey period | October 2021 – June 2022 |
| Experienced 買いたたき | 15.7% |
| Unjustified changes to the deliverable | 14.2% |
| Reduction of the subcontract price | 13.5% |
| Cannot be said to have the knowledge the Subcontract Act requires | 49.0% |

Many businesses answered that they sense the presence of intermediaries that add nothing — 中抜き. The report also finds that a substantial share of transactions fall outside the Subcontract Act and can instead raise an abuse-of-superior-bargaining-position problem under the Antimonopoly Act.

---

## Sources

- [労働者派遣事業と請負により行われる事業との区分に関する基準（37号告示）関係疑義応答集 (MHLW)](https://www.mhlw.go.jp/bunya/koyou/gigi_outou01.html)
- [労働者派遣事業と請負により行われる事業との区分に関する基準 (37号告示)](https://www.mhlw.go.jp/content/000780136.pdf)
- [Notice on system development under a 請負 contract (MHLW, 13 May 2021)](https://www.mhlw.go.jp/content/000780139.pdf)
- [ソフトウェア業の下請取引等に関する実態調査報告書について (JFTC, 29 June 2022)](https://www.jftc.go.jp/houdou/pressrelease/2022/jun/220629_software.html)
- [The full report](https://www.jftc.go.jp/houdou/pressrelease/2022/jun/220629_sw_03.pdf)
- [ソフトウェア取引の買いたたき・減額・支払遅延・やり直し・中抜きの実態 (i Magazine)](https://www.imagazine.co.jp/software-contract-koutori/)
