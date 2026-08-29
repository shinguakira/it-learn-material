# Product Ideas — The Underlying Logic

[← Back to Product Idea](README.md) | [← Back to Home](../README.md)

Almost every IT product earns money in one of five ways. The category you land in is not a detail — it decides who signs the payment, how you are allowed to price, whether advertising works at all, and how long you will wait for the first yen.

Pick the category before you pick the features.

---

## The question underneath all of them

**Who pays, and what are they doing instead today?**

If you cannot name the person who approves the payment, you do not have a product yet. If you cannot name what they currently do instead, you have not found a problem — you have found a preference.

| Category | Who pays | What it replaces | How you charge |
|----------|----------|------------------|----------------|
| 1. Business efficiency | A company | Staff hours | A share of the cost saved |
| 2. Entertainment | A consumer | Free time and other leisure spending | Purchase, subscription, in-app |
| 3. Developer tools | Developers, or their employer | Building it themselves | Free core, paid hosting or support |
| 4. Ad-funded and matching | An advertiser, or the side seeking customers | An advertising budget | Impressions, or a fee per introduction |
| 5. Useful but neither | Either side of a transaction | An inconvenience | Commission per transaction |

---

## 1. Business efficiency

The strongest position of the five, because the value is arithmetic rather than opinion.

A task takes one employee 10 hours a month. Your tool takes it to 1. You have returned 9 hours. At ¥3,000 per hour that is ¥27,000 a month of value created, every month, for that one customer.

**Pricing.** Anchor on the saving, never on your development cost. Charging 10–30% of the money saved is easy to defend and easy for a manager to approve — they keep the rest. Development effort is your problem, not theirs; a feature that took six months and saves nobody anything is worth nothing.

**Selling — to B.** Someone has to sign. This is a conversation with a manager who holds a budget, not a download button. Expect weeks to months, several meetings, and a request for a trial. In exchange: large contracts, and customers who stay for years because ripping the tool out costs more than keeping it.

**Advertising.** Works poorly. Banners do not reach a purchasing manager in a buying mood. What reaches them is a case study with real numbers — "invoice processing went from 3 days to 4 hours" — plus referrals, industry events, and direct outreach. Advertising here generates leads at best; it never closes.

**The trap.** Every company believes its workflow is unique, and they are annoyingly often right. Either go narrow — one industry, one process, deeply — or make the tool configurable enough to bend. The undifferentiated middle is where efficiency products go to die.

---

## 2. Entertainment — games and leisure

You are not removing a cost here. You are competing for hours that people are free to spend however they like, against every other game, video, and feed in existence.

Value cannot be calculated, only felt. That cuts both ways: nobody can prove your price is too high, and nobody can prove they need you at all.

**Pricing.** One-time purchase, subscription, free-to-play with in-app purchases, or ad-supported. Free-to-play earns the most in aggregate and leans on a small minority of heavy spenders; a paid app earns less but predictably, and respects the player more.

**Selling — to C.** There is no sales conversation. The decision happens in seconds, on a store page, based on the screenshots, the price, and the reviews. Your storefront listing is your entire sales team.

**Advertising.** This is the one category where paid advertising is a primary channel rather than a supporting one. It is also brutally measurable: if it costs more to acquire a user than that user will ever spend, you are buying losses at scale. Streamers, short video, and word of mouth usually beat bought installs.

**The trap.** Hit-driven. Most titles earn almost nothing, and the bottleneck is being noticed, not being built. Budget for marketing as a real line item, not as whatever is left over.

---

## 3. Developer tools — OSS libraries and plugins

Your users are engineers, and engineers can build it themselves. What you actually sell is the time they would have spent doing that, plus the confidence that someone else maintains it.

Most of this category is given away. That is not a failure of monetisation — it is the distribution strategy.

**Pricing.** Open core, where the library is free and the hosted or enterprise version is paid. Or paid support and priority fixes. Or a paid plugin sold through a host platform's marketplace. Sponsorship exists but rarely pays a salary.

**Plugins deserve their own note.** Building on top of VS Code, Figma, Shopify, WordPress, or Slack means the host has already gathered your customers and already handles billing. You trade independence for a distribution channel you could never build yourself.

