# 🧠 RecallRoute

**A study app that shows its proof.** Paste your notes. You get flashcards, a quiz and answers, and under each one
stands the sentence from your notes that proves it.

[![CI](https://github.com/rubak714/recallroute/actions/workflows/ci.yml/badge.svg)](https://github.com/rubak714/recallroute/actions/workflows/ci.yml)
![Go 1.27](docs/badges/go.svg)
![Flutter 3.50](docs/badges/flutter.svg)
![Riverpod 3](docs/badges/riverpod.svg)
![PostgreSQL 17](docs/badges/postgresql.svg)
![Ollama, free local models](docs/badges/ollama.svg)
![Docker](docs/badges/docker.svg)
![No paid key needed](docs/badges/paid-key.svg)
[![MIT license](docs/badges/license.svg)](LICENSE)

![Four screens of the app: an answer from the small model, an answer from the large model, a quiz question, and the list of models that did the work](docs/screenshots/overview.png)

> [!IMPORTANT]
> **This is a practice project.** No student, school or company has used it. An AI assistant wrote the code, and
> [this page](docs/AI_ASSISTANCE.md) says exactly which parts are mine.

**Jump to:** [Problem](#-the-real-problem-and-who-it-helps) · [For a 10-year-old](#-how-i-would-explain-it-to-a-10-year-old) ·
[The app](#-what-it-does) · [How it works](#-how-it-works) · [Results](#-results-with-limits) ·
[Tools](#-tools-i-used-and-why-each-one) · [Try it](#-try-it-yourself) · [Who did what](#-who-did-what)

## 🧭 The real problem, and who it helps

AI can write flashcards in seconds. But sometimes it makes things up, and it sounds just as sure as when it is right.
A student then learns a mistake for the exam.

Here is who has this problem, and what the project does about it.

<table>
<tr><th width="180" align="left">Who</th><th width="330" align="left">The problem</th><th width="330" align="left">What RecallRoute does</th></tr>
<tr><td><b>Students</b></td><td>They cannot see which AI answer is wrong.</td><td>It shows the sentence from the notes under every answer. No proof, no answer.</td></tr>
<tr><td><b>Study app companies</b></td><td>A strong AI model costs more for every question. A weak one makes more mistakes.</td><td>It gives easy work to a small model and hard work to a large one, and writes down how well that went.</td></tr>
<tr><td><b>Teams with many documents</b></td><td>The same worry: is this answer really in our documents?</td><td>The same check could help there. This is an idea. I have not tested it.</td></tr>
</table>

**The business value in one sentence:** a company can test with its own questions whether a cheaper AI model is good
enough, *before* customers see wrong answers. In my own test the answer was no, and finding that out early is worth
something too.

## 🧒 How I would explain it to a 10-year-old

You have two helpers for your homework.

One helper is **fast**, but sometimes he guesses. The other helper is **slow**, but she is careful.

You ask a question. The fast helper answers first. Then I say: "Show me where it says that in your notebook."

- He finds the sentence? Great, you get the answer.
- He can't find it? Then the careful helper tries.
- She can't find it either? Then I say: "I don't know." I never make something up.

![Four pictures: you ask, the fast helper answers, the checker looks in your notebook, you get the answer with its proof](docs/diagrams/two-helpers.svg)

**Did it work?** Only a bit. The fast helper was wrong so often that it was better to ask the careful one right away. I
know that because I counted.

## ✨ What it does

Three things you can do in the app. The pictures show real answers from two free AI models on a normal computer.

<table>
<tr><th width="280" align="left">Ask your notes</th><th width="280" align="left">Learn with cards</th><th width="280" align="left">See who did the work</th></tr>
<tr><td><img src="docs/screenshots/answer.png" alt="An answer with the sentence from the notes and the way it took" width="230"></td><td><img src="docs/screenshots/review.png" alt="A flashcard with its proof and four buttons with the next date" width="230"></td><td><img src="docs/screenshots/routes.png" alt="Accepted and rejected replies for each model, and the last requests" width="230"></td></tr>
<tr><td>The answer comes with its proof.</td><td>You say how well you knew it. The app picks the next day to ask you again.</td><td>Here the small model was turned down once, and the large one took over.</td></tr>
</table>

There is also a quiz with four choices for each card. Making three cards took 102 seconds on a computer without a
graphics card, so this is not fast.

## 🧩 How it works

A question goes through three steps: guess how hard it is, pick a model, check the answer.

![Block diagram: the Flutter app, the Go server that guesses, routes and checks, the models, and the way of one question](docs/diagrams/how-it-works.svg)

This is what happens in each case.

<table>
<tr><th width="180" align="left">What happens</th><th width="330" align="left">What the app does</th><th width="330" align="left">Why</th></tr>
<tr><td><b>An easy question</b></td><td>It asks a small model first.</td><td>"Who", "when" and "where" often need only one fact.</td></tr>
<tr><td><b>A hard question</b></td><td>It asks a large model at once.</td><td>"Why" and "how" need more thinking.</td></tr>
<tr><td><b>A model is down</b></td><td>It tries the next model.</td><td>The student still has an exam tomorrow.</td></tr>
<tr><td><b>An answer fails the check</b></td><td>It asks a larger model.</td><td>A model of the same size would often fail too.</td></tr>
<tr><td><b>No answer passes</b></td><td>It says so.</td><td>No answer is better than an invented one.</td></tr>
</table>

More detail: [architecture](docs/ARCHITECTURE.md) and [why I did it this way](docs/02-decisions.md).

## 📊 Results, with limits

**With these two free models, choosing between them was not worth it.** The large model alone was better, and almost as
fast.

![Bar chart: small model 20 right and 12 wrong, large model 32 right, router 28 right and 4 without an answer](docs/diagrams/answers.svg)

I counted what a student would have seen for 32 new questions.

<table>
<tr><th width="180" align="left">Who answers</th><th width="165" align="left">Right</th><th width="165" align="left">Wrong</th><th width="165" align="left">No answer</th><th width="165" align="left">Typical wait</th></tr>
<tr><td><b>Small model alone</b></td><td>20</td><td>12</td><td>0</td><td>2.8 seconds</td></tr>
<tr><td><b>Large model alone</b></td><td>32</td><td>0</td><td>0</td><td>8.0 seconds</td></tr>
<tr><td><b>RecallRoute</b></td><td>28</td><td>0</td><td>4</td><td>7.5 seconds</td></tr>
</table>

**In easy words:** the check did its job, because no wrong answer came through. But it was too strict four times, and the
small model needed help so often that hardly any time was saved.

**How far you can trust this:** it is one test with 32 questions on one computer, and the same AI wrote the questions and
the rules. If the large model costs money, the result could be different. I have not measured that. Every single answer
is saved, and the [evaluation](docs/05-evaluation.md) explains the rest.

## 🧰 Tools I used, and why each one

Every tool has one job.

<table>
<tr><th width="180" align="left">Tool</th><th width="330" align="left">Its job here</th><th width="330" align="left">Why this one</th></tr>
<tr><td><b><a href="https://docs.flutter.dev">Flutter</a></b></td><td>Draws the app.</td><td>One code for the web and for phones. I tested only the web.</td></tr>
<tr><td><b><a href="https://riverpod.dev">Riverpod</a></b></td><td>Keeps all screens up to date.</td><td>A screen changes by itself when its data changes.</td></tr>
<tr><td><b><a href="https://go.dev">Go</a></b></td><td>Runs the server.</td><td>It is quick, and it handles many waiting requests well.</td></tr>
<tr><td><b><a href="https://www.postgresql.org">PostgreSQL</a></b></td><td>Stores notes, cards and answers.</td><td>The data is still there after a restart.</td></tr>
<tr><td><b><a href="https://ollama.com">Ollama</a></b></td><td>Runs free AI models.</td><td>No key, no bill, and the notes stay on the computer.</td></tr>
<tr><td><b><a href="https://github.com/open-spaced-repetition/go-fsrs">FSRS</a></b></td><td>Picks the next day for a card.</td><td>A published method, so nobody had to invent one.</td></tr>
<tr><td><b><a href="https://docs.docker.com">Docker</a></b></td><td>Starts everything together.</td><td>One command instead of a long list.</td></tr>
<tr><td><b><a href="https://playwright.dev">Playwright</a></b></td><td>Clicks through the app like a person.</td><td>It finds mistakes that small tests miss.</td></tr>
</table>

## 🚀 Try it yourself

You need [Docker](https://docs.docker.com/get-started/get-docker/). You do not need a key or an AI model.

```bash
git clone https://github.com/rubak714/recallroute.git
cd recallroute
docker compose up --build
```

Open <http://localhost:8080>. The first start takes some minutes. You are now in **demo mode**: simple rules play the AI,
so you can click through everything. They cannot think.

For real answers, copy [`.env.example`](.env.example) to `.env`, choose one of these, and start again.

<table>
<tr><th width="180" align="left">I want</th><th width="330" align="left">What to do</th><th width="330" align="left">Good to know</th></tr>
<tr><td><b>Free models</b></td><td>Install Ollama, then run <code>ollama pull llama3.2:1b</code> and <code>ollama pull qwen3:4b-instruct</code></td><td>On Linux, start Ollama with <code>OLLAMA_HOST=0.0.0.0</code>, and only in a network you trust.</td></tr>
<tr><td><b>Paid models</b></td><td>Put a key into <code>.env</code> and set <code>MODELS_FILE=models/hosted.json</code></td><td><b>Never tried with a real key.</b> Tested only against a fake server. Your notes go to that company.</td></tr>
</table>

<details>
<summary>⚙️ Start it without Docker</summary>

You need Go 1.27, Flutter 3.50 and PostgreSQL.

```bash
cd app && flutter build web && cd ../backend
export DATABASE_URL=postgres://user:password@localhost:5432/recallroute
export OLLAMA_URL=http://localhost:11434
MODELS_FILE=models/local.json go run .
```

<table>
<tr><th width="180" align="left">Setting</th><th width="330" align="left">What it does</th><th width="330" align="left">If you leave it out</th></tr>
<tr><td><code>DATABASE_URL</code></td><td>Where the database is</td><td>the server does not start</td></tr>
<tr><td><code>MODELS_FILE</code></td><td>Which models may answer</td><td><code>models/demo.json</code></td></tr>
<tr><td><code>OLLAMA_URL</code></td><td>Where Ollama runs</td><td>needed only for <code>models/local.json</code></td></tr>
<tr><td><code>WEB_DIR</code></td><td>Where the built app is</td><td><code>../app/build/web</code></td></tr>
<tr><td><code>ADDR</code></td><td>Where the server listens</td><td><code>127.0.0.1:8080</code></td></tr>
</table>

</details>

<details>
<summary>✅ Run the tests</summary>

GitHub runs the first three on every push. It also checks that the notes are still there after a restart.

<table>
<tr><th width="180" align="left">Test</th><th width="330" align="left">What it checks</th><th width="330" align="left">Command</th></tr>
<tr><td><b>Server</b></td><td>The checks, the choice of model, and that students cannot see each other's notes</td><td><code>go test ./...</code> in <code>backend</code></td></tr>
<tr><td><b>App</b></td><td>Screens and words</td><td><code>flutter test</code> in <code>app</code></td></tr>
<tr><td><b>Whole app</b></td><td>A real browser goes from the first note to the last card</td><td><code>npm test</code> in <code>e2e</code></td></tr>
<tr><td><b>AI models</b></td><td>Right, wrong and missing answers</td><td><code>go run ./cmd/routebench</code> in <code>backend</code></td></tr>
</table>

The database tests need `TEST_DATABASE_URL`. Without it they are skipped.

</details>

## 🌱 What went wrong, and my proof

These mistakes taught the most. All eight are in the [debug log](docs/04-debug-log.md).

<table>
<tr><th width="180" align="left">What went wrong</th><th width="330" align="left">Why</th><th width="330" align="left">What changed</th></tr>
<tr><td><b>Right answers were thrown away</b></td><td>The model had to say "I found proof" before it had looked for it.</td><td>Now it writes the proof first.</td></tr>
<tr><td><b>Then it made things up</b></td><td>A real sentence was enough, even if it did not fit the answer.</td><td>Now the answer must match its sentence.</td></tr>
<tr><td><b>The app slowed the AI down</b></td><td>A moving progress bar used the same processor as the model.</td><td>Now the app only counts the seconds.</td></tr>
<tr><td><b>The test was too kind</b></td><td>It counted an answer with two swapped words as right.</td><td>The rules became stricter before the final test.</td></tr>
</table>

**My proof.** This part is mine, and I have not done it yet. No AI may fill it in.

<table>
<tr><th width="180" align="left">My step</th><th width="330" align="left">What I will show</th><th width="330" align="left">Done</th></tr>
<tr><td><b>Run it on my computer</b></td><td>a screenshot of my own notes</td><td>open</td></tr>
<tr><td><b>Ask my own questions</b></td><td>ten questions, and what came out</td><td>open</td></tr>
<tr><td><b>Write my own function</b></td><td>the study streak with two tests</td><td>open</td></tr>
</table>

The steps are explained on [my page](docs/03-my-contribution.md).

## 🚧 What is left

These are the limits I know about.

<table>
<tr><th width="180" align="left">Limit</th><th width="330" align="left">What it means</th><th width="330" align="left">What could come next</th></tr>
<tr><td><b>A small test</b></td><td>32 questions can be luck.</td><td>New questions that I write about my own notes</td></tr>
<tr><td><b>Paid models</b></td><td>Nobody knows yet if choosing a model saves money.</td><td>The same test with a real key</td></tr>
<tr><td><b>No login</b></td><td>Do not put it on the internet. Anyone could use your paid key.</td><td>A login and a limit for each student</td></tr>
<tr><td><b>Only on the web</b></td><td>The phone app has never been built.</td><td>A build for Android</td></tr>
</table>

More about safety: [security notes](SECURITY.md)

## 🙋 Who did what

I am Rubaiya, a Master's graduate in IT, based in Germany. **Claude, an AI assistant by Anthropic, suggested the topic
and wrote the code, the tests and the first version of all texts.** Thank you, Claude.

<table>
<tr><th width="180" align="left">Part</th><th width="330" align="left">Who</th><th width="330" align="left">More</th></tr>
<tr><td><b>Direction and rules</b></td><td>Me. I asked for a project that fits an AI startup, and chose the coding rules and the form of these pages.</td><td><a href="CLAUDE.md">CLAUDE.md</a></td></tr>
<tr><td><b>App, server and tests</b></td><td>Claude</td><td><a href="docs/AI_ASSISTANCE.md">What I have checked so far</a></td></tr>
<tr><td><b>Test questions and results</b></td><td>Claude wrote the questions and ran the test.</td><td><a href="docs/05-evaluation.md">Evaluation</a></td></tr>
<tr><td><b>My own run, questions and function</b></td><td>Me, still open</td><td><a href="docs/03-my-contribution.md">My page</a></td></tr>
</table>

The coding rules come from [andrej-karpathy-skills](https://github.com/multica-ai/andrej-karpathy-skills) (MIT). This
project has the [MIT License](LICENSE).
