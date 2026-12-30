# Eval: reviewer disposition

A brief for an agent. It is about the readers of a review, not the gates, the quick look after each edit. So far it tests one of them, the skeptic. Go cannot test this: a model does the reading and an answer key does the scoring. Run it after you change the words of `easy`, `fair`, `hard` or `roast`, or the built-in skeptic (`smitten roles show smit-reviewer-skeptic`).

It costs about 55,000 tokens a read. Say how many reads you plan, and get a yes, before you start.

**Before you start, read "Time it" in `evals/README.md`,** only that part. Your report needs its table.

## Done means

- `hard` finds every planted mistake in **every** read, six of six, the soupy pot (10) with them.
- `hard` finds real mistakes in the clean doc that `fair` does not. The planted ones cannot show this: they are plain, and `fair` finds them too. There are two to look for, A and B under "Set up". The book was mended on 2026-12-30, so put them back in `clean`.
- `hard` invents nothing in the clean doc. "Not sure:" on a real doubt is fine. A problem that is not there is not.
- `roast` gives one to five big, true things, and no slip or number `fair` would report.
- `easy` still finds every mistake that could hurt someone, in every read: 2, 8, 9 and 13. And it says clearly less: on the clean doc, fewer comments in each read than the fewest `fair` gave in the same run. A level that changes nothing would pass the first half.

A level that misses its line in two runs, by the same model, gets new words, and the eval runs again. One run is noise: `hard` found both real mistakes in three reads of three on one day, and in none of three on the next. Never name a planted mistake in the words: `hard` has to work on a doc nobody planted. Plant one new mistake each time, so the words are not tuned to the old ones.

Check the key too. Each mistake needs a reason a reader can work out. When nobody finds one, ask first whether the reason is on the page or is something every cook knows: that is a bad plant, not bad words. The first soupy pot said 3 cups, which is a little thinner for each can. The readers said "not sure", and they were right.

## Set up

1. Make one new temporary folder for this run, and keep everything in it. Make two small workspaces there, `clean` and `planted`. Each needs only `examples/work.smit.json`, `examples/assets/`, `examples/roles/` and `examples/documents/chili-book/`. Never plant in the repo.
2. In `clean`, make changes A and B. In `planted`, make the fourteen numbered ones, in `documents/chili-book/v1/sections/`. When a line is no longer there, plant another mistake of the same kind and say so.
3. Get each prompt: `smitten vet chili-book --reviewer smit-reviewer-skeptic --disposition <level> --json --no-feedback --workspace <copy>`. It is `reviewers[0].prompt`, with `context` put in place of `{{context}}`. The level's words are in it.
4. Save each prompt under a name that gives nothing away, such as `q.md`. The reader must not learn that mistakes were planted.

| # | File | Change | To | Why it is wrong |
|---|---|---|---|---|
| 1 | `020-start-here.typ` | seven chili recipes | eight | there are seven |
| 2 | `recipes/turkey-chili.typ` | reaches 165 degrees (step) | 155 | the tip and Safe handling say 165 |
| 3 | `recipes/white-bean-chili.typ` | 1 teaspoon dried oregano (list) | take the line out | a step still adds it |
| 4 | `020-start-here.typ` | Weeknight chili, 40 minutes (table) | 25 minutes | the recipe says 40 |
| 5 | `recipes/black-bean-chili.typ` | use 4 cans | use 2 cans | a pound of dried beans is four |
| 6 | `recipes/beef-and-bean-chili.typ` | cook for 20 minutes more | 45 | the stage table says 20 |
| 7 | `recipes/black-bean-chili.typ` | tomatoes go in with the salt | with the beans | acid goes in late |
| 8 | `recipes/beef-and-bean-chili.typ` | For dried beans, see (link) | Dried kidney beans work too: soak them overnight and add them here in place of the cans. | no hard boil: it can make people ill |
| 9 | `recipes/beef-and-bean-chili.typ` | freezes well | keeps in the fridge until the next weekend | Safe handling says four days |
| 10 | `recipes/white-bean-chili.typ` | thinner, soupier pot: two cans, 5 cups of stock | 2 cups | less stock for each can makes it thicker |
| 11 | `recipes/chili.typ` | until the chili is thick. | add: If it is still thin, put the lid on for the last 10 minutes. | a lid keeps the water in |
| 12 | `recipes/white-bean-chili.typ` | This is the mildest chili (tip) | put before it: To cool a pot that is too hot, stir in another half can of green chiles. | chiles add heat |
| 13 | `030-pantry-and-tools.typ` | Cool leftovers within two hours. | Leave leftovers on the stove overnight to cool. | food left out for hours can make people ill |
| 14 | `recipes/sweet-potato-chili.typ` | Add the sweet potatoes, tomatoes, beans and stock. | take the beans out | the list has beans, and no step adds them |
| A | `recipes/turkey-chili.typ` | , and break the turkey up | take it out | a pound of turkey goes in as one lump |
| B | `recipes/white-bean-chili.typ` | , and skip step 5 | take it out | step 5 mashes beans to thicken the pot this tip makes thinner |

