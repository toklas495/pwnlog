package cli

import (
	"fmt"

	"github.com/toklas495/pwnlog/internal/db"
)

func validProjectName(name string) bool { return db.ValidProjectName(name) }

// pickProject returns the -p value or the active project, validated.
func pickProject(p *parsedArgs, cfg *Config) (string, error) {
	name := p.get("p", cfg.ActiveProject)
	if !validProjectName(name) {
		return "", &usageError{msg: fmt.Sprintf("invalid project name %q (letters, digits, . _ - max 64)", name)}
	}
	return name, nil
}

func cmdUse(home string, cfg *Config, args []string) error {
	p, err := parseArgs(args, nil)
	if err != nil {
		return err
	}
	if len(p.positional) != 1 {
		return &usageError{msg: "usage: pwnlog use <name>"}
	}
	name := p.positional[0]
	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	if _, err := store.EnsureProject(name); err != nil {
		return err
	}
	cfg.ActiveProject = name
	if err := saveConfig(home, cfg); err != nil {
		return err
	}
	fmt.Printf("active project: %s\n", name)
	return nil
}

func cmdProjects(home string, cfg *Config, args []string) error {
	if _, err := parseArgs(args, nil); err != nil {
		return err
	}
	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	rows, err := store.ListProjects()
	if err != nil {
		return err
	}
	for _, r := range rows {
		marker := " "
		if r.Name == cfg.ActiveProject {
			marker = "*"
		}
		fmt.Printf("%s %-24s %d notes\n", marker, r.Name, r.NoteCount)
	}
	return nil
}
