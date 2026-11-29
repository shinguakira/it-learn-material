# 技術スタックの動向 — ウズベキスタン

[← ウズベキスタンに戻る](README.md)

現地の開発者が実際に使っている技術。数値は開発者調査 State of Dev in Uzbekistan 2025（技術の質問の回答者144人）。

![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?style=flat-square&logo=typescript&logoColor=white)
![React](https://img.shields.io/badge/React-61DAFB?style=flat-square&logo=react&logoColor=black)
![Node.js](https://img.shields.io/badge/Node.js-5FA04E?style=flat-square&logo=nodedotjs&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?style=flat-square&logo=postgresql&logoColor=white)
![AWS](https://img.shields.io/badge/AWS-232F3E?style=flat-square&logo=amazonwebservices&logoColor=white)

---

## 言語

| 言語 | 2025 | 2024 |
|---|---:|---:|
| JavaScript | 47.9% | 55.8% |
| HTML/CSS | 37.5% | 36.7% |
| Python | 35.4% | 24.0% |
| TypeScript | 32.6% | 36.7% |
| SQL | 24.3% | 22.7% |
| Java | 9.7% | 13.3% |
| PHP | 8.3% | — |
| Go | 5.6% | — |

2024年の回答者は308人。Python が上がり、JavaScript と TypeScript が下がっている。

---

## フレームワークと基盤

| 分類 | 2025 |
|---|---|
| フロント | React 43.8%、Next.js 25.0%、Vue 16.0%、Angular 6.3% |
| バックエンド | FastAPI 20.1%、Django 17.4%、Express 14.6%、Nest 14.6%、Spring 9.7% |
| 実行基盤 | Node.js 37.5%、Docker 35.4%、Kubernetes 7.6% |
| データベース | PostgreSQL 61.8%、Redis 26.4%、MongoDB 24.3%、MySQL/MariaDB 20.1% |

---

## クラウド — Azure の比率が低い

| 事業者 | 2025 | 2024 |
|---|---:|---:|
| AWS | 34.0% | 37.7% |
| Google Cloud | 27.1% | 5.8% |
| DigitalOcean | 16.0% | 19.8% |
| **Azure** | **10.4%** | **11.7%** |
| 使っていない | 11.1% | 11.7% |
| Oracle Cloud | 1.4% | 3.6% |
| IBM Cloud | 0.7% | 1.6% |

**Azure は4番目で、AWS の3分の1以下。** 2024年から2025年でも下がっている。Yandex Cloud は選択肢に入っていない。

他の国と比べて Azure が弱いことは、求人票と学習の順序に効く。日本では Azure の求人が一定量あるが、ここでは AWS、次に Google Cloud と DigitalOcean。Azure の資格から入ると、現地の求人に当たらない。背景は [ウズベキスタン固有の事情](country-specific.md)。

デプロイ先は public cloud 45.1%、on-premise 23.6%、hybrid 9.7%、shared hosting 9.7%、managed PaaS 6.3%。on-premise が4分の1近くある。

---

## この調査の限界

回答者は技術の質問で144人（2024年は308人）。回答者はタシュケント在住に偏り、90%が男性。運営は Geeksblabla と採用会社 Truss。標本の抽出方法と調査期間は公開されていない。回答者が偏っている前提で読む。

---

## 出典

- [State of Dev in Uzbekistan 2025](https://stateofdev.uz/)
- [State of Dev in Uzbekistan 2024](https://stateofdev.uz/2024)
