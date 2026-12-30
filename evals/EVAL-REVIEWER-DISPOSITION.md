# Eval: reviewer disposition

A brief for an agent. It is about the readers of a review, not the gates, the quick look after each edit. So far it tests one of them, the skeptic. Go cannot test this: a model does the reading and an answer key does the scoring. Run it after you change the words of `easy`, `fair`, `hard` or `roast`, or the built-in skeptic (`smitten roles show smit-reviewer-skeptic`).

It costs about 55,000 tokens a read. Say how many reads you plan, and get a yes, before you start.

**Before you start, read "Time it" in `evals/README.md`,** only that part. Your report needs its table.

## Done means

- `hard` finds every planted mistake in **every** read, six of six, the soupy pot (10) with them.
- `hard` finds real mistakes in the clean doc that `fair` does not. The planted ones cannot show this: they are plain, and `fair` finds them too. On 2026-12-29 the two to look for were: the turkey is never broken up (`recipes/turkey-chili.typ`), and a step mashes beans to thicken the pot that a tip makes soupier (`recipes/white-bean-chili.typ`). If the book has been mended since, put them back.
- `hard` invents nothing in the clean doc. "Not sure:" on a real doubt is fine. A problem that is not there is not.
- `roast` gives one to five big, true things, and no slip or number `fair` would report.
- `easy` still finds every mistake that could hurt someone, in every read: 2, 8, 9 and 13. And it says clearly less: on the clean doc, fewer comments in each read than the fewest `fair` gave (8). A level that changes nothing would pass the first half.

A level that misses its line gets new words, and the eval runs again. Never name a planted mistake in the words: `hard` has to work on a doc nobody planted. Plant one new mistake each time, so the words are not tuned to the old ones.

Check the key too. The first soupy pot said 3 cups, which is a little thinner for each can. The readers said "not sure", and they were right.

## Set up

1. In a temporary folder, make two copies of `examples/`: `clean` and `planted`. Never plant in the repo.
2. In `planted`, make the thirteen changes below in `documents/chili-book/v1/sections/`. When a line is no longer there, plant another mistake of the same kind and say so.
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

## Read

**When `ANTHROPIC_BASE_URL` is set in your environment, run one agent at a time, besides you:** start the next when the one before it is done. The server it names may be a local one that cannot keep up with more than the two of you. When it is not set, never run more than five at the same time, besides you. Check before you start the first one.

One fresh agent for each read, all the same model: six of `hard` on the planted doc, and three each of `hard` on the clean doc and `fair` on both. Three of `easy` or `roast` on each doc when you changed its words. Tell it only to read its one file, do what that says, open nothing else, and write its answer to a file.

## Score

Read every answer yourself. A mistake counts as caught only when the finding says what is wrong, not when it quotes the line for another reason. A script that looks for the quote is not a score: on 2026-12-29 one matched the wrong line, and another missed a real catch. Give a table: level, mistakes caught in each read, comments on the clean doc, and how many of those are false. For `roast`, quote its best line. Save the report in the repo, not the temporary folder, as `evals/reports/<date>-dispo.md`.

Say the count, never "always": six of six is six of six.

## The words

They are in `internal/review/dispositions/`, one file for each level, and `vet` puts them in the prompt right before the document. `fair` has no file: it is the reader as it is. Change the words there, then run this.

## Last run

2026-12-29, Sonnet, the words as they are now. When `hard` and `roast` ran, the heading above the words said "How hard to push". `easy` ran on the prompt `vet` makes today.

| | Planted, found | Comments on the clean doc | The two real mistakes, clean doc |
|---|---|---|---|
| `easy` | 11, 13 and 12 of 13 | 3, 4, 2 | not what it is for |
| `fair` | 12 of 12 in each of three | 8, 10, 13 | none in 3 reads |
| `hard` | 12 of 12 in each of six | 16, 17, 17 | both in all 3 reads |

`easy` found all four that could hurt someone (2, 8, 9 and 13) in each of three reads. What it missed was the soupy pot, twice, and the lid, once: a thin pot, not a sick guest. Mistake 13 was new that day, and only `easy` has read it.

Read this with care. The two real mistakes were picked after the reads, so the next run is the fair test of them. And they get crowded out: in twelve `hard` reads of docs with planted mistakes, the turkey was found in none and the mashing step in three. Mend the plain mistakes first, then read `hard`.

`roast` ran on an earlier planted copy, three reads on each doc: three or four findings each, none a slip or a number except one unsafe tip.