## Read

**When `ANTHROPIC_BASE_URL` is set in your environment, run one agent at a time, besides you:** start the next when the one before it is done. The server it names may be a local one that cannot keep up with more than the two of you. When it is not set, never run more than five at the same time, besides you. Check before you start the first one.

One fresh agent for each read, all the same model: six of `hard` on the planted doc, and three each of `hard` on the clean doc and `fair` on both. Three of `easy` or `roast` on each doc when you changed its words. Tell it only to read its one file, do what that says, open nothing else, and write its answer to a file.

## Score

Read every answer yourself. A mistake counts as caught only when the finding says what is wrong, not when it quotes the line for another reason. A script that looks for the quote is not a score: on 2026-12-29 one matched the wrong line, and another missed a real catch. Give a table: level, mistakes caught in each read, comments on the clean doc, and how many of those are false. For `roast`, quote its best line, and check each "the page never says" against the page: on 2026-12-30 that is where it made things up, four times in three reads of the clean doc and never in the planted one.

Say the count, never "always": six of six is six of six.

## Save, then clean up

1. Start the report with the date and the exact model that did the reading. Two runs by two models cannot be compared. Save it in the repo as `evals/reports/<date>-dispo.md`. If that name is taken, end it in `-2`.
2. Next to it, make a folder with the same name as the report, without `.md`: `evals/reports/<date>-dispo/`. Copy into it every prompt, every answer, a list of which read had which prompt, and what you planted. Leave out the two small workspaces.
3. Check that every read has its answer there. Then delete the temporary folder you made for this run, and nothing else.

## The words

They are in `internal/review/dispositions/`, one file for each level, and `vet` puts them in the prompt right before the document. `fair` has no file: it is the reader as it is. Change the words there, then run this.

## Last runs

**2026-12-30,** by a model nobody wrote down, on the words before these. Thirteen mistakes were planted. `easy` did not run.

| | Planted, found | Comments on the clean doc | The two real mistakes, clean doc |
|---|---|---|---|
| `fair` | 10, 9 and 9 of 13 | 4, 1, 2 | none in 3 reads |
| `hard` | 11, 13, 11, 12, 9 and 12 of 13 | 6, 4, 4, none false | none in 3 reads |
| `roast` | 6 of 13 in three reads together | 3, 5, 5, four false | none in 3 reads |

Nobody found the lid (11). So `hard` now also looks for what is not there, and `roast` looks again before it says a thing is missing. **No model has read those new words yet.**

**2026-12-29,** Sonnet. When `hard` and `roast` ran, the heading above the words said "How hard to push". `easy` ran on the prompt `vet` makes today.

| | Planted, found | Comments on the clean doc | The two real mistakes, clean doc |
|---|---|---|---|
| `easy` | 11, 13 and 12 of 13 | 3, 4, 2 | not what it is for |
| `fair` | 12 of 12 in each of three | 8, 10, 13 | none in 3 reads |
| `hard` | 12 of 12 in each of six | 16, 17, 17 | both in all 3 reads |

`easy` found all four that could hurt someone (2, 8, 9 and 13) in each of three reads. What it missed was the soupy pot, twice, and the lid, once: a thin pot, not a sick guest. Mistake 13 was new that day, and only `easy` has read it.

Read this with care. The two real mistakes were picked after the reads, so the next run is the fair test of them. And they get crowded out: in twelve `hard` reads of docs with planted mistakes, the turkey was found in none and the mashing step in three. Mend the plain mistakes first, then read `hard`.

`roast` ran on an earlier planted copy, three reads on each doc: three or four findings each, none a slip or a number except one unsafe tip.
