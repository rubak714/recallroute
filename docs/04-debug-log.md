# 🐞 4. Debug log

Real defects from this project. Claude found and fixed them. The answers of every measured run are
[saved](../backend/eval), so most of this can be checked.

## 1. The small model knew the answer, and the app threw it away

| | |
|---|---|
| **Seen** | The small model alone gave no answer to 24 of 48 questions. The router was no faster than the large model alone |
| **First idea** | The small model is simply too weak |
| **What the saved replies showed** | The right answer, and next to it `"found": false` |
| **Cause** | A model writes the fields in the order of the JSON schema. Go sorts the keys of a map, so the order was *answer, found, quote*: the model had to say whether it had found a proof before it had looked for one |
| **Fix** | The schema is written by hand: *quote, answer, found*. A test guards the order |

## 2. After the fix, it answered everything

| | |
|---|---|
| **Seen** | No more missing answers, but 19 wrong ones out of 48. "Why are some leaves red in autumn?" got an answer about closed stomata |
| **Cause** | A real quote was enough to pass. Nobody checked that the answer had anything to do with it |
| **Fix** | What the answer adds to the question must come from the quote. A question with a word that the notes never use goes straight to a larger model |
| **Price** | More questions start at the large model, so the router saves less |

## 3. Waiting for cards that nobody could use

| | |
|---|---|
| **Seen** | The small model needed about 25 seconds for a set of cards, and then almost every set was rejected |
| **Fix** | Cards start at the larger model |
| **Lesson** | A cheap first try is only cheap when it works often enough |

## 4. An honest quote was called invented

| | |
|---|---|
| **Seen** | The large model compared two things and quoted two sentences. Both were real, and the check said "not in the notes" |
| **Cause** | The check looked for the whole quote in one piece |
| **Fix** | Each sentence is looked up on its own. One invented sentence still fails |

## 5. The answer key was too kind

| | |
|---|---|
| **Seen** | An answer that swapped price floor and price ceiling was counted as right |
| **Cause** | The key only looked for the words "shortage" and "surplus", in any order |
| **Fix** | Stricter patterns in both question files. That was before the final questions were asked for the first time. The numbers of the first run were counted with the old key at the time |

## 6. The browser test lost its typing

| | |
|---|---|
| **Seen** | The walk through the app failed now and then, with half of a note missing |
| **Cause** | Flutter was still moving the focus to the next field while the test was already typing |
| **Fix** | The test waits until the field has the focus, and reads the text back. Then 6 of 6 runs passed |
| **Not fixed** | A person who types that fast could lose letters too. Nobody has seen it by hand |

## 7. A container image that does not exist

| | |
|---|---|
| **Seen** | The Docker build stopped with "not found" |
| **Cause** | Claude had assumed a ready image for this Flutter version |
| **Fix** | The build fetches this exact Flutter version itself. GitHub builds and starts it on every push |

## 8. The progress bar slowed the model down

| | |
|---|---|
| **Seen** | While the pictures for the README were taken, cards for five short lines were not ready after four minutes. In the measurement a set took one to two and a half |
| **What the log of Ollama showed** | 2.3 pieces of text per second instead of about 6.5 |
| **Cause** | The browser had no graphics card and drew the moving progress bar with the processor. The model needed the same processor |
| **Fix** | No moving bar. The app only counts the seconds. The same cards were then ready after 102 seconds |
| **Limit** | On a computer with a graphics card, the difference should be much smaller. That was not measured |

## My own entries

*Open. The first thing that surprises me when I run it myself goes here.*
