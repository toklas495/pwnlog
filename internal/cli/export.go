package cli

import (
	"fmt"
	"math"
	"time"

	"github.com/toklas495/pwnlog/internal/export"
)

func cmdExport(home string, cfg *Config, args []string) error {
	p, err := parseArgs(args, []flagSpec{
		{name: "p", hasValue: true}, {name: "all"}, {name: "t", hasValue: true},
		{name: "since", hasValue: true}, {name: "o", hasValue: true},
		{name: "redact"}, {name: "n", hasValue: true},
	})
	if err != nil {
		return err
	}
	project, err := pickProject(p, cfg)
	if err != nil {
		return err
	}
	var tags []string
	for _, pos := range p.positional {
		tags = append(tags, parseTagList(pos)...)
	}
	for _, v := range p.getAll("t") {
		tags = append(tags, parseTagList(v)...)
	}
	limit := math.MaxInt32
	if p.has("n") {
		if limit, err = parseLimit(p); err != nil {
			return err
		}
	}
	var since int64
	if v := p.get("since", ""); v != "" {
		if since, err = parseSince(v); err != nil {
			return err
		}
	}
	outDir := p.get("o", "")
	if outDir == "" {
		name := project
		if p.has("all") {
			name = "all"
		}
		outDir = fmt.Sprintf("pwnlog-export-%s-%s", name, time.Now().Format("20060102-150405"))
	}
	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	res, err := export.Run(store, export.Options{
		Project: project, All: p.has("all"), Tags: tags, Since: since,
		Limit: limit, OutDir: outDir, Redact: p.has("redact"),
	})
	if err != nil {
		return err
	}
	fmt.Printf("exported %d notes, %d files -> %s\n", res.Notes, res.Files, res.Path)
	if p.has("redact") {
		fmt.Println("note: redaction is best effort; images and binary files are NOT redacted")
	}
	return nil
}