**Selling.** Almost none in the traditional sense. Adoption comes from documentation, a README that makes the value obvious in ten seconds, blog posts, and conference talks. Advertising is close to useless — developers actively filter it out.

**The trap.** Platform dependency: the host can absorb your feature into the core product in a single release, and you have no recourse. Free users convert at very low rates. Accept that the reliable payoff is often reputation — which converts into jobs, consulting, and the credibility to launch the next thing.

---

## 4. Ad-funded sites and matching

Here you are not selling software. You are selling attention, or you are selling introductions.

The distinction that matters: **the person using the site is not the person paying.** Design accordingly, and be honest with yourself about whose interests win when the two conflict.

**Advertising as the product.** Content, comparison, and community sites earn per impression or per click. This needs volume before it needs anything else — revenue arrives only after traffic does, which means months of building with nothing coming in.

**Matching as a replacement for advertising.** This is the more interesting half. A restaurant buying banner ads pays for impressions and hopes. A restaurant on a reservation platform pays only when a real customer actually books. Same budget, but the risk moves off the buyer and onto you.

That is a far easier thing to sell, and it commands a much higher price per unit, because you are charging for an outcome instead of for exposure. Any time you can convert someone's advertising spend into pay-per-result, you have found a good business.

**The trap.** Both halves need scale before they matter, and matching needs both sides at once — restaurants will not join without diners, diners will not come without restaurants. Solve one side manually and unprofitably at first. Also: traffic that depends entirely on search rankings can vanish in a single algorithm change.

---

## 5. Useful, but neither efficient nor entertaining

Uber does not save a company payroll, and nobody rides for fun. Matching apps do not make anyone more productive. They remove an inconvenience — waiting, searching, not knowing whom to ask — and people pay for that directly.

**Pricing.** Nearly always a commission on each transaction. You are not selling software to either side; you are taking a cut for making the transaction possible and trustworthy.

**Selling.** To both sides at once, which is what makes this the hardest category to start. Advertising works, but only once you have enough supply in one city or one niche for the experience to be good. Spending on demand before supply exists burns money and reputation together.

**The trap.** The most capital-hungry of the five, frequently regulated, and usually winner-take-most — the network effect that protects you once you lead is the same one crushing you while you do not. Start absurdly narrow: one city, one campus, one profession.

---

## Choosing between them

| | Capital needed | Time to first revenue | Ceiling | Hardest part |
|---|---|---|---|---|
| Business efficiency | Low | Weeks to months | Medium | Getting the first meeting |
| Entertainment | Medium | Immediately on launch | Very high | Being noticed at all |
| Developer tools | Very low | Months to years | Low to medium | Converting free users |
| Ad-funded and matching | Medium | Only after traffic | High | Reaching scale |
| Useful but neither | High | Only after both sides exist | Very high | The cold start |

Working alone, with no capital and no audience, business efficiency and developer tools are the realistic starting points. Efficiency pays sooner; developer tools compound your reputation.

---

## Selling to businesses vs. selling to consumers

The same product idea behaves completely differently depending on which of these you are in.

| | to B | to C |
|---|------|------|
| Who decides | A manager with a budget, plus whoever approves them | The user, right now |
| Deal size | Large | Small |
| Time to decide | Weeks to months | Seconds |
| What convinces them | Numbers, references, a working trial | Look, price, reviews |
| Main channel | Direct outreach, referrals, industry events | App stores, search, social, paid ads |
| Does advertising work | Only to generate leads; it never closes | Yes — often the primary channel |
| Churn | Low once embedded in the workflow | High |
| Support burden | Heavy per customer, but few customers | Light per customer, but enormous numbers |

A useful consequence: **to B forgives an ugly product and punishes a vague value claim. To C forgives a vague value claim and punishes an ugly product.**

---

## A test before you build

Three questions. If any answer is weak, the idea is not ready.

1. **Who signs the payment?** Name the role, not the market. "Small businesses" is not an answer; "the person who does month-end invoicing at a 20-person construction firm" is.
2. **What do they do instead today?** If the honest answer is "nothing", there is probably no problem worth paying to solve.
3. **What number changes for them afterwards?** Hours, cost, leads, bookings. If no number changes, you are in entertainment — and then reach, not value, is the thing you must solve.

Build after that, not before. The [Development](../dev/) section covers how.
