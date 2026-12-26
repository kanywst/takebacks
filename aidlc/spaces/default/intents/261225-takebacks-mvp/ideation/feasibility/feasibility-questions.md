# Feasibility Questions

## Q1. [Product owner] Time and money

What limits are there on calendar time and spending for the first version? They decide how many rules can be checked before the release.

- A. No deadline and no spending: free tools and hosting only
- B. A target release date (please give it under X), free tools and hosting only
- C. A target release date and a small budget (please give both under X)
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. No deadline and no spending: free tools and hosting only (**Mode:** chat; chosen on the instruction "ぜんぶやれ")

## Q2. [Product owner] Trying the undo commands for real

`docs/sources.md` says none of the undo commands has been run against a real resource. Trying them needs accounts, may cost money, and some cannot be tried without waiting days or contacting support. What is possible for the first version?

- A. None on cloud services: rely on official documentation. Try only what runs locally for free (git, Docker, Helm, kubectl, Terraform, files)
- B. The same as A, plus cloud commands that can be tried on a personal account at no or almost no cost
- C. Every undo command must be tried before its rule ships
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. None on cloud services: rely on official documentation. Try only what runs locally for free (git, Docker, Helm, kubectl, Terraform, files). Each rule shows whether its undo was tried for real (**Mode:** chat; chosen on the instruction "ぜんぶやれ")

## Q3. [Developer] Language and skills

The brief asks for one Go binary. Is that a fixed constraint?

- A. Yes, Go is fixed, and you are comfortable maintaining it
- B. A single binary is fixed, the language is open
- C. Neither is fixed
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. Yes, Go is fixed, and you are comfortable maintaining it (**Mode:** chat; chosen on the instruction "ぜんぶやれ")

## Q4. [Operations engineer] Where it is hosted and how people get it

The scheduled job that checks the quotes needs somewhere to run, and users need a way to install the tool.

- A. The existing public GitHub repository, with GitHub Actions for tests, releases and the scheduled job. Install from GitHub Releases or `go install`
- B. The same as A, plus a Homebrew tap
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. The existing public GitHub repository, with GitHub Actions for tests, releases and the scheduled job. Install from GitHub Releases or `go install`. A Homebrew tap can come later (**Mode:** chat; chosen on the instruction "ぜんぶやれ")

## Q5. [Product owner] Rules and obligations

takebacks reads no credentials, calls no cloud and stores no personal data by design. It does republish short quotes from vendor documentation. Are there any compliance or legal requirements to respect?

- A. None beyond an open source licence for the code, and quotes kept short with a link to the source
- B. The same as A, plus a notice that the answer is information and not a guarantee
- C. Not yet defined
- X. Other (please specify)

[Answer]: B. The Apache-2.0 licence already in the repository, short quotes with a link to the source, and a notice that the answer is information and not a guarantee (**Mode:** chat; chosen on the instruction "ぜんぶやれ")

## Q6. [Product owner] Anything in the way

Is there anything that could stop or delay the work, such as other projects taking priority or a name conflict?

- A. None
- B. Other projects may take priority at times
- C. Not identified
- X. Other (please specify)

[Answer]: A. None (**Mode:** chat; chosen on the instruction "ぜんぶやれ")

## Consolidated Summary Confirmation

- Time and money: no deadline and no spending.
- Trying undo commands: only what runs locally for free. Cloud rules rely on official documentation, and each rule shows whether its undo was tried for real.
- Language: Go, as one binary.
- Hosting and install: the existing public GitHub repository and GitHub Actions. Install from GitHub Releases or `go install`; a Homebrew tap can come later.
- Legal: Apache-2.0, short quotes with a link to the source, and a notice that the answer is information and not a guarantee.
- Blockers: none.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
