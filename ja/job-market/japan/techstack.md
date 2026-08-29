# 技術スタック — 日本

[← 日本に戻る](README.md) | [← 求人市場に戻る](../README.md)

![Java](https://img.shields.io/badge/Java-007396?style=flat-square&logo=openjdk&logoColor=white)
![PHP](https://img.shields.io/badge/PHP-777BB4?style=flat-square&logo=php&logoColor=white)
![Ruby](https://img.shields.io/badge/Ruby-CC342D?style=flat-square&logo=ruby&logoColor=white)
![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)
![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?style=flat-square&logo=typescript&logoColor=white)
![React](https://img.shields.io/badge/React-61DAFB?style=flat-square&logo=react&logoColor=black)
![Vue.js](https://img.shields.io/badge/Vue.js-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white)
![AWS](https://img.shields.io/badge/AWS-232F3E?style=flat-square&logo=amazonwebservices&logoColor=white)

日本企業が採用時に求める技術。ただし技術そのものより**どの種類の企業に入るか**の方が影響が大きい。同じ職種名でも、SIerと自社サービスでは仕事の中身がまったく違う。まずはそこから。

---

## 企業の種類

### SIer / SES — 受託開発・客先常駐
他社のシステムを請け負って作る。客先に常駐することも多い。人数規模では最大の受け皿。
Spring BootでのJava、OracleやSQL Server、ウォーターフォール、長く生き続けるレガシーコード。
参入障壁は最も低いが、モダンな開発環境に触れる機会は最も少ない。

### 自社サービス
自社のプロダクトを運営する企業。技術選定を自分たちで決められる。
Ruby on Rails、PHP/Laravel、Go、TypeScript。Git、コードレビュー、CIが当たり前にある。
モダンなWeb開発の仕事の多くはここにあり、未経験からの転職者が最も目指す先でもある。

### メガベンチャー
メルカリ、サイバーエージェント、DeNA、LINEヤフー、楽天など。
バックエンドはGoとKotlin、フロントはTypeScriptとReact、基盤にKubernetes。
入るのは最も難しく、エンジニア文化は最も強く、外資系を除けば給与も最も高い。

### 外資系
Google、AWS、Microsoft、Indeedなど日本拠点を持つ企業。
技術は世界標準のスタック。**本当の要件は英語**であって、特定のフレームワークではない。
報酬は最も高いが、募集の数は最も少ない。

---

## バックエンド

### Java
日本で最も求人が多いバックエンド言語。その大半はSIerの案件。
フレームワークは**Spring Boot**が前提。OracleやSQL Server、オンプレミス環境が多い。
仕事は安定して見つかるが、日々の中身は新規開発より保守が中心になりがち。

### PHP
中小企業のWeb開発を長く支えてきた言語。新規は**Laravel**、古い現場ではCakePHP。
求人は豊富で、入口としては入りやすい。
技術力で勝負している企業のスタックであることは少ない。

### Ruby
日本では突出して強い。Rubyは日本生まれで、Railsの普及も早かった。
**Ruby on Rails**は有名な自社サービス企業を数多く支えている（クックパッド、freee、SmartHR、マネーフォワード）。
受託ではなく自社プロダクトの仕事を狙うなら、現実的な選択肢。

### Go
メガベンチャーやSaaS企業で、新規バックエンドの標準的な選択肢。
マイクロサービスやAPIで求められ、Kubernetesとセットになることが多い。
未経験向けの募集は少なく、バックエンドの経験を前提とする求人がほとんど。

### Python
WebのAPIよりも、データ・機械学習・分析の文脈で採用されることが圧倒的に多い。
**Django**や**FastAPI**の求人もあるが、企業の主力Webスタックであることは稀。
データや機械学習の経験と組み合わせたときに最も効く。

### TypeScript（Node.js）
新しいスタートアップでサーバーサイドにも使われることが増えている。フロントと同じリポジトリで扱う形が多い。
AWS Lambdaを使ったサーバーレス開発でもよく見る。
フロントとバックの両方をカバーできると価値が高い。

---

## フロントエンド

### React + TypeScript
新規のフロントエンド開発では標準。**Next.js**と組み合わせることが多い。
素のJavaScriptではなくTypeScript前提。型のないReactはレガシー扱いされる。
この市場で最も費用対効果の高いフロントエンドのスキル。

### Vue.js
欧米に比べて日本での採用率が明確に高い。フルスタックで使うなら**Nuxt**。
中規模の自社サービス企業に定着していて、日本語ドキュメントも充実している。
存在は知っておく価値がある。ただし最初に学ぶならReactの方が無難。

### jQuery
SIerの案件やレガシーな企業サイトには今も残っていて、求人票にも出てくる。
わざわざ学ぶ必要はない。必要な現場に入れば自然に身につく。

---

## モバイル

### Swift / Kotlin
iOSとAndroidのネイティブ開発。自社アプリを持つ企業で安定した需要がある。

### Flutter
1つのチームで両プラットフォームを出す必要がある場合に伸びている。スタートアップと受託で多い。

---

## インフラ

### AWS
日本で圧倒的に強いクラウド。
**AWS資格は実際に評価される**。他の国の市場と比べても、日本の採用担当者は資格を重く見る傾向がある。

### Azure / Google Cloud
AzureはMicrosoft中心の企業に付随する。Google Cloudはメガベンチャーやデータ基盤のチームで見かける。

### Docker、Kubernetes、Terraform
自社サービスとメガベンチャーでは前提スキル。従来型のSIerの現場ではほとんど登場しない。

---

## ゼロから始めるなら

自社サービス企業を目標に、この順で学ぶ。

1. **TypeScript + React** — フロントエンドで最も需要が広い
2. **バックエンド言語をひとつ** — Railsの自社サービスを狙うならRuby、メガベンチャーならGo
3. **AWS** — Solutions Architect Associateは日本では実際に読まれる資格
4. **Git・テスト・CI** — [開発](../../dev/)で3つとも扱っている

ただし大半の求人では、上記のどれよりも日本語力が効く。英語で採用しているのは外資系と、ごく一部のメガベンチャー。
