# 🔒 Security

| Risk | What the app does | Checked by |
|---|---|---|
| One student reads the notes of another | every query takes the student from the token | test |
| Stolen database | it holds only a hash of each token | code |
| API keys leak | they are read from the environment and never logged or sent to the app | code |
| Private notes in the log | the log of routes has no text from notes or questions | test |
| Huge requests | 64 kB for a request, 8,000 characters for notes | test |
| A model hangs | every call has its own time limit | test |
| Notes that contain instructions for the model | the reply must fit a fixed form, its quote must be in the notes, and it can never start an action | partly by tests |
| Known problems in the packages | `govulncheck` looks through the Go packages on every push | GitHub |

## What it does not protect against

- **There is no login.** The token lives in the browser. Whoever clears the browser data loses the notes.
- **There is no limit on how much one student may spend.** With paid models, do not put this on the internet.
- With `models/hosted.json`, notes are sent to the companies behind those models.
- The server speaks plain HTTP and listens only on the same computer.
- The notes are stored as plain text.

Found a problem? Please open an issue in this repository.
