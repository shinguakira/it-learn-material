# Country-Specific Factors — Japan

[← Bumalik sa Japan](README.md)

Ang klasipikasyon ng kompanya, ang mga porma ng kontrata, at ang istraktura ng subcontracting na nasa job market lamang ng Japan. Ang stack ay nasa [Tech Stack Trend](techstack-trend.md).

![Data](https://img.shields.io/badge/data-sourced-brightgreen?style=flat-square)

---

## Mga uri ng kompanya

> Hindi mula sa pampublikong dokumento ang bahaging ito.

### SIer / SES — 受託開発・客先常駐
Mga contractor na gumagawa ng sistema para sa ibang kompanya, madalas nakadestino sa site ng kliyente. Ito ang pinakamalaking grupo ng employer pagdating sa bilang ng tao.
Java sa Spring Boot, Oracle o SQL Server, waterfall process, matagal nang nabubuhay na legacy code.
Pinakamababa ang hadlang sa pagpasok; pinakakaunti ang pagkakalapit sa modernong tooling.

### 自社サービス — mga product company
Mga kompanyang may sariling produkto, kaya sila ang pumipili ng stack.
Ruby on Rails, PHP/Laravel, Go, TypeScript. Normal dito ang Git, code review at CI.
Dito nakalagay ang malaking bahagi ng modernong web work, at ito ang pinupuntahan ng mga career changer.

### メガベンチャー — malalaking tech firm
Mercari, CyberAgent, DeNA, LINEヤフー, Rakuten at iba pa.
Go at Kotlin sa backend, TypeScript at React sa harap, Kubernetes sa ilalim.
Pinakamahirap pasukan, pinakamatibay ang engineering culture, pinakamataas ang bayad maliban sa 外資系.

### 外資系 — mga foreign-affiliated
Google, AWS, Microsoft, Indeed at iba pang may tanggapan sa Japan.
Standard na global stack; **Ingles ang tunay na kailangan**, hindi ang isang partikular na framework.
Pinakamataas ang kompensasyon, pinakakaunti ang bakante.

---

## SES — nakadestino sa kliyente, pero ang employer ang nag-uutos

Ang SES (システムエンジニアリングサービス) ay salita ng job ad at ng industriya, hindi uri ng kontrata sa batas. Ang kontratang nasa ilalim nito ay 準委任, isang quasi-mandate. Nagtatrabaho ang engineer sa site ng kliyente, ngunit sa sariling employer nanggagaling ang utos at ang pagsubaybay sa oras.

| Porma | Sino ang nag-uutos sa manggagawa | May pananagutan sa pagtapos ng output |
|---|---|---|
| 労働者派遣 — worker dispatch | ang kliyente | wala |
| 請負 — kontrata para sa resulta | ang employer | mayroon |
| 準委任 — quasi-mandate (SES) | ang employer | wala |

Nagkakaiba ang 請負 at 準委任 sa pananagutan sa pagtapos ng gawa; pareho ang pagtrato sa kanila pagdating sa pag-uutos. Ang dispatch lamang ang pormang puwedeng diretsong utusan ng kliyente ang manggagawa.

Ayon sa Ministry of Health, Labour and Welfare, ang pagpapasya kung dispatch o contracting ang isang kaayusan ay batay **sa tunay na kalagayan, hindi sa porma ng kontrata**. Ang batayan ay ang 「労働者派遣事業と請負により行われる事業との区分に関する基準」 (Ministry of Labour Notification No. 37 ng 1986, ang 37号告示). May tatlong tomo ng Q&A na nailabas; idinagdag ang Q8 sa ikatlong tomo noong 25 Mayo 2026. Ang mga kasong iba sa nailathalang halimbawa ay hinuhusgahan isa-isa ng bawat prefectural labour bureau.

Para sa system development na ginagawa sa ilalim ng kontratang 請負, may abiso na ipinadala sa mga prefectural labour bureau noong 13 Mayo 2021.

Magkaiba ang pananagutan ng employer, ng kliyente at ng nag-order sa kaligtasan sa trabaho at sa pamamahala ng oras ng trabaho, depende kung dispatch o contracting. Kaya iginuguhit ang pagkakaiba.

### 偽装請負 — nakabalatkayong contracting

Hindi ang pagkakadestino sa site ng kliyente ang problema. Ang sinusuri ay sino ang nag-uutos. Sa ilalim ng kontratang 準委任 o 請負, kung diretsong inuutusan ng kliyente ang nakadestinong engineer, ituturing na worker dispatch ang kaayusan kahit anuman ang pamagat ng kontrata. Iyon ang 偽装請負.

---

## 多重下請け — subcontracting na maraming baitang

Ang trabahong napanalunan ng prime contractor ay dumadaloy pababa sa first-tier subcontractor, pagkatapos sa pangalawa, at pababa pa. May kinukuhang margin ang bawat baitang, kaya bumababa ang unit price habang pababa. Ang employer ng engineer na nakadestino sa isang kliyente ay maaaring nasa ilang baitang pa sa ilalim ng kliyenteng iyon.

Pinangalanan ito ng Japan Fair Trade Commission bilang katangian ng industriya. Sa pahayag ng layunin ng ulat nitong 「ソフトウェア業の下請取引等に関する実態調査報告書」, inilabas noong 29 Hunyo 2022, tinawag nito ang industriya ng software na 「多重下請構造型のサプライチェーン」 at sinabing may pangamba sa loob nito na may paglabag sa Subcontract Act gaya ng 買いたたき (pagpilit ng mababang presyo) at paghingi ng walang bayad na trabaho sa pagbabago ng specification. Sinaklaw ng survey ang 21,000 kompanyang may kapital na 300 milyong yen o mas mababa, sa pamamagitan ng questionnaire at ng pakikipanayam sa mga negosyo at samahan sa industriya.

Mga numero ayon sa artikulong sumaklaw sa ulat (i Magazine):

| Bahagi | Halaga |
|---|---|
| Mga sumagot | 4,739 kompanya, 540 freelance SE, 1,776 employee SE |
| Panahon ng survey | Oktubre 2021 – Hunyo 2022 |
| Nakaranas ng 買いたたき | 15.7% |
| Hindi makatwirang pagbabago sa output | 14.2% |
| Pagbawas sa bayad sa subcontract | 13.5% |
| Hindi masasabing may kaalaman sa hinihingi ng Subcontract Act | 49.0% |

Maraming negosyo ang sumagot na nararamdaman nila ang pag-iral ng mga tagapamagitan na walang idinadagdag — 中抜き. Natuklasan din sa ulat na malaking bahagi ng mga transaksyon ay nasa labas ng Subcontract Act at maaaring maging usapin ng abuse of superior bargaining position sa ilalim ng Antimonopoly Act.

---

## Mga Sanggunian

- [労働者派遣事業と請負により行われる事業との区分に関する基準（37号告示）関係疑義応答集 (MHLW)](https://www.mhlw.go.jp/bunya/koyou/gigi_outou01.html)
- [労働者派遣事業と請負により行われる事業との区分に関する基準 (37号告示)](https://www.mhlw.go.jp/content/000780136.pdf)
- [Abiso sa system development sa ilalim ng kontratang 請負 (MHLW, 13 Mayo 2021)](https://www.mhlw.go.jp/content/000780139.pdf)
- [ソフトウェア業の下請取引等に関する実態調査報告書について (JFTC, 29 Hunyo 2022)](https://www.jftc.go.jp/houdou/pressrelease/2022/jun/220629_software.html)
- [Ang buong ulat](https://www.jftc.go.jp/houdou/pressrelease/2022/jun/220629_sw_03.pdf)
- [ソフトウェア取引の買いたたき・減額・支払遅延・やり直し・中抜きの実態 (i Magazine)](https://www.imagazine.co.jp/software-contract-koutori/)
