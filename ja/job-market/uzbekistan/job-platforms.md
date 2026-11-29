# 求人サイト — ウズベキスタン

[← ウズベキスタンに戻る](README.md)

掲載数と最終投稿を実際に開いて確認した。確認日は2026年11月29日。

![Data](https://img.shields.io/badge/data-sourced-brightgreen?style=flat-square)

---

## hh.uz — 最初に見る

HeadHunter のウズベキスタン版。[hh.uz](https://hh.uz/)

| 絞り方 | 件数 |
|---|---:|
| IT カテゴリ全体（Информационные технологии） | 979 |
| 職種「プログラマ・開発者」で絞る | 126 |
| キーワード `программист` | 143 |

- UI はロシア語のみ。英語とウズベク語の切り替えは無い
- 求人票もロシア語。職種名だけ英語のものがある
- 給与は一部のみ表示。ドル、スム、ルーブルが混在
- 掲載日が表示されない
- ウズベキスタンで絞ってもモスクワの求人が混ざる
- タシュケント、サマルカンド、フェルガナの都市別サブサイトがある

職種で絞った126件が開発職に最も近い。979件は IT カテゴリ全体で、非開発職を含む。

---

## it-jobs.uz — IT 専門の集約サイト

[it-jobs.uz](https://it-jobs.uz/en)

| 指標 | 値 |
|---|---:|
| 公開中の求人 | 143 |
| 掲載企業 | 100 |
| 今週追加 | 33 |
| Junior | 22 |
| Intern | 11 |

分野別は Backend 42、Data & Machine Learning 31、その他 20、DevOps & Infrastructure 11、Product & Project Management 9、Cybersecurity 7、Frontend 7、QA & Testing 6、Design & UX 5、Mobile Development 5。合計が143件と一致する。

- 1ページ20件、全8ページ
- 投稿された言語のまま出る。各求人に英語・ロシア語・ウズベク語のタグが付く
- 日付は相対表示のみ（`1h ago` `Yesterday` `3d ago`）。絶対日付は出ない
- 給与は一部のみ。`Salary not listed` が多い
- 企業名が `unknown` のまま出る求人がある
- 詳細の全文は無料のサインインが必要
- 応募先のメールアドレスは Cloudflare の保護で隠れている
- 出所は Telegram チャンネルと企業の直接投稿。フッターに公開情報から集約したと明記

URL の末尾に出所のチャンネル名が入る。`unilance` `uzdev_jobs` `tasdev` など。下の [Telegram チャンネル](#telegram-チャンネル) と同じ投稿が流れている。

通知は Telegram の [@itjobsu](https://t.me/itjobsu) とボット [@itjobsu_bot](https://t.me/itjobsu_bot)。

---

## tgjob.uz — Telegram チャンネルの名簿

[tgjob.uz](https://tgjob.uz/) は求人の Telegram チャンネルを441本集めて、登録者数・週間投稿数・平均閲覧数・最終投稿日を一覧にしている。投稿本文もミラーしている。

**カテゴリの絞り込みは動かない。** 「ИТ ва Алоқа」でも「Соғлиқни сақлаш ва Тиббиёт」でも `0 та канал топилди` になる。動くのはチャンネル名の検索（`?q=`）と、登録者数・投稿数での並べ替えだけ。IT チャンネルを探すには名前で検索する。

UI はウズベク語（ラテン・キリル）とロシア語。

---

## Telegram チャンネル

`?q=IT` の検索結果から、登録者数の多い順。月間投稿と最終投稿は各チャンネルのページの値。

| チャンネル | 登録者 | 月間投稿 | 最終投稿 |
|---|---:|---:|---|
| [IT Masters](https://tgjob.uz/cyrl/channels/1375747569) `@ITMastersUz` | 35.5K | 35 | 11月24日 |
| [UzDev Jobs – IT Jobs](https://tgjob.uz/cyrl/channels/1369116843) `@uzdev_jobs` | 26.3K | 23 | 11月24日 |
| [Freelance UZB](https://tgjob.uz/cyrl/channels/1342861345) `@freelance_uzb` | 23.8K | 48 | 11月27日 |
| [IT & KOMPYUTER](https://tgjob.uz/cyrl/channels/1294105305) `@IT_va_KOMPYUTER` | 15.0K | 110 | 11月28日 |
| [Unilance](https://tgjob.uz/cyrl/channels/1542843314) `@unilance` | 14.8K | 136 | 11月29日 |
| [IT MARKET](https://tgjob.uz/cyrl/channels/1506999299) `@itmarket_uz` | 11.7K | 10 | 11月17日 |
| [IT jobs in Uzbekistan](https://tgjob.uz/cyrl/channels/1880345849) `@itcloz` | 10.7K | 22 | 11月23日 |
| [Example.uz - IT Jobs](https://tgjob.uz/cyrl/channels/1847756262) `@Exampleuz` | 9.5K | 86 | 11月29日 |
| [Ayti - IT Jobs](https://tgjob.uz/cyrl/channels/1631068155) `@ayti_jobs` | 9.4K | 48 | 11月24日 |
| [IT Вакансии \| Ташкент](https://tgjob.uz/cyrl/channels/1291725286) `@ITworksUz` | 2.6K | 8 | 11月28日 |
| [uzpythonjobs](https://tgjob.uz/cyrl/channels/1224846202) `@uzpythonjobs` | 2.6K | 0 | 10月19日 |

登録者数と投稿数は比例しない。Unilance は14.8Kで月136投稿、UzDev Jobs は26.3Kで月23投稿。`@uzpythonjobs` は月間投稿0、最終投稿が10月19日。

言語はウズベク語（ラテン）とロシア語が中心で、英語の投稿も混ざる。Unilance には求人以外の広告と雑談も流れる。

[IUT Career Centre](https://tgjob.uz/cyrl/channels/1167209021) `@IUTcareercenter`（3.4K、月64投稿、最終11月28日）は大学のキャリアセンターで、IT 求人と物流・SMM・教員の求人が混在する。

tgjob.uz で最大の求人チャンネルは一般職。`@ishchi_bor_kerak_toshkent` が100万人、`@ish_bor_toshkent_kerak_vakansiya` が80.5万人。IT 専門チャンネルはこの規模に届かない。

### 名簿に無いもの

「IT Jobs Tashkent」と「Uzbekistan IT Jobs」（`@ITjobs_Uzbekistan`）は tgjob.uz の441チャンネルに無い。TGStat は自動取得を403で拒否するため、こちらでも確認できない。

---

## 企業に直接

IT Park 加盟企業の採用ページ。輸出向けの領域への直接の経路になる。加盟社数と内訳は [国の概況](country-overview.md)。

---

## 実際の求人リスト

2026年11月29日に it-jobs.uz の1ページ目に出ていた20件。掲載の列はサイトの相対表示そのまま。

| 職種 | 企業 | 等級 | 給与 | 勤務 | 言語 | 掲載 |
|---|---|---|---|---|---|---|
| Data Scientist | Solvify | Middle | 年 $115,000–175,000 | Remote | EN | 1h ago |
| Data Engineering Internship | DATAI Services | Intern | 無し | Remote | UZ | 9h ago |
| QA Intern | 不明 | Intern | 無し | Office / タシュケント | UZ | Yesterday |
| Data Engineering Internship | Datacademy | Intern | 無し | Office | EN | Yesterday |
| Python Developer | Silk Road Professionals | — | $500–2,500 | Office / フェルガナ | EN | Yesterday |
| Frontend Developer | Silk Road Professionals | — | $500–2,500 | Office / フェルガナ | EN | Yesterday |
| Global Marketing & Sales | circuscompany | — | 無し | Remote / ソウル | EN | Yesterday |
| Ethical Hacker | Code Ninety | Middle | 無し | Remote | EN | Yesterday |
| Менеджер по развитию партнёрского канала | TravelHacking | — | $200–1,000 | Office / タシュケント | RU | 2d ago |
| AI Orchestrator | circuscompany | — | 無し | Remote / ソウル | EN | 2d ago |
| Frontend va Backend（Mentorlar） | Meta IT markazi | — | 500万–2,000万スム | Office / アンディジャン | UZ | 2d ago |
| PHP developer | 不明 | Middle | 無し | Remote | RU | 3d ago |
| PHP / Laravel Developer | 不明 | Middle | $1,000〜 | Office / タシュケント | EN | 3d ago |
| Senior Technical Product Manager | 不明 | Senior | 無し | Remote | RU | 3d ago |
| Junior Product Researcher | Uzum Fintech | Junior | 無し | Office / タシュケント | RU | 3d ago |
| Python Developer | 不明 | Middle | 無し | Remote | EN | 3d ago |
| Network & Security Engineer | KFC Uzbekistan | Middle | 無し | Office | EN | 4d ago |
| Senior Full-Stack Developer（AI-focused） | Drivo | Senior | $2,500〜 | Hybrid | RU | 4d ago |
| Системный администратор | Hyper | Junior | 500万–800万スム | Office / タシュケント | RU | 4d ago |
| 1С-разработчик | Mobiuz | — | 無し | Office | RU | 4d ago |

20件のうち給与が出ているのは8件。`unknown` で企業名が出ないものが6件。勤務地が国外（ソウル）のものが2件。

### Junior 求人2件の中身

| 項目 | [Junior Full Stack Engineer](https://it-jobs.uz/en/jobs/junior-full-stack-engineer-unknown-unilance-8091) | [Junior Software Developer](https://it-jobs.uz/en/jobs/junior-software-developer-algominds-unilance-7979) |
|---|---|---|
| 企業 | 表示なし（`unknown`） | Algominds |
| 勤務 | Office | Remote |
| 給与 | 無し | 無し |
| 経験 | 学士卒業、新卒可。JavaScript / TypeScript の学業または個人開発レベル | 0〜1年、新卒可 |
| 技術 | Next.js, Vite, Angular, React / Express.js, NestJS / PostgreSQL, MySQL / Git, CI/CD, AWS, GCP, Azure, Vercel / REST API | Java, Python, JavaScript のいずれか / OOP, データ構造とアルゴリズム / HTML5, CSS3, React.js / SQL, REST API / Git, デバッグ, テスト |
| 応募 | メール送付。アドレスは Cloudflare の保護で隠れている | 同じ |
| 掲載 | `4d ago` | `3w ago`、`Closing soon` |

どちらも勤務地と雇用形態が書かれていない。給与も無い。クラウドは AWS と GCP が先に来て Azure は並列扱い（[技術スタックの動向](techstack-trend.md)）。

---

## 出典

- [hh.uz](https://hh.uz/)
- [hh.uz 開発職の検索](https://hh.uz/search/vacancy?area=97&professional_role=96)
- [IT-Jobs.uz](https://it-jobs.uz/en)
- [IT-Jobs.uz 求人一覧](https://it-jobs.uz/en/jobs)
- [TgJob.uz](https://tgjob.uz/)
- [TgJob.uz チャンネル名簿](https://tgjob.uz/cyrl/channels)
