```
    ___________
   /  _______  \      _ __  __      __ _ __  | |  ___    __ _
  |  | >_    |  |    | '_ \ \ \ /\ / /| '_ \ | | / _ \  / _` |
  |  |_______|  |    | |_) | \ V  V / | | | || || (_) || (_| |
   \___________/     | .__/   \_/\_/  |_| |_||_| \___/  \__, |
 ____/_______\____   |_|                                |___/
/ o o o o o o o o \
\_________________/   $ pwnlog add "found it #idor"
                      #42 saved.  3 seconds. back to hacking.
```

# pwnlog

> The best note is the one you actually wrote down.

You find something while hunting. You think *"I'll note it later."*
Later never comes. Three days on, you stare at a blank report.

**pwnlog fixes that.** Type it. Press enter. Done. Find it again in years.

- **Fast.** About 3 seconds from finding to saved.
- **Yours.** One file on your machine. No cloud, no account, no network.
- **Simple.** One binary. No setup, no server, no database to run.
- **Forever.** Built for lakhs of notes. Search by any piece of text.
- **Everywhere.** Linux, macOS, Windows.

---

## Install

You need [Go](https://go.dev/dl/). Then:

```sh
git clone https://github.com/toklas495/pwnlog
cd pwnlog
go build -o pwnlog .
```

Move `pwnlog` somewhere on your `PATH`. That is the whole install.

Want binaries for every OS? `sh scripts/build.sh` (Windows: `scripts/build.ps1`).
They appear in `dist/`.

Your notes live in `~/.pwnlog`. Want them elsewhere? Set `PWNLOG_HOME`.

---

## 60 seconds to know it

```sh
pwnlog use blinkit                         # pick a project (made if new)
pwnlog add "IDOR on /api/orders/12 #idor"  # save a note
pwnlog show                                # see your latest notes
pwnlog find idor                           # search everything
```

That is 90% of pwnlog. The rest is below.

> **One tip:** put `#tags` inside quotes. In a shell, a bare `#idor`
> is a comment and disappears.

---

## Every command

### `use` : choose your project

Notes live in projects, usually one per target.

```sh
pwnlog use blinkit
pwnlog projects        # list them, with note counts. * marks the active one
```

### `add` : save a note

```sh
pwnlog add "cors reflects any origin #cors #finding"
```

Tags are the `#words` at the **very end**. A `#` anywhere else stays plain text,
so URLs and payloads are safe:

```sh
pwnlog add "GET /x#/admin is a URL, not a tag"
```

Attach files, pipe output, grab a screenshot:

```sh
pwnlog add "poc" -f ~/Pictures/poc.png          # attach a file (repeat -f for more)
nmap -sV target.com | pwnlog add "scan #recon"  # a big pipe becomes an attachment
pwnlog add "fresh shot" --shot                  # newest screenshot file under 60s old
```

Extras: `-t a,b` adds tags, `-p name` picks a project for this note,
`--no-tags` turns tag parsing off.

### `paste` : save your clipboard

Copied text, a screenshot or files? Save them.

```sh
pwnlog paste "screenshot of the IDOR #idor"
```

Text becomes the note. An image or files attach to your last note if it is
under 10 minutes old, otherwise they get a new note.

pwnlog never takes screenshots itself. Use your OS tool, then `paste`.
It needs `wl-clipboard` (Wayland), `xclip` (X11), or nothing on Windows.
macOS images work best with `brew install pngpaste`.

### Screenshots : two ways

pwnlog never takes screenshots itself. Use your OS tool, then pick a way:

**Way 1 (best): clipboard.** Copy the screenshot (Win+Shift+S, Cmd+Ctrl+Shift+4,
or the copy button in Flameshot), then run `pwnlog paste` or `pwnlog quick`.
No folders involved.

**Way 2: `add --shot`.** pwnlog looks in a folder for your newest screenshot file.
It does not know where *your* screenshots go. It guesses by OS:

| OS | Folder it checks |
|---|---|
| Windows | `Pictures\Screenshots` |
| macOS | `Desktop` |
| Linux | `~/Pictures/Screenshots`, then `~/Pictures` |

It only looks at `.png` and `.jpg` files in that folder (not subfolders), takes
the most recently changed one, and refuses if it is **older than 60 seconds**,
so it can never attach an old file by mistake.

Your screenshots land somewhere else (Flameshot, a custom folder)? Tell pwnlog in
`~/.pwnlog/config.json`. Keep your `active_project` line and add the folders:

```json
{
  "active_project": "blinkit",
  "screenshot_dirs": ["/home/you/Pictures/flameshot", "/home/you/Desktop"]
}
```

Once `screenshot_dirs` is set, only those folders are checked.

### `quick` : the 3-second popup

```
   +------------------------------+
   | > found IDOR on /orders #idor|   Enter       = save
   |                              |   Shift+Enter = new line
   +------------------------------+   Esc         = close
```

```sh
pwnlog quick
```

A tiny window opens. Type. Enter. Gone. Clipboard text is pre-filled.
It closes itself after 60 seconds of silence.

It only listens on your own machine, with a one-time link and a secret token,
inside its own browser profile so extensions cannot peek.

**Bind it to a hotkey (`Alt+Shift+Z`).** pwnlog does not grab global keys on
purpose: Wayland and macOS do not allow it well. Your OS does it better.
Use the full path to the binary.

<details>
<summary><b>Windows (AutoHotkey v2)</b></summary>

```ahk
!+z::Run('"C:\Tools\pwnlog.exe" quick', , "Hide")
```
</details>

<details>
<summary><b>macOS (skhd)</b></summary>

In `~/.config/skhd/skhdrc`:

```
alt + shift - z : /usr/local/bin/pwnlog quick
```

Or in Shortcuts.app: add a **Run Shell Script** action, then give it a keyboard shortcut.
</details>

<details>
<summary><b>GNOME</b></summary>

Settings, Keyboard, Custom Shortcuts, **+**. Command: `/home/you/bin/pwnlog quick`.
Shortcut: `Alt+Shift+Z`.
</details>

<details>
<summary><b>KDE Plasma</b></summary>

System Settings, Shortcuts, add a **Command or Script**:
`/home/you/bin/pwnlog quick`, trigger `Alt+Shift+Z`.
</details>

<details>
<summary><b>Sway</b></summary>

In `~/.config/sway/config` (`Mod1` is Alt):

```
bindsym --to-code Mod1+Shift+z exec pwnlog quick
```
</details>

<details>
<summary><b>Hyprland</b></summary>

In `~/.config/hypr/hyprland.conf`:

```
bind = ALT SHIFT, Z, exec, pwnlog quick
```
</details>

### `show` : read your notes

Newest first.

```sh
pwnlog show                          # latest 50, active project
pwnlog show idor                     # only notes tagged idor (the # is optional)
pwnlog show --since 7d               # last 7 days (d = days, h = hours, m = minutes)
pwnlog show --all -n 200             # every project, 200 notes
pwnlog show params --raw | sort -u   # just the text, ready for pipes
```

### `find` : search everything

Search any piece of text. Payloads, URLs, tokens, all work.

```sh
pwnlog find onerror
pwnlog find "api.example.com/v1" -t recon     # only notes tagged recon
pwnlog find eyJ --all                         # search every project
```

### `cat` and `open` : use your attachments

```sh
pwnlog cat 43                # print note 43's files, raw. Pipe them anywhere
pwnlog cat 43 --file 2       # just the 2nd file
pwnlog open 43               # open in your normal viewer
pwnlog open 43 --path        # only print where the file is
```

### `export` : make a report

```sh
pwnlog export -o report
pwnlog export --all --since 30d --redact -o report-all
```

You get `notes.md` and a `files/` folder. Options: `-p project`, `--all`,
`-t tag`, `--since 7d`, `-n N`.

- Every note sits in a code fence that nothing inside can break out of.
- `--redact` hides `Authorization`, `Cookie`, `X-API-Key` and similar headers,
  bearer tokens, JWTs, AWS, GitHub and Slack keys, and `?token=` URLs.
  It covers notes and text attachments.

> **Redaction is best effort.** It matches known shapes (headers, tokens, keys),
> it does not understand secrets. It misses plain-word passwords, random keys
> and database passwords in connection strings. It can also hide harmless text
> that looks like a header. Images and binary files are **not** redacted.
> Read the result before you share it.

### `rm` and `rmproject` : delete

```
pwnlog rm 12 13            # delete notes by id (no prompt, prints what it removed)
pwnlog rmproject old-job   # delete a project; type its name to confirm (-y skips)
```

An attachment file is removed from disk only when no other note still uses it.
Run `pwnlog backup` before a big cleanup.

### `backup` : sleep well

```sh
pwnlog backup                          # safe copy into ~/.pwnlog
pwnlog backup -o ~/pwnlog-2026.db
```

### `version` : what am I running

```sh
pwnlog version
```

---

## Where your stuff lives

```
~/.pwnlog/
  pwnlog.db     every note (SQLite)
  files/        attachments, named by their SHA-256
  config.json   your active project
```

The same file added twice is stored once. Copy the folder and you have moved
everything.

## Privacy

pwnlog never touches the network. No telemetry. No accounts.
Your data, your disk, your rules.

## Why it exists

AI can write, summarise and cluster. It cannot remember the weird endpoint you
saw 18 months ago. That memory has to be captured by you, fast, in the moment.
pwnlog is that small, boring, reliable layer. Your notes stay the source of
truth, and you feed them to any tool you like.

```
   capture fast  ->  store forever  ->  find in seconds
```

## Contribute

Fixes, ideas and docs are very welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md).
Short version: work on a `contrib/...` branch, open a PR into `dev`.

## License

MIT. See [LICENSE](LICENSE). Go hunt.
