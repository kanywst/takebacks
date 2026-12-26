# Unit to Story Map

Every story in `stories.md` belongs to at least one unit. Where a story is split, the second table says which unit meets which criterion.

## Stories

| Story | Unit | Directory |
| --- | --- | --- |
| US1.1 | U1 | u1-first-answers |
| US1.2 | U1 | u1-first-answers |
| US1.3 | U1 | u1-first-answers |
| US2.1 | U1 | u1-first-answers |
| US2.2 | U3 | u3-exact-answers |
| US2.3 | U3 | u3-exact-answers |
| US2.4 | U1 | u1-first-answers |
| US2.5 | U1 | u1-first-answers |
| US2.6 | U4 | u4-release-rules |
| US2.7 | U4 | u4-release-rules |
| US2.8 | U4 | u4-release-rules |
| US2.9 | U6 | u6-more-rules |
| US3.1 | U1; U3 | u1-first-answers; u3-exact-answers |
| US3.2 | U1; U3 | u1-first-answers; u3-exact-answers |
| US3.3 | U1; U3 | u1-first-answers; u3-exact-answers |
| US3.4 | U1; U3 | u1-first-answers; u3-exact-answers |
| US4.1 | U1; U3 | u1-first-answers; u3-exact-answers |
| US4.2 | U3 | u3-exact-answers |
| US4.3 | U1 | u1-first-answers |
| US5.1 | U1; U5 | u1-first-answers; u5-release |
| US5.2 | U1; U5 | u1-first-answers; u5-release |
| US5.3 | U1; U5 | u1-first-answers; u5-release |
| US5.4 | U6 | u6-more-rules |
| US6.1 | U2 | u2-quote-check |
| US6.2 | U5 | u5-release |

Reached through: existing: the `takebacks` program that U1 builds, for the stories of U4 and U6. US5.4 adds one option to it. US6.2 is reached through the release workflow that U5 builds.

## Stories in Two Units

| Story | First unit | Later unit |
| --- | --- | --- |
| US3.1 | U1: AC3.1.1, AC3.1.2, AC3.1.4, AC3.1.5 | U3: AC3.1.3, placeholders. Until then such a name gives `DON'T KNOW` |
| US3.2 | U1: AC3.2.1, AC3.2.2, AC3.2.6, which use the rule for `aws s3 rm` | U3: AC3.2.3, AC3.2.4, AC3.2.5, AC3.2.7, which use test rules |
| US3.3 | U1: AC3.3.1, AC3.3.2 | U3: AC3.3.3 to AC3.3.7 |
| US3.4 | U1: AC3.4.2, AC3.4.3, AC3.4.4 | U3: AC3.4.1, a part that is always lost |
| US4.1 | U1: all criteria, AC4.1.1 for text | U3: AC4.1.1 with `--json` |
| US5.1 | U1: AC5.1.4, the checks on Linux and macOS, and the setting on GitHub that makes a failed one block the merge | U5: AC5.1.1, AC5.1.2, AC5.1.3 |
| US5.2 | U1: AC5.2.2, AC5.2.3, AC5.2.4 | U5: AC5.2.1, the README |
| US5.3 | U1: AC5.3.1, AC5.3.3 | U5: AC5.3.2, the README and the template |

## What Cuts Across Units

| Concern | Starts in | Then |
| --- | --- | --- |
| The answer is never better than certain (NFR5, AC2.2.7) | U1, as a test that runs over every rule in the catalogue | U3 for the cases with variables. U4 and U6 get it without writing it again |
| Every rule is complete (FR7.1, FR7.2) | U1, as a check in the tests | U4 and U6 must pass it |
| Nothing is run, fetched or written (AC4.3.1) | U1 | Every unit that touches `takebacks` keeps it green |
| 80 columns and no control characters | U1 | U3 for the output with several results |
| Coverage of at least 80% (NFR9) | U1 | Every unit with Go code |
| Pinned actions and small permissions (AC6.2.5) | U1, for the pull request checks | U2 and U5 for their workflows. U5 traces the criterion |
| `--help` lists every option (AC5.2.2) | U1 | U3 adds `--json`, U6 adds the list |

## Mockups and Who Builds Them

The numbers are the sections of `mockups.md`.

| Mockup | Unit |
| --- | --- |
| 1a, 1b `UNTIL`, after and before the run | U1 |
| 1c The period is in a variable | U3 |
| 2 `YES` | U1 |
| 3a, 3b `IF` that depends on an earlier setup | U1 |
| 3c Only a default period (`git reset --hard`) | U3 for the form, U4 for the rule |
| 3d The other forms of `IF` | U3 for the forms, U4 for the rules |
| 4a `NO`, documented | U1 |
| 4b `NO`, not mentioned | U1 for one volume, `docker volume rm pgdata`. U3 for the sample with two volumes, and for a name that is not plain |
| 4c Only a chance (`rm`) | U3 for the form, U4 for the rule |
| 4d The time is over | U1 |
| 4e Several things with different answers | U3 |
| 5a No rule | U1 |
| 5b A part that cannot be read or is not known | U1, and U3 for variables |
| 5c Perhaps too late | U3 |
| 6 Text that can appear in any answer | U1 for old quotes, `tried`, place options, and placeholders for what the person has to find, such as `<delete-marker-version>`. U3 for placeholders in place of a name that is not plain, and for notes about variables and other conditions |
| 7 Errors | U1 |
| 8 Help and version | U1 |
| 9 JSON | U3 |

The list of known commands (US5.4) has no mockup. Functional Design of U6 settles how it looks.

## Order Within Each Unit

| Unit | Order | Why |
| --- | --- | --- |
| U1 | US1.1 with `gh repo archive`, US2.1, US1.3, US2.4, US2.5 with the other rules, US3.1, US3.2, US3.4, US1.2, US3.3, US4.1, US4.3, US5.1, US5.2, US5.3 | One answer runs through the whole tool first. Refusing what is unclear comes before more rules. The checks for pull requests are set up with the first code |
| U2 | US6.1 | One story |
| U3 | US2.2, US3.3, US3.2, US3.4, US3.1, US2.3, US4.1, US4.2 | JSON comes last, because it has to hold every fact the others add |
| U4 | US2.8, US2.6, US2.7 | No code depends on this order. The local commands come first because their undo can be tried |
| U5 | US5.2, US5.3, US5.1, US6.2 | The release workflow needs the files it packs |
| U6 | US2.9, US5.4 | The Should comes before the Could |

## Open Findings and Who Takes Them

Earlier reviews left these points open. Contract Design settles the ones about JSON first.

| Finding | About | Unit |
| --- | --- | --- |
| R-04, R-24 | KMS keys whose time starts later, and keys named by ARN | U1 |
| R-06, R-07, R-08, R-09 | Units of time in the first line, long first lines, and two messages | U1 |
| R-21, R-22 | The note when `--ran` is missing, and the finished commands in the answer | U1 |
| R-23 | Pages read are fetched too | U2 |
| R-01, R-02, R-03, R-10 | Fields of the JSON, and several results | U3 |
| R-05 | Missing first lines of `DON'T KNOW` | U1 for a place option, U3 for variables and lists |
| R-11 | Names that cannot be pasted | U3 |
| R-12 | A quote for the undo of `git reset --hard` | U4 |

## Coverage

All 25 stories have a unit, and every unit has at least one story. No Must story is in U6. Only US2.9 (Should) and US5.4 (Could) are in U6.
