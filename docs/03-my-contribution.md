# ✍️ 3. My contribution

This page belongs to me, Rubaiya. Claude prepared the empty form, and no AI assistant may fill it in. A line gets a
date only after I have done it.

## My steps

| My step | How | Done |
|---|---|---|
| Run it on my own computer | `docker compose up --build` | open |
| Write 10 test questions about my own notes, before asking any model | a file like [`dev.json`](../backend/eval/dev.json) | open |
| Write one function and two tests myself | below | open |
| Write one decision in my own words | [decisions](02-decisions.md) | open |
| Change one rule and explain what happened | for example a new word in [`difficulty.go`](../backend/internal/study/difficulty.go) | open |
| Record a two-minute walk through the app and one test | | open |

## My function: the study streak

The app does not have this yet, and nobody has written it for me.

**The task:** a student has reviewed cards on some days. How many days in a row is that, up to today?

```go
// Streak counts the days in a row with at least one review, ending today.
func Streak(reviewDays []time.Time, today time.Time) int
```

It goes into `backend/internal/study/streak.go`, and the tests into `streak_test.go` next to it.

**Two tests to start with**

1. Reviews today, yesterday and the day before: 3.
2. Reviews today and three days ago: 1.

**Questions to decide before writing code**

- Is the streak over in the morning, before the student has studied today?
- What should two reviews on the same day count?
- Does the order of the list matter?

Run it with `go test ./internal/study -run Streak`.

## Card for my own notes

```text
Date and milestone:
What I understood before I started:
My decision and why (alternative considered):
Function and test I wrote myself:
AI tools used and what they helped with:
Command I ran:
Expected and observed output:
What failed or surprised me:
What I changed and why:
Link to the commit, CI run or screenshot:
What I can now explain without AI:
What I still need to learn:
```
