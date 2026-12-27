# Tech Stack Decisions: `u3-exact-answers`

Built on `requirements.md`, `functional-spec.md`, `rules.md` and C2 in `contract-summary.md`. T1 to T8 of `u1-first-answers` stay. There is no new library in the module and no new service.

## Decisions

| # | Topic | Decision | Reason | Not chosen |
| --- | --- | --- | --- | --- |
| T9 | Writing the JSON | `encoding/json` of the standard library, with the fields in the order of C2 and `<`, `>`, `&` left as they are. One step after it turns the signs of BR9.4 that JSON allows into escapes | It handles quotes and invalid bytes, which are easy to get wrong. It is fast enough, see "Tried Before" in `performance-requirements.md` | A writer of our own: more code in the place where a mistake breaks every reader |
| T10 | Checking the schema | A small check of our own in the tests. It knows only the words that the schema file uses, and fails when the file has any other word | The schema uses few words. The module keeps an empty list of dependencies (NFR9.4). A word that is silently skipped would be the main danger, so it is an error | `santhosh-tekuri/jsonschema`: Apache-2.0 and kept up, but it needs `golang.org/x/text`, and the module lists nothing today |
| T11 | Proof that our own check is right | The schema file is also given to the Python package `jsonschema` 4.26.0, together with every JSON of the tests and the objects that must not fit. Its checks for `format` are switched on, with the extra `format-nongpl`, because without them it takes any text for a date or a link. This is done by hand whenever the schema file changes, and the result, with the version, stands in the summary of the code or in the pull request | Our check and our schema could be wrong in the same way. The file changes rarely, because a new format needs a new number | The same in every run of the checks: another tool to keep at a fixed version, for a file that hardly changes |
| T12 | The schema in the program | It is a file in the repository and is not compiled in | No option prints it | Compiled in: more to test, and nobody asked for it |

## Words the Schema Uses

`$schema`, `title`, `$defs`, `$ref`, `type`, `const`, `enum`, `pattern`, `format`, `required`, `properties`, `items`, `minItems`, `uniqueItems`, `minimum` and `oneOf`. Of `format`, only `date-time` and `uri` appear. JSON Schema lets a checker ignore `format`, but ours checks both.

## When to Look Again

If a later version of the format needs many more words of JSON Schema, a library is the better choice. It would then be used by the tests only, with its reason in the pull request.
