package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/toklas495/pwnlog/internal/db"
)

var version = "1.0.0" // set by -ldflags in scripts/build.*

// Run is the CLI entry point.
func Run(args []string) error {
	if len(args) == 0 {
		printUsage(os.Stderr)
		return &usageError{msg: "no command given"}
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "version", "-v", "--version":
		fmt.Println("pwnlog " + version)
		return nil
	case "help", "-h", "--help":
		printUsage(os.Stdout)
		return nil
	}
	handlers := map[string]func(string, *Config, []string) error{
		"use": cmdUse, "projects": cmdProjects, "add": cmdAdd,
		"show": cmdShow, "find": cmdFind, "cat": cmdCat, "backup": cmdBackup,
		"paste": cmdPaste, "open": cmdOpen, "quick": cmdQuick,
		"export": cmdExport, "rm": cmdRm, "rmproject": cmdRmProject,
	}
	h, ok := handlers[cmd]
	if !ok {
		return &usageError{msg: "unknown command " + cmd}
	}
	home, err := dataHome()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return fmt.Errorf("creating %s: %w", home, err)
	}
	cfg, err := loadConfig(home)
	if err != nil {
		return err
	}
	return h(home, cfg, rest)
}

func openStore(home string) (*db.Store, error) { return db.Open(home) }

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `pwnlog - capture notes in seconds, find them years later

usage: pwnlog <command> [args]

commands:
  use <name>                      set the active project (created if missing)
  projects                        list projects with note counts
  add [text] [-t a,b] [-p proj] [-f file]... [--shot]
                                  add a note; piped stdin is attached/inlined
  paste [prefix #tag] [-t a,b]    save clipboard text, image or copied files
  quick [-p proj]                 3-second popup (bind it to a hotkey)
  show [#tag ...] [-n 50] [-p proj | --all] [--since 7d] [--raw]
  find <query> [-p proj | --all] [-t tag] [-n 50]
  cat <id> [--file N]             write a note's attachments to stdout
  open <id> [--file N] [--path]   open an attachment (or print its path)
  export [-p proj | --all] [-t tag] [--since 7d] [-o dir] [--redact] [-n N]
                                  notes.md + files/ (fenced; --redact hides secrets)
  rm <id> [id...]                 delete notes (files kept if another note uses them)
  rmproject <n> [-y]              delete a project and everything in it
  backup [-o path]                consistent copy of the database
  version`)
}
