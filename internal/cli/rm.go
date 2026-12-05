package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// rm <id>... : delete notes. No prompt (speed); it prints what it removed.
func cmdRm(home string, cfg *Config, args []string) error {
	p, err := parseArgs(args, nil)
	if err != nil {
		return err
	}
	if len(p.positional) == 0 {
		return &usageError{msg: "usage: pwnlog rm <id> [id...]"}
	}
	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	for _, a := range p.positional {
		id, err := strconv.ParseInt(a, 10, 64)
		if err != nil {
			return &usageError{msg: "id must be a number: " + a}
		}
		body, err := store.DeleteNote(id)
		if err != nil {
			return err
		}
		body = strings.ReplaceAll(strings.ReplaceAll(body, "\r", ""), "\n", "\u23ce")
		fmt.Printf("deleted #%d  %s\n", id, truncateRunes(body, 80))
	}
	return nil
}

// rmproject <name> [-y] : delete a whole project. Asks to type the name.
func cmdRmProject(home string, cfg *Config, args []string) error {
	p, err := parseArgs(args, []flagSpec{{name: "y"}})
	if err != nil {
		return err
	}
	if len(p.positional) != 1 {
		return &usageError{msg: "usage: pwnlog rmproject <name> [-y]"}
	}
	name := p.positional[0]
	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	rows, err := store.ListProjects()
	if err != nil {
		return err
	}
	count, found := 0, false
	for _, r := range rows {
		if r.Name == name {
			count, found = r.NoteCount, true
		}
	}
	if !found {
		return fmt.Errorf("project %q not found", name)
	}
	if !p.has("y") {
		fmt.Printf("delete project %q: %d notes + all its files (run `pwnlog backup` first if unsure).\ntype the project name to confirm: ", name, count)
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if strings.TrimSpace(line) != name {
			return errors.New("cancelled")
		}
	}
	if err := store.DeleteProject(name); err != nil {
		return err
	}
	if cfg.ActiveProject == name {
		cfg.ActiveProject = "default"
		if err := saveConfig(home, cfg); err != nil {
			return err
		}
	}
	fmt.Printf("deleted project %s (%d notes)\n", name, count)
	return nil
}
