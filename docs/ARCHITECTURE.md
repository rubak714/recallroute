# 🧩 Architecture

![Block diagram: the app, the server with its three steps, the models, and the way of one question](diagrams/how-it-works.svg)

## The parts

| Part | Job | File |
|---|---|---|
| App | shows cards, answers and the way they took. It decides nothing about models | [`app/lib`](../app/lib) |
| API | checks the token and the input, answers with JSON | [`internal/api`](../backend/internal/api) |
| Study | prompts, the difficulty rules and every check | [`internal/study`](../backend/internal/study) |
| Router | order of the models, timeouts, what comes after a failure | [`internal/router`](../backend/internal/router/router.go) |
| Providers | translate one request for each provider | [`internal/llm`](../backend/internal/llm) |
| Store | the only place with SQL. Every query takes the student | [`internal/store`](../backend/internal/store) |

## One question, step by step

```mermaid
sequenceDiagram
    participant A as App
    participant S as Server
    participant T1 as Small model
    participant T2 as Large model
    participant D as PostgreSQL
    A->>S: ask "Which enzyme fixes CO2?"
    S->>S: no "why" or "how", every word is in the notes: tier 1
    S->>T1: notes, question, JSON schema
    T1-->>S: answer with an invented quote
    S->>S: quote is not in the notes: rejected
    S->>T2: the same request
    T2-->>S: answer with a real quote
    S->>D: two rows: rejected, ok
    S-->>A: answer, quote, and the way it took
```

## Where a request starts

| Request | Start | Because |
|---|---|---|
| A question that asks for one fact | tier 1 | a small model can copy it |
| "Why", "how", "compare", "explain", or more than 20 words | tier 2 | it needs a conclusion |
| A question with a longer word that is not in the notes | tier 2 | the answer is probably missing, and small models invent one |
| Cards | tier 2 | the small model wrote usable cards too rarely |

## How the router orders the models

1. Models of the needed tier or higher come first, sorted by one number: the price of a typical request plus the
   usual waiting time, where one second is worth 0.02 cents.
2. Smaller models come after them, for the case that every better model is down.
3. A model with three errors in a row goes to the end for 30 seconds.

The waiting time starts as a guess from the models file. After that it is a moving average of real calls, kept
separately for questions and cards.

## What is checked

| Check | Cards | Answers |
|---|---|---|
| The reply is valid JSON | ✅ | ✅ |
| Every sentence of the quote is really in the notes. Line breaks, bullets and capital letters do not matter | ✅ | ✅ |
| At least half of the longer words of the answer are in the quote | ✅ | ✅ |
| The answer adds something to the question | | ✅ |
| Every number in the answer is in the notes or in the question | | ✅ |
| The question does not contain its own answer | ✅ | |
| Three wrong options, all different from the right one | ✅ | |
| "Not in the notes" counts only when the last model in line says it | | ✅ |

These checks prove that the quote is real. They do not prove that the answer follows from it.

## The API

All routes except the first two need `Authorization: Bearer <token>`.

| Route | What it does |
|---|---|
| `GET /healthz` | asks the database if it is there |
| `POST /v1/users` | makes an anonymous student and returns the token once |
| `GET`, `POST /v1/notes` | list, add |
| `GET`, `DELETE /v1/notes/{id}` | notes with their cards, delete both |
| `POST /v1/notes/{id}/cards` | make cards |
| `POST /v1/notes/{id}/ask` | ask a question |
| `GET /v1/reviews` | the cards that are due, with the next date for each button |
| `POST /v1/cards/{id}/review` | save `again`, `hard`, `good` or `easy` |
| `GET /v1/routes` | which models did the work |

The tables are in [`schema.sql`](../backend/internal/store/schema.sql).
