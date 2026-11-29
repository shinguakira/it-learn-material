# ウズベキスタン固有の事情

[← ウズベキスタンに戻る](README.md)

他の国に置き換えが効かない制度と商習慣。IT市場と求人市場の規模は [国の概況](country-overview.md)。

![Data](https://img.shields.io/badge/data-sourced-brightgreen?style=flat-square)

---

## IT Park Uzbekistan

コワーキング施設ではなく、IT企業の認定・税制優遇・輸出支援・人材育成を束ねる国策機関。輸出に向いた雇用主の多くがこの枠の中にいる。他の国に同じ器は無いので、求人の探し方がここだけ変わる。

| 指標 | 値 | 時点 |
|---|---|---|
| 加盟企業 | 2,846社 | 2025年5月 |
| うち輸出向け | 750社 | 2025年8月 |
| うち外国企業 | 800社 | 2025年8月 |
| 輸出向け加盟企業の従業者 | 17,600人 | 2025年8月 |
| 居住企業の雇用 | 36,300人 | UNDP 調査 |

加盟企業は2,846社ある一方、輸出向けは750社。外国企業の800社は、加盟企業の3割弱にあたる。

### 教育企業への補助

**国が教育企業に、ITeS 企業へ就職させた修了者1人あたり最大2,000ドルを補助している。** 教育から就職、輸出企業への配置までを政策でつないでいる。

教育企業が就職実績を多く報告する金銭的理由がここにある。加盟教育企業の就職率は [国の概況](country-overview.md)。

---

## クラウドは AWS 中心で Azure が弱い

開発者調査では Azure は4番目で、AWS の3分の1以下しか使われていない。AWS、Google Cloud、DigitalOcean が先に来る。利用率と年次比較は [技術スタックの動向](techstack-trend.md)。

日本の求人で一定量ある Azure から入ると、ここでは求人に当たらない。

---

## 会計は 1C、電子請求書は Soliq と Didox

会計と企業管理は **1C:Enterprise** 系が支配的。電子請求書は国の **SoliqOnline** に送り、**Didox** や Faktura.uz などの認定事業者を経由する。認定事業者は2025年時点で約27社あり、多くが 1C 連携と API を提供している。電子署名は必須。

求人票でこれらの名前を見たら、国内向けの業務システム案件。新しい会計基盤を作る仕事ではなく、既存の 1C と Soliq / Didox をつなぐ仕事になる。

---

## Telegram が業務の窓口になる

現地のソフトウェア会社は、受注、通知、CRM のリード獲得を **Telegram ボット**で実装する構成を標準の選択肢として提示している。会計事務所も連絡先に Telegram を載せる。

求人も Telegram チャンネルに出る。チャンネルごとの登録者数と投稿頻度は [求人サイト](job-platforms.md)。

ただし「何割の企業が Telegram を業務に使っているか」の統計は公表されていない。ボットの実装が商品として並んでいるという事実までが確認できる範囲。

---

## 給与がスムとドルの両方で語られる

求人や資料によって通貨が変わる。国際的な集計はドル建て、現地企業の具体額はスム建て。比較する前にどちらかを確認する。[給与](salary.md)。

---

## 求人用語の使われ方 — intern

**`intern` は学生向けの枠だけを指さない。** 未経験者向けの求人枠としても使われ、採用枠ではなく無給の講習のこともある。

### 無給の講習である例 — Itransition

hh.uz に求人として並ぶ `intern` が、採用枠ではなく無給の講習であることがある。Itransition はウズベキスタンで13件の求人を出していて、そのうち4件がこれ（2026年11月29日時点）。掲載状況は [求人サイト](job-platforms.md)。

| 求人 | 掲載元 |
|---|---|
| [Intern .NET Developer](https://hh.uz/vacancy/134880338) | Itransition |
| [Intern Front-end Developer](https://hh.uz/vacancy/134880323) | Itransition |
| [Software QA Engineer Intern](https://hh.uz/vacancy/139928583) | a1qa（ООО ITRANSITION） |
| [Software QA Engineer/Intern (AI-Powered)](https://hh.uz/vacancy/139545583) | a1qa（ООО ITRANSITION） |

求人票に書かれていること。

- `бесплатная стажировка` / `free internship program` — 無給
- 参加には選抜試験（`отборочное тестирование` / `selection test`）の通過が必要
- 内容は講義、実習、自習、チーム開発、Web アプリケーションの制作
- 経験欄は `не требуется`、給与欄は空
- .NET と Frontend はロシア語の流暢さが必須。QA は英語 Intermediate
- 「Мы предлагаем / We offer」に並ぶ給与、昇級制度、英語講座、スポーツ補助は社員向けの待遇

**修了後に採用するとは書かれていない。** 求人票が約束しているのは講習への参加だけ。

> 次の2点は公開資料ではなく、現地事情として共有された内容。
>
> - `intern` が未経験者向けの求人枠としても使われること。
> - 選抜試験に通って講習を修了しても、採用の確約ではないこと。資格に近く、実際の案件と合う求人が出るまで待つ。

---

## 出典

- [State of Dev in Uzbekistan 2025](https://stateofdev.uz/)
- [IT Park 加盟社数（gov.uz）](https://gov.uz/en/digital/news/view/59962)
- [2025年8月の加盟状況（outsource.gov.uz）](https://www.outsource.gov.uz/en/media/in-august-it-park-admitted-82-new-exporters)
- [Digital Economy of Uzbekistan（UNDP）](https://www.undp.org/sites/g/files/zskgke326/files/2025-05/uz_digital-economy-study_eng.pdf)
- [IT Park 加盟教育企業への補助（it-park.uz）](https://www.it-park.uz/en/itpark/news/the-contribution-of-resident-educational-companies-to-the-it-sector-of-uzbekistan)
- [Odoo vs 1C: Which Is Better for Business in Uzbekistan?（Deep Vision）](https://deepvision.uz/en/blog/odoo-vs-1c-taqqoslash)
- [Uzbekistan — E-Invoicing & E-Reporting Country Booklet（VATupdate）](https://www.vatupdate.com/2026/07/09/uzbekistan-e-invoicing-e-reporting-country-booklet/)
- [Electronic tax services in Uzbekistan（tax-legal.uz）](https://tax-legal.uz/en/electronic-tax-services/)
- [hh.uz Itransition の求人](https://hh.uz/search/vacancy?text=Itransition&area=97)
