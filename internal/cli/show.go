package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/toklas495/pwnlog/internal/db"
)

func parseLimit(p *parsedArgs) (int, error) {
	v := p.get("n", "")
	if v == "" {
		return 50, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0, &usageError{msg: "-n must be a positive integer"}
	}
	return n, nil
}

func cmdShow(home string, cfg *Config, args []string) error {
	p, err := parseArgs(args, []flagSpec{
		{name: "n", hasValue: true}, {name: "p", hasValue: true}, {name: "all"},
		{name: "since", hasValue: true}, {name: "raw"}, {name: "t", hasValue: true},
	})
	if err != nil {
		return err
	}
	limit, err := parseLimit(p)
	if err != nil {
		return err
	}
	project, err := pickProject(p, cfg)
	if err != nil {
		return err
	}
	// Tags may be given as #tag or plain tag (an unquoted #tag is a shell comment).
	var tags []string
	for _, pos := range p.positional {
		tags = append(tags, parseTagList(pos)...)
	}
	for _, v := range p.getAll("t") {
		tags = append(tags, parseTagList(v)...)
	}
	var since int64
	if v := p.get("since", ""); v != "" {
		if since, err = parseSince(v); err != nil {
			return err
		}
	}
	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	notes, err := store.Show(db.ShowQuery{
		Project: project, All: p.has("all"), Tags: tags, Limit: limit, Since: since,
	})
	if err != nil {
		return err
	}
	printNotes(notes, p.has("raw"))
	return nil
}

func printNotes(notes []db.Note, raw bool) {
	for _, n := range notes {
		if raw {
			fmt.Fprintln(os.Stdout, n.Body)
		} else {
			fmt.Fprintln(os.Stdout, formatLine(n))
		}
	}
}

func parseSince(v string) (int64, error) {
	bad := &usageError{msg: "bad --since value " + v + " (use e.g. 7d, 12h, 30m)"}
	if len(v) < 2 {
		return 0, bad
	}
	num, err := strconv.Atoi(v[:len(v)-1])
	if err != nil || num < 0 {
		return 0, bad
	}
	var unit time.Duration
	switch v[len(v)-1] {
	case 'd':
		unit = 24 * time.Hour
	case 'h':
		unit = time.Hour
	case 'm':
		unit = time.Minute
	default:
		return 0, bad
	}
	return time.Now().Add(-time.Duration(num) * unit).Unix(), nil
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "\u2026"
}

func formatLine(n db.Note) string {
	when := time.Unix(n.CreatedAt, 0).Local().Format("2006-01-02 15:04")
	body := strings.ReplaceAll(strings.ReplaceAll(n.Body, "\r", ""), "\n", "\u23ce")
	tagStr := ""
	if len(n.Tags) > 0 {
		tagStr = "[" + strings.Join(n.Tags, ",") + "]"
	}
	att := ""
	if n.AttachCount > 0 {
		att = fmt.Sprintf(" \U0001F4CE%d", n.AttachCount)
	}
	return fmt.Sprintf("%d\t%s\t%s\t%s%s", n.ID, when, tagStr, truncateRunes(body, 120), att)
}
