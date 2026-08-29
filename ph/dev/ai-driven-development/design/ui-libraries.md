# Mga UI Library — Pagtaas ng Pinakamababang Antas ng Disenyo

[← Bumalik sa Design](README.md) | [← Bumalik sa Development](../../README.md)

![shadcn/ui](https://img.shields.io/badge/shadcn%2Fui-000000?style=flat-square&logo=shadcnui&logoColor=white)
![MUI](https://img.shields.io/badge/MUI-007FFF?style=flat-square&logo=mui&logoColor=white)
![Chakra UI](https://img.shields.io/badge/Chakra_UI-319795?style=flat-square&logo=chakraui&logoColor=white)

Kapag hiniling mo sa isang AI agent na "gawin mong mas maganda," sumusulat ito ng CSS mula sa simula sa bawat pagkakataon — bahagyang ibang asul, bahagyang ibang padding, bahagyang ibang button sa bawat screen. Pinapalitan ng UI library ang panghuhula na iyon ng isang nakatakdang bokabularyo, para ikaw at ang agent ay parehong bumubuo mula sa iisang set ng piyesa.

---

## Bakit napapaganda ng UI library ang disenyo

- **Consistency** — iisang scale ng spacing, kulay, at typography sa lahat ng screen, sa halip na mag-imbento kada file.
- **Libreng accessibility** — tama na agad ang keyboard navigation, focus ring, at ARIA role.
- **Responsive at dark mode** — inaasikaso ng mga component, hindi na inuulit sa bawat pagkakataon.
- **Mas kaunting ire-review** — mas madaling suriin ang `<Button variant="destructive">` kaysa sa 30 linya ng CSS.
- **Mas maikling prompt** — mas tiyak ang "gamitin ang existing na Card component" kaysa ilarawan ang card sa salita.

---

## Ang tatlong kinatawan

### shadcn/ui
Hindi npm dependency — kinokopya ng CLI ang **source ng component papasok sa iyong repo**. Tailwind CSS + Radix UI ang nasa ilalim.
Dahil nasa loob ng proyekto mo ang code, kayang basahin at i-edit ito ng agent tulad ng kahit anong file. **Pinakaangkop sa AI-driven development.**
React lang. Ito ang default na pinipili sa mga bagong Next.js project; ginagamit ng Vercel.

### Material UI (MUI)
Implementasyon sa React ng Material Design ng Google. Pinakamalaking set ng component sa tatlo, mature at masinsinang dokumentado.
Malakas ang sariling istilo — lalabas ang design language ng Google maliban kung mamumuhunan ka sa theming.
Malakas na pagpipilian para sa mga admin dashboard at enterprise app na kailangan ng lawak sa unang araw pa lang.

### Chakra UI
Style-props API — `<Box p={4} bg="gray.100">`. Accessible ang mga default at simple ang theming.
Mas mabilis matutunan kaysa MUI at neutral ang itsura, kaya hindi nito idinidikta ang hitsura ng app mo.
Magandang gitnang pagpipilian kapag gusto mo ng bilis pero ayaw mo ng itsurang Material.

---

## Paghahambing

| | shadcn/ui | MUI | Chakra UI |
|---|---|---|---|
| Paraan ng install | Kinokopya sa iyong repo | npm dependency | npm dependency |
| Styling | Tailwind CSS | Emotion / `sx` | Style props |
| Customization | Buo — sa iyo ang code | Theme API | Theme API |
| Default na itsura | Neutral | Material Design | Neutral |
| Dami ng component | Katamtaman | Napakarami | Marami |
| Bagay sa agent | Mataas — nababasa ang source sa repo | Katamtaman | Katamtaman |

---

## Pagpili ng isa

- Nasa Tailwind ka na, gusto mo ng buong kontrol, at ang agent ang sumusulat ng karamihan ng code → **shadcn/ui**
- Kailangan mo agad ng malawak na set ng component, enterprise o admin UI → **MUI**
- Gusto mo ng simpleng theming at mabilis na simula → **Chakra UI**

Pumili ng isa kada proyekto at manatili doon. Ang paghahalo ng mga library ay nagbabalik ng mismong hindi pagkakapare-pareho na iniiwasan mo nang mag-ampon ka ng isa — at nagbibigay sa agent ng dalawang magkatunggaling bokabularyo.
