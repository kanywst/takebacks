# Accessibility Checklist

Target: the WCAG 2.1 AA criteria that make sense for text in a terminal. It builds on `requirements.md` (NFR7), `stories.md` (US5.2) and `user-flow.md`. The boxes are ticked in Build and Test, not here.

## Checks

| Done | Criterion | What it means here | How it is checked |
| --- | --- | --- | --- |
| [ ] | 1.3.1 Info and relationships | Each row has a word as its label. The relation is not shown by position alone | Test on the text of each mockup |
| [ ] | 1.3.2 Meaningful sequence | Read from top to bottom, the output makes sense: answer, check, undo, lost, note, tried, source | Test of the row order |
| [ ] | 1.4.1 Use of colour | With the colour codes removed, the text is identical | Test: coloured output without its codes equals plain output |
| [ ] | 1.4.3 Contrast | The shade comes from the person's theme, so 4.5:1 cannot be promised. `NO_COLOR` switches it off, and the word stays readable | Looked at once on a dark and a light theme |
| [ ] | 1.4.4 Resize text, 1.4.10 Reflow | The terminal sets the size. Sentences stay within 80 columns. Commands and links may wrap | Test of the line length |
| [ ] | 2.1.1 Keyboard | Everything starts from the shell prompt. No mouse, no menu | By design |
| [ ] | 2.2.1 Timing | Nothing waits for an answer or runs out | By design |
| [ ] | 2.3.1 Flashing | Nothing blinks, moves or is drawn again | By design |
| [ ] | 3.1.5 Reading level (AAA, taken as a goal) | Short sentences and common words | Read by the maintainer |
| [ ] | 3.2.4 Consistent identification | The same words for the same thing in every answer | Test of the first lines against `interaction-spec.md` |
| [ ] | 3.3.1 Error identification | The message says in words what is wrong and repeats the value | Test of each error in mockup 7 |
| [ ] | 3.3.3 Error suggestion | The next line shows a form that works | Test of each error in mockup 7 |
| [ ] | 4.1.2, 4.1.3 Name, role, status | No controls. The output is plain text that a screen reader reads as it comes | Listened to once with VoiceOver |

## Not Applicable

Images, video, forms, focus, headings, landmarks and ARIA roles: there are none.

## Known Limits

- A screen reader may read long links and commands character by character. They come after the answer, so nobody has to listen to them to get it.
- `source` blocks make an `IF` long. The order of the rows puts them last.
- Output is in English only.
