```
   you  --->  contrib/your-idea  --->  PR into dev  --->  main
```

# Contributing to pwnlog

Thank you. pwnlog stays small because people care about keeping it simple.
Every fix, idea and typo patch helps.

## The one rule

> If a change makes pwnlog harder to understand, it does not belong.

Simple to read. Simple to use. Simple to explain in one sentence.

## The branches

| Branch | What it is |
|---|---|
| `main` | Stable. Releases come from here. Nobody pushes directly. |
| `dev` | Where finished contributions land first. **Open your PR into `dev`.** |
| `contrib/<topic>` | **Your branch.** One topic per branch. |

Branch names are `contrib/` plus a few lowercase words:

```
contrib/fix-wayland-paste
contrib/export-html
contrib/readme-typo
```

## How to contribute, step by step

```sh
# 1. Fork the repo on GitHub, then clone your fork
git clone https://github.com/<you>/pwnlog
cd pwnlog

# 2. Start your branch from dev
git checkout dev
git checkout -b contrib/your-idea

# 3. Make your change, then check it
gofmt -l .          # should print nothing
go vet ./...
go test ./...

# 4. Commit and push
git add -A
git commit -m "fix: short sentence about what changed"
git push -u origin contrib/your-idea
```

Then open a Pull Request on GitHub: **base `dev`**, compare `contrib/your-idea`.

Not sure about a big idea? Open an issue first. A two-line chat saves hours.

## What makes a great PR

- **One topic.** A bug fix, or a feature, or docs. Not all three.
- **Small.** Easier to read means faster to merge.
- **Tested.** New behaviour gets a test. A bug fix gets a test that failed before.
- **Explained.** Say what changed and why, in plain words.
- **Honest.** Tell us what you did not test (for example "no Mac to try this on").

Commit messages start with a word: `fix:`, `feat:`, `docs:`, `test:`, `refactor:`.

## The pwnlog way

Keep these true and your PR will fly:

- **Local only.** No network calls, no telemetry, ever.
- **Plain CLI.** No daemons, no global hotkeys. The OS binds keys, not pwnlog.
- **Works everywhere.** Linux, macOS and Windows. Use `runtime.GOOS` or build tags,
  and keep each OS in its own small file.
- **Few dependencies.** Prefer the standard library. A new dependency needs a good reason.
- **Safe with hostile data.** Notes hold attacker-controlled text. Never trust it:
  check paths, escape output, never run it.
- **SQLite is the truth.** Everything else (like the exported Markdown) is generated from it.
- **Pipe friendly.** Output that scripts can use beats output that looks fancy.

## Reporting a bug

Open an issue with:

1. What you ran (the exact command)
2. What you expected
3. What happened (paste the error)
4. Your OS, and `pwnlog version`

## Security problems

Found a hole (path traversal, a leak, something in `quick`)? Please do **not**
open a public issue. Contact the maintainer privately through GitHub first.

## Be kind

Be respectful and patient. Everyone here is learning. Assume good intent.

Now go build something small and sharp.
