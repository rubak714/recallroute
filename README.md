# 🧠 RecallRoute

**Can a small, cheap model do the homework, if a program checks every answer?** Paste your notes, get flashcards, a
quiz and answers with proof, and see which model did the work and why.

[![CI](https://github.com/rubak714/recallroute/actions/workflows/ci.yml/badge.svg)](https://github.com/rubak714/recallroute/actions/workflows/ci.yml)
![Go 1.27](https://img.shields.io/badge/go-1.27-00ADD8?logo=go&logoColor=white)
![Flutter 3.50](https://img.shields.io/badge/flutter-3.50-02569B?logo=flutter&logoColor=white)
![Riverpod 3](https://img.shields.io/badge/riverpod-3-6D28D9)
![PostgreSQL 17](https://img.shields.io/badge/postgresql-17-4169E1?logo=postgresql&logoColor=white)
![Ollama](https://img.shields.io/badge/ollama-local%20models-111827?logo=ollama&logoColor=white)
![Docker Compose](https://img.shields.io/badge/docker-compose-2496ED?logo=docker&logoColor=white)
![Runs without a paid key](https://img.shields.io/badge/paid%20key-not%20needed-0aac23)
[![License: MIT](https://img.shields.io/badge/license-MIT-0F766E)](LICENSE)

![Four screens of the app: an answer from the small model, an answer from the large model, a quiz question, and the list of models that did the work](docs/screenshots/overview.png)

> [!IMPORTANT]
> **This is a fictional case.** No student, school or company was involved. An AI assistant wrote the code, and I say
> [exactly which parts are mine](docs/AI_ASSISTANCE.md).

⏱️ **In a hurry?** Look at the [results](#-results), the [debug log](docs/04-debug-log.md) and the
[router](backend/internal/router/router.go).

| 🔎 Understand | 🛠️ Use | ✅ Check |
|---|---|---|
| [The problem](#-the-problem) | [Start it](#-start-it) | [Results](#-results) |
| [How it works](#-how-it-works) | [What you can do](#-what-you-can-do) | [Tests](#-tests) |
| [Decisions](#-decisions-and-their-price) | [Your own models](#-your-own-models) | [What went wrong](#-what-went-wrong-on-the-way) |
| [Who made this](#-who-made-this) | [Security](#-security) | [Limits](#-limits-and-next-steps) |

## 🧭 The problem

A flashcard makes a promise: this is what your notes say. A language model can break it with a sentence that only
sounds right, and the student learns the mistake.

- A **large model** makes fewer mistakes, but it is slower and costs more.
- A **small model** is quick, but it gives up early or invents something.
- When a **provider is down**, the student still has an exam tomorrow.

**Goals:** nothing reaches the student before it passed a check, easy work goes to the small model, and a broken model
does not stop the app.

**Not a goal:** the newest or cleverest model. The app should show what a fair division of work looks like.

## ✨ What you can do

| Ask your notes | Learn with cards | See who did the work |
|---|---|---|
| <img src="docs/screenshots/answer.png" alt="An answer with the sentence from the notes and the way it took" width="260"> | <img src="docs/screenshots/review.png" alt="A flashcard with its proof and four buttons with the next date" width="260"> | <img src="docs/screenshots/routes.png" alt="Accepted and rejected replies for each model, and the last requests" width="260"> |
| The proof stands under every answer | Four buttons decide when the card comes back | Here the small model was rejected once, and the large one took over |

The pictures show real replies from two free models on a computer without a graphics card. Three cards took 102 seconds.

Every card and every answer shows the sentence from your notes that it is built on. The dates come from
[FSRS](https://github.com/open-spaced-repetition/go-fsrs), a published method for spaced repetition.

## 🧩 How it works

![Block diagram: the Flutter app, the Go server that guesses, routes and checks, the models, and the way of one question](docs/diagrams/how-it-works.svg)

| What happens | What the router does |
|---|---|
| The question asks for one fact | starts at a small model |
| It asks for a reason, or uses a word that is not in the notes | starts at a large model |
| A model is down or too slow | tries the **next** model |
| The reply fails a check | goes **up** to a larger model, never sideways |
| A model fails three times in a row | puts it at the end of the line for 30 seconds |
| No reply passes | says so, and shows nothing invented |

Among models of the same size, price and measured waiting time decide. Every check and every route of the API:
[architecture](docs/ARCHITECTURE.md)

## 🚀 Start it

You need [Docker](https://docs.docker.com/get-started/get-docker/). No key and no model are needed.

```bash
git clone https://github.com/rubak714/recallroute.git
cd recallroute
docker compose up --build
```

Open <http://localhost:8080>. The first start takes some minutes. This is the **demo mode**: simple rules play the role
of the models, so you can click through everything. The rules cannot think, so for real answers use a real model.

## 🤖 Your own models

| I want | Do this |
|---|---|
| free models on my own computer | install [Ollama](https://ollama.com), then `ollama pull llama3.2:1b` and `ollama pull qwen3:4b-instruct` |
| paid models | put one or more keys into `.env`, and set `MODELS_FILE=models/hosted.json` |

Copy [`.env.example`](.env.example) to `.env` for either way, and start again. Every key that is set joins the router.
On Linux, Ollama must also listen for containers: start it with `OLLAMA_HOST=0.0.0.0`, and only in a network you
trust.

> [!WARNING]
> **The paid models have never been called.** There were no keys while building, so their clients were tested only against a
> fake server. Names and prices are from December 2026.

<details>
<summary>⚙️ Run it without Docker, and all settings</summary>

You need Go 1.27, Flutter 3.50 and PostgreSQL.

```bash
cd app && flutter build web && cd ../backend
export DATABASE_URL=postgres://user:password@localhost:5432/recallroute
export OLLAMA_URL=http://localhost:11434
MODELS_FILE=models/local.json go run .
```

| Variable | Default | What it does |
|---|---|---|
| `DATABASE_URL` | none | the PostgreSQL database |
| `MODELS_FILE` | `models/demo.json` | which models the router may use |
| `OLLAMA_URL` | none | where Ollama runs, for `models/local.json` |
| `WEB_DIR` | `../app/build/web` | the built app |
| `ADDR` | `127.0.0.1:8080` | where the server listens |

</details>

## 📊 Results

**With these two free models, the router is not worth it.** It showed no wrong answer, but the large model alone did
not either, and the router refused four right answers.

![Bar chart: small model 20 right and 12 wrong, large model 32 right, router 28 right and 4 without an answer](docs/diagrams/answers.svg)

| 32 new questions | Right | Wrong answer shown | No answer | Typical wait | Slowest 5 % |
|---|---|---|---|---|---|
| Small model alone | 20 | 12 | 0 | 2.8 s | over 4.7 s |
| Large model alone | **32** | **0** | 0 | 8.0 s | over 11.8 s |
| Router with checks | 28 | **0** | 4 | 7.5 s | over 14.2 s |

- The small model could finish only 6 of the 32 questions. Seven times the large one had to repeat its work, and that ate
  up the time saved.
- The checks alone would have stopped 10 of the 12 wrong answers of the small model, but also 8 of its 20 right ones.
- A router could still pay off when the large model costs money. That was **not** measured.

The questions were written before the rules were fixed, and nothing was changed after this run. **The small print:** one
run, `llama3.2:1b` and `qwen3:4b-instruct`, 4 processor cores, and the same AI wrote the questions and the rules.
Everything else is in the [evaluation](docs/05-evaluation.md).

## ✅ Tests

| Level | What it checks | Command |
|---|---|---|
| Server | routing, every check, providers against a fake server, a real database, students cannot see each other, links in the documents | `go test ./...` in `backend` |
| App | screens and words | `flutter test` in `app` |
| Whole system | a real browser walks from the first note to the review | `npm test` in `e2e` |
| Models | right, wrong and missing answers, with every single answer saved | `go run ./cmd/routebench` in `backend` |

GitHub runs the first three on every push. It also builds the containers, and checks that the notes are still there
after a restart. The database tests need `TEST_DATABASE_URL`, and are skipped without it.

## 🐞 What went wrong on the way

| Defect | How it was found | What changed |
|---|---|---|
| The small model knew the answer, and the app threw it away | reading the saved replies | the model writes its proof first |
| After that, it invented answers | the measurement | the answer must come from its quote |
| The student waited 25 seconds for cards that nobody could use | the measurement | cards start at the large model |
| A moving progress bar made the model three times slower | taking these pictures | the app only counts the seconds |
| The answer key accepted swapped answers | reading "right" answers | stricter key, before the final questions were used |

All eight, with causes: [debug log](docs/04-debug-log.md)

## 🧠 Decisions and their price

| Decision | Why | The price |
|---|---|---|
| Word rules guess how hard a question is | no waiting, and the student can see the reason | some guesses are wrong |
| Check the quote, not the meaning | exact and repeatable | a true quote can stand next to a wrong conclusion |
| An error moves sideways, a bad answer moves up | a timeout says nothing about ability | a second small model never gets a chance |
| No answer word by word | it must be checked first | the student looks at a counter |

All of them, with the alternatives: [decisions](docs/02-decisions.md)

## 🔒 Security

Every query belongs to one student, the database holds only a hash of each token, and the log never contains text from
notes. There is **no login and no spending limit**, so do not put it on the internet with paid keys:
[security notes](SECURITY.md)

## 🚧 Limits and next steps

- The measurement is small, and the same AI wrote the rules, the questions and the answer key.
- The app was tested only as a web app. Flutter could also build it for phones, but nobody has tried.
- It runs on one computer. There is no cloud setup, no data warehouse and no model of my own.
- **Next:** questions that I write about my own notes, and the study streak that
  [I want to write myself](docs/03-my-contribution.md).

<details>
<summary>📁 Folders in this repository</summary>

```
app/                 the Flutter app
backend/             the Go server
  internal/study     prompts, difficulty, checks
  internal/router    which model comes first, and what comes after a failure
  internal/llm       one client for each kind of provider
  cmd/routebench     the measurement
  eval/              questions, expected answers, and every saved answer
e2e/                 the walk through the app in a real browser
docs/                problem, decisions, debug log, evaluation, my contribution
```

</details>

<details>
<summary>📖 Sources</summary>

- [FSRS](https://github.com/open-spaced-repetition/free-spaced-repetition-scheduler) and its [Go library](https://github.com/open-spaced-repetition/go-fsrs)
- [Flutter](https://docs.flutter.dev), [Riverpod](https://riverpod.dev), [pgx](https://github.com/jackc/pgx)
- [Ollama](https://docs.ollama.com), [Llama 3.2](https://huggingface.co/meta-llama/Llama-3.2-1B-Instruct) and [Qwen3](https://github.com/QwenLM/Qwen3)
- [andrej-karpathy-skills](https://github.com/multica-ai/andrej-karpathy-skills), the coding guidelines in [CLAUDE.md](CLAUDE.md)

</details>

[MIT License](LICENSE)

## 🙋 Who made this

I am Rubaiya, a Master's graduate in IT, based in Germany, and I like machine learning and IT infrastructure. I asked
for a project that fits an engineering role in an AI startup, chose the coding guidelines and the structure of this
record. **Claude, an AI assistant, proposed the topic, and designed and wrote the code, the tests and the first version
of the documents.** It also ran the measurements and took the pictures.

What I have reviewed so far is in [AI assistance](docs/AI_ASSISTANCE.md). My own runs, my own function and my own test
questions belong on [my page](docs/03-my-contribution.md), and only I may fill it in.
