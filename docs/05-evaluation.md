# 📊 5. Evaluation

**Short answer: with these two free models, the router is not worth it.** It showed no wrong answer, but neither did
the large model alone. It was hardly faster, and it refused four answers that were right.

![Bar chart: small model 20 right and 12 wrong, large model 32 right, router 28 right and 4 without an answer](diagrams/answers.svg)

## The final measurement

Four notes that were never used while building, with 32 questions. Eight of them have no answer in the notes, and the
right reaction is to say so. Each way ran once, on 26 December 2026.

| | Right | Wrong answer shown | No answer | Typical wait | Slowest 5 % | Cards that passed |
| --- | --- | --- | --- | --- | --- | --- |
| Small model alone, no checks | 20 of 32 | 12 | 0 | 2.8 s | over 4.7 s | 4 of 17 |
| Large model alone, no checks | 32 of 32 | 0 | 0 | 8.0 s | over 11.8 s | 16 of 17 |
| **Router with checks** | 28 of 32 | 0 | 4 | 7.5 s | over 14.2 s | 16 of 17 |

Small is `llama3.2:1b`, large is `qwen3:4b-instruct`, both in Ollama on 4 processor cores without a graphics card. The
column for cards counts what passed the checks. Nobody has judged how good the cards are.

| Target, written down before | Result |
|---|---|
| Not more wrong answers than the large model alone | reached, both have none |
| Shorter typical wait than the large model alone | half a second shorter. All 32 questions together took 243 s instead of 249 s |

## Why the router saves so little

| What happened to the 32 questions | How many | Compared with the large model alone |
|---|---|---|
| The small model answered and passed | 6 | 1.6 to 3.1 s instead of 6.6 to 11.8 s |
| The small model tried, and the large one had to do it again | 7 | 1.3 to 5.2 s **longer** |
| Went straight to the large model | 19 | the same |

The time saved is eaten up by the second tries.

## Why it refused four right answers

The large model gave the right answer, but its proof was not good enough: twice it changed words inside the quote, once
it quoted the wrong sentence, and once the quote covered only half of a comparison. Three of the four are in German.
The check did what it was built for. For the student it is still a question without an answer.

## What the checks are good for

Without a larger model behind it, the check would have stopped **10 of the 12** wrong answers of the small model. It
would also have refused 8 of its 20 right ones, mostly because the quote did not prove them. Two
slipped through. One of them, "Why is the sea salty?" with the reply "Because most of the water on Earth is salt
water", shows the limit: a real quote with shared words is enough.

## Reading the answers by hand

The program that counts "right" only looks for patterns. Claude read all 96 answers afterwards and would count two
differently:

- **Too kind:** the large model wrote "Im Bundestag sind die Bürger direkt gewählt", which would mean that the citizens
  are elected. The router refused its answer to this question.
- **Too strict:** the small model compared surface runoff and groundwater well enough, but did not mention the rivers.

The numbers above are left as the program counted them.

## Before and after, on the practice questions

These 48 questions were used to find and fix defects, so they prove nothing about new ones.

| 48 questions | Right | Wrong answer shown | No answer | Typical wait |
|---|---|---|---|---|
| Small model alone, before | 22 | 2 | 24 | 2.0 s |
| Small model alone, after | 25 | 23 | 0 | 2.4 s |
| Large model alone, before | 48 | 0 | 0 | 6.8 s |
| Router, before | 47 | 0 | 1 | 7.4 s |
| Router, after | 46 | 2 | 0 | 6.5 s |

The large model was not measured again after the fixes. The answers from
[before](../backend/eval/dev-results-before.json) are counted here with the stricter answer key, so one number differs
from the verdict saved in that file. The answers from [after](../backend/eval/dev-results-after.json) are saved as well.

## What I would do with this

- With these two models on a computer like this one: **use the large model for everything**, and keep the checks as a
  warning next to the answer.
- The router could pay off when the large model costs money, or when the small one is better. Neither was measured.
- Nothing was changed after the final measurement. The next change needs new questions, because these are used up.

## How far to trust this

- 32 questions and one run are few. One question is three percent.
- The same AI wrote the notes, the questions, the answer key and the rules.
- No paid model was called, and no student has used the app.

## Run it yourself

```bash
cd backend
export OLLAMA_URL=http://localhost:11434
go run ./cmd/routebench -questions eval/holdout.json -save eval/my-results.json
```

This takes about 25 minutes. The questions are in [`holdout.json`](../backend/eval/holdout.json), and every answer is in
[`holdout-results.json`](../backend/eval/holdout-results.json).
