# Business Rules: `u2-quote-check`

What the quote check decides, and how. The data is in `entities.md`, and the order of the steps is in `functional-spec.md`. `Q1` to `Q5` are the answers in `functional-design-questions.md`. "C6" is the contract in `contract-summary.md`.

```yaml
rules:
  # 1. What is checked
  - id: BR1.1
    statement: The quotes and pages come only from RuleCatalogue
    category: constraint
    applies_to: Report
    trigger: start
    logic: Take every QuoteUse and every PageUse of the rules that ship. The check has no list of its own
    violation: none
    source: [FR8.1, C5]
  - id: BR1.2
    statement: Each page is fetched once, and each quote on a page has one result
    category: policy
    applies_to: PageText, QuoteResult
    trigger: start
    logic: >
      Leave out the part of an address after #, then put equal addresses together.
      Put equal quotes of the same page together. The result names every rule that uses it.
    violation: none
    source: [FR8.1, C5]
  - id: BR1.3
    statement: An empty list of quotes is a failure
    category: validation
    applies_to: Report
    trigger: start
    logic: IF there is no quote THEN say so on standard error and fetch nothing
    violation: exit code 2
    source: [C6]
  - id: BR1.4
    statement: The check takes no arguments
    category: validation
    applies_to: Report
    trigger: start
    logic: IF there is any argument THEN say how to call it on standard error and fetch nothing
    violation: exit code 2
    source: [C6]

  # 2. Reading a page
  - id: BR2.1
    statement: A page has up to three tries of 30 seconds each
    category: policy
    applies_to: PageText
    trigger: a page is fetched
    logic: >
      One try is everything from the request to the last byte, with all moves to other addresses.
      IF a try fails, for any reason in this group, THEN wait 5 seconds and try again, then 20 seconds and try a last time.
      IF the third try fails too THEN the page is not read, with the problem of the last try.
    violation: not read
    source: [FR8.3, Q4]
  - id: BR2.2
    statement: Only status 200 with an HTML page is an answer
    category: validation
    applies_to: PageText
    trigger: an answer arrives
    logic: >
      IF the last status is not 200, or the answer does not say that it is HTML, or it is not valid UTF-8,
      or it ends early THEN the try has failed.
    violation: the try has failed
    source: [FR8.3]
  - id: BR2.3
    statement: A page may move, over https only
    category: validation
    applies_to: PageText
    trigger: the site names another address
    logic: >
      Follow up to 10 moves, also to another site. Remember the last address.
      A new address without a site, such as /new/page, belongs to the site that sent it.
      IF the full new address does not start with https THEN the try has failed, and that address is not asked.
    violation: the try has failed
    source: [Q1]
  - id: BR2.4
    statement: A page has at most 10 MB
    category: constraint
    applies_to: PageText
    trigger: an answer is read
    logic: IF there are more than 10,000,000 bytes after unpacking THEN stop reading, and the try has failed
    violation: the try has failed
    source: [Q4]
  - id: BR2.5
    statement: A page with fewer than 500 characters of readable text is not read
    category: validation
    applies_to: PageText
    trigger: the text is made
    logic: Count the characters of the text after BR3.5. IF there are fewer than 500 THEN the try has failed
    violation: the try has failed
    source: [FR8.3, Q3]
  - id: BR2.6
    statement: One page at a time for each site, different sites at the same time
    category: policy
    applies_to: PageText
    trigger: pages are fetched
    logic: >
      A site is the host name in the address that the rule names.
      The next page of a site starts when all tries of the one before are over.
    violation: none
    source: [Q4]
  - id: BR2.7
    statement: The whole run ends within 20 minutes
    category: constraint
    applies_to: Report
    trigger: 20 minutes after the start
    logic: >
      Stop all requests and waits. Every page without a text by then is not read, with this reason.
      The report is written as always. Without this limit, a site that is down could hold up the run
      until GitHub stops it, and then there would be no list.
    violation: not read
    source: [FR8.4]
  - id: BR2.8
    statement: The check says who it is, and nothing else
    category: policy
    applies_to: PageText
    trigger: a request is sent
    logic: >
      Each request names the program and the address of its repository, takebacks-quotecheck
      (+https://github.com/kanywst/takebacks). It sends no cookie, no login and no address it came from,
      and it keeps nothing that a site hands it.
    violation: none
    source: [Q5, NFR3]

  # 3. From a page to its text
  - id: BR3.1
    statement: What no reader sees does not count
    category: constraint
    applies_to: PageText
    trigger: the text is made
    logic: >
      Leave out comments, and these elements with all they contain: script, style, template, noscript, svg, title.
      Letter case of their names does not matter. What is left out leaves nothing behind, not even a space.
      A comment ends only at -->.
      script, style, title and noscript end at their first closing tag, whatever stands before it.
      template and svg end at the closing tag that belongs to them, so inner ones of the same name are counted.
      An svg that closes itself, <svg/>, contains nothing.
      IF one of them is not closed THEN the rest of the page does not count.
      Text that is hidden by a style or an attribute cannot be told apart and does count.
    violation: none
    source: [FR8.1, Q2]
  - id: BR3.2
    statement: Tags inside a line vanish, all others become a space
    category: calculation
    applies_to: PageText
    trigger: the text is made
    logic: >
      These vanish: a, abbr, b, bdi, bdo, cite, code, data, dfn, em, font, i, kbd, mark, q, s, samp, small, span,
      strong, sub, sup, time, tt, u, var, wbr. Letter case of the name does not matter.
      Every other tag, known or not, becomes one space.
    violation: none
    source: [FR8.1, Q2]
  - id: BR3.3
    statement: A tag starts with < and a letter, a slash with a letter, an exclamation mark or a question mark
    category: calculation
    applies_to: PageText
    trigger: the text is made
    logic: >
      Any other < is text. A > inside a quoted attribute does not end the tag.
      IF a tag is not closed THEN the rest of the page does not count.
    violation: none
    source: [FR8.1]
  - id: BR3.4
    statement: Character references are read once, after the tags are gone
    category: calculation
    applies_to: PageText
    trigger: the text is made
    logic: So &lt;value&gt; becomes the text <value>, and &amp;lt; becomes &lt;
    violation: none
    source: [FR8.1]
  - id: BR3.5
    statement: Quote and text are compared in the same plain form
    category: calculation
    applies_to: PageText, QuoteResult
    trigger: the text is made, and a quote is looked up
    logic: >
      The marks U+2018, U+2019, U+201A and U+201B become ', and U+201C, U+201D, U+201E and U+201F become ".
      U+200B, U+2060, U+FEFF and U+00AD, which nobody sees, vanish.
      Every run of white space, with line breaks and spaces that do not break, becomes one space.
      White space at both ends vanishes. Nothing else changes: letter case, dashes and all other signs count.
    violation: none
    source: [FR8.1]
  - id: BR3.6
    statement: A quote is found only as a whole
    category: validation
    applies_to: QuoteResult
    trigger: a quote is looked up
    logic: >
      The quote stands in the text without a gap.
      IF it starts with a letter or digit THEN no letter, digit, - or _ stands right before it.
      IF it ends with a letter or digit THEN none of these stands right after it.
      IF only some of the places fit THEN one is enough.
      So "30 days" is not found in "130 days", and "restore-db" is not found in "restore-db-instance".
      IF nothing is left of a quote in its plain form THEN it is missing.
    violation: missing
    source: [FR8.1]

  # 4. Results
  - id: BR4.1
    statement: Each quote is found, missing or not read
    category: policy
    applies_to: QuoteResult
    trigger: its page is done
    logic: >
      IF the page was not read THEN not read, with the problem.
      IF it was read and the quote is in its text (BR3.6) THEN found.
      OTHERWISE missing.
    violation: none
    source: [FR8.1, FR8.2]
  - id: BR4.2
    statement: A page under "pages read" has to be at its own address
    category: policy
    applies_to: PageResult
    trigger: the page is done
    logic: >
      This holds for every page under "pages read", also when it has quotes. Its quotes get their own results by BR4.1.
      IF the page was not read THEN not read, with the problem.
      IF its last address differs THEN not read, with the new address. One slash more or less at the end does not count.
      OTHERWISE read.
      A site can send a page that is gone to its start page. What the rule says about this page is that it
      mentions no way back, and no quote can show that.
    violation: not read
    source: [Q1, C5]
  - id: BR4.3
    statement: A quote that moved is found, and the log says so
    category: policy
    applies_to: QuoteResult
    trigger: a quote is found at another last address, by the comparison of BR4.2
    logic: Write one line for the page with the new address. It is not a problem and does not change the exit code
    violation: none
    source: [Q1]

  # 5. The end of a run
  - id: BR5.1
    statement: Exit code 0 means that everything was found and read
    category: policy
    applies_to: Report
    trigger: the report is done
    logic: >
      IF every quote is found and every page is read THEN 0.
      IF at least one quote is missing, or one quote or page is not read THEN 1.
      IF the check could not run, failed inside or could not write its report THEN 2.
    violation: none
    source: [FR8.4, C6]
  - id: BR5.2
    statement: The report lists every problem, then the totals
    category: policy
    applies_to: Report
    trigger: all pages are done
    logic: >
      One line for each quote that is missing or not read and for each page that is not read, with the result,
      every rule that needs it, the quote if there is one, the page and the detail. Then the lines of BR4.3.
      The last line has the number of quotes that are found, missing and not read, and of pages under "pages read"
      that are read and not read.
      Quotes that are found are only counted. The order is by page, then by quote, and never depends on which site was faster.
    violation: none
    source: [FR8.4, C6]
  - id: BR5.3
    statement: Text from outside cannot do anything in the log
    category: constraint
    applies_to: Report
    trigger: a line is written
    logic: >
      No text of a page is printed. A new address or a problem from outside is printed on one line, without
      signs that steer a terminal, and at most 200 characters of it.
      Every line starts with a word of our own, because GitHub reads a line that starts with :: as an order.
    violation: none
    source: [FR8.4, C6]
  - id: BR5.4
    statement: The check changes nothing
    category: constraint
    applies_to: Report
    trigger: always
    logic: It writes no file, opens no issue, and asks only for the pages of the rules and the addresses they move to
    violation: none
    source: [FR8.4]

  # 6. When it runs
  - id: BR6.1
    statement: It runs once a week by itself, by hand, and when another workflow calls it
    category: policy
    applies_to: Report
    trigger: the schedule, a person or a workflow
    logic: >
      The schedule needs no push. By hand or by call, a commit, tag or branch can be named.
      Without one, the commit of the run is checked.
    violation: none
    source: [FR8.1, FR8.5, C6]
  - id: BR6.2
    statement: The log names the exact commit that was checked
    category: policy
    applies_to: Report
    trigger: start of the workflow
    logic: Write the full hash of what was checked out, before the check starts
    violation: the run fails
    source: [FR8.5, C6]
  - id: BR6.3
    statement: The workflow can only read the repository
    category: authorization
    applies_to: Report
    trigger: always
    logic: >
      No secret, no right to write, and no login that stays behind after the checkout.
      Every action it uses is pinned to a full commit hash.
    violation: none
    source: [FR8.4, NFR10, C6]
  - id: BR6.4
    statement: The quote check is not part of takebacks
    category: constraint
    applies_to: Report
    trigger: always
    logic: >
      It is a program of its own that is never released. takebacks holds no code of it and still no network code.
      The normal tests of both need no network.
    violation: the tests fail
    source: [NFR2, C6]
```

## Summary

| Group | Rules | About |
| --- | --- | --- |
| 1 | BR1.1 to BR1.4 | Which quotes and pages, and how it is called |
| 2 | BR2.1 to BR2.8 | Fetching a page, and when it counts as not read |
| 3 | BR3.1 to BR3.6 | From HTML to text, and finding a quote in it |
| 4 | BR4.1 to BR4.3 | Found, missing, not read |
| 5 | BR5.1 to BR5.4 | Exit code and report |
| 6 | BR6.1 to BR6.4 | The workflow, and the border to `takebacks` |
