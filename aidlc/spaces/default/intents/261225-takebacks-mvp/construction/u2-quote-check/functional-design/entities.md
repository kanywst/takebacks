# Entities: `u2-quote-check`

The data of the quote check. It makes the QuoteChecker of `components.md` and the contracts C5 and C6 in `contract-summary.md` precise for `unit-of-work.md` U2. Nothing is stored. Everything lives for one run.

```yaml
entities:
  - name: QuoteUse
    owner: RuleCatalogue
    description: A quote and what it is used for. Contract C5, not changed here
    attributes:
      - {name: quote, type: text, required: true}
      - {name: page, type: address, required: true}
      - {name: checkedOn, type: date, required: true, constraints: not used by the quote check}
      - {name: commandName, type: text, required: true}
      - {name: supports, type: text, required: true}

  - name: PageUse
    owner: RuleCatalogue
    description: A page that was read and mentions no way back. Contract C5, not changed here
    attributes:
      - {name: page, type: address, required: true}
      - {name: readOn, type: date, required: true, constraints: not used by the quote check}
      - {name: commandName, type: text, required: true}

  - name: PageText
    owner: QuoteChecker
    description: What one page gave after all its tries
    attributes:
      - {name: page, type: address, required: true, unique: within the run, constraints: 'without the part after #'}
      - {name: lastAddress, type: address, required: false, constraints: where the page was found in the end. Set only when the page was read}
      - {name: text, type: text, required: false, constraints: readable text in the form of BR3.5. Set only when the page was read}
      - {name: problem, type: text, required: false, constraints: why the last try failed. Set only when the page was not read}
    constraints:
      - It has either a text or a problem, never both and never neither

  - name: QuoteResult
    owner: QuoteChecker
    description: What became of one quote on one page
    attributes:
      - {name: quote, type: text, required: true}
      - {name: page, type: address, required: true}
      - {name: result, type: choice, required: true, allowed: [missing, not-read, found], default: not-read}
      - {name: detail, type: text, required: false, constraints: 'the problem of the page, or the new address'}
      - {name: uses, type: list of QuoteUse, required: true, min: 1}
    constraints:
      - quote and page together are unique within the run

  - name: PageResult
    owner: QuoteChecker
    description: Whether a page listed under "pages read" is still at its address. Every listed page has one, also when it has quotes
    attributes:
      - {name: page, type: address, required: true, unique: within the run}
      - {name: result, type: choice, required: true, allowed: [not-read, read], default: not-read}
      - {name: detail, type: text, required: false}
      - {name: uses, type: list of PageUse, required: true, min: 1}

  - name: Report
    owner: QuoteChecker
    description: The outcome of the run
    attributes:
      - {name: quotes, type: list of QuoteResult, required: true, min: 1}
      - {name: pages, type: list of PageResult, required: true, constraints: may be empty}
    constraints:
      - It passes only when every quote is found and every page is read

relationships:
  - {from: PageText, to: QuoteResult, kind: one to many, meaning: the text in which the quote is looked up}
  - {from: PageText, to: PageResult, kind: one to at most one, meaning: the same page can have quotes and stand under "pages read"}
  - {from: QuoteUse, to: QuoteResult, kind: many to one, meaning: the same quote can support several statements}
  - {from: PageUse, to: PageResult, kind: many to one, meaning: several rules can rest on the same page}
  - {from: Report, to: QuoteResult, kind: one to many, meaning: contains}
  - {from: Report, to: PageResult, kind: one to many, meaning: contains}
```

## Summary

| Entity | In one sentence |
| --- | --- |
| QuoteUse, PageUse | What the rules rest on, as RuleCatalogue lists it |
| PageText | The readable text of one page, or why there is none |
| QuoteResult | Found, missing or not read, with every rule that needs the quote |
| PageResult | Read or not read, for every page under "pages read", also when it has quotes too |
| Report | All results. It decides the exit code |

The first value a result has is "not read". A mistake that leaves out a step can so never show a quote as found.
