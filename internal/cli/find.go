package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/toklas495/pwnlog/internal/db"
)

func cmdFind(home string, cfg *Config, args []string) error {
	p, err := parseArgs(args, []flagSpec{
		{name: "p", hasValue: true}, {name: "all"}, {name: "t", hasValue: true}, {name: "n", hasValue: true},
	})
	if err != nil {
		return err
	}
	query := strings.Join(p.positional, " ")
	if strings.TrimSpace(query) == "" {
		return &usageError{msg: "usage: pwnlog find <query> [--all] [-t tag]"}
	}
	limit, err := parseLimit(p)
	if err != nil {
		return err
	}
	project, err := pickProject(p, cfg)
	if err != nil {
		return err
	}
	var tags []string
	for _, v := range p.getAll("t") {
		tags = append(tags, parseTagList(v)...)
	}
	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	if !store.FTS() {
		fmt.Fprintln(os.Stderr, "warning: trigram search unavailable in this SQLite build, using slower LIKE")
	}
	notes, err := store.Find(db.FindQuery{
		Query: query, Project: project, All: p.has("all"), Tags: tags, Limit: limit,
	})
	if err != nil {
		return err
	}
	printNotes(notes, false)
	return nil
}
