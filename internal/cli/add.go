package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const (
	inlineStdinLimit = 2048
	maxStdin         = 256 << 20
)

func cmdAdd(home string, cfg *Config, args []string) error {
	p, err := parseArgs(args, []flagSpec{
		{name: "t", hasValue: true}, {name: "p", hasValue: true}, {name: "no-tags"},
		{name: "f", hasValue: true}, {name: "shot"},
	})
	if err != nil {
		return err
	}
	project, err := pickProject(p, cfg)
	if err != nil {
		return err
	}

	var stdinData []byte
	if !isTerminal(os.Stdin) {
		stdinData, err = io.ReadAll(io.LimitReader(os.Stdin, maxStdin+1))
		if err != nil {
			return err
		}
		if len(stdinData) > maxStdin {
			return fmt.Errorf("stdin larger than %d MB; attach it with -f instead", maxStdin>>20)
		}
	}

	text := strings.Join(p.positional, " ")
	var tags []string
	if !p.has("no-tags") {
		text, tags = parseTrailingTags(text)
	}
	for _, v := range p.getAll("t") {
		tags = append(tags, parseTagList(v)...)
	}
	body := strings.TrimSpace(text)

	paths := p.getAll("f")
	if p.has("shot") {
		shot, err := newestShot(cfg)
		if err != nil {
			return err
		}
		paths = append(paths, shot)
	}
	files, err := loadFiles(paths)
	if err != nil {
		return err
	}
	if s := strings.TrimRight(string(stdinData), "\r\n"); s != "" {
		if isSmallInline(s) {
			body = joinLines(body, s)
		} else {
			name := "stdin-" + time.Now().Format("20060102-150405") + ".txt"
			files = append(files, pending{name: name, mime: "text/plain", data: stdinData})
			body = joinLines(body, "("+summarize(s)+" attached)")
		}
	}
	if body == "" && len(files) > 0 {
		body = "(" + fmt.Sprintf("%d file(s)", len(files)) + " attached)"
	}
	if body == "" {
		return &usageError{msg: "nothing to add: give text, pipe data in, -f file or --shot"}
	}

	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	pid, err := store.EnsureProject(project)
	if err != nil {
		return err
	}
	res, err := store.InsertNote(pid, body, sourceFor(len(stdinData) > 0), tags)
	if err != nil {
		return err
	}
	n, err := storePending(store, res.ID, project, files)
	if err != nil {
		return fmt.Errorf("note #%d saved but attachment %d failed: %w", res.ID, n+1, err)
	}
	reportSaved(res.ID, project, tags, n)
	return nil
}

func sourceFor(piped bool) string {
	if piped {
		return "pipe"
	}
	return "cli"
}

func joinLines(a, b string) string {
	if a == "" {
		return b
	}
	return a + "\n" + b
}

func isSmallInline(s string) bool {
	return len(s) < inlineStdinLimit && !strings.Contains(s, "\n")
}

func summarize(s string) string {
	lines := strings.Count(s, "\n") + 1
	kb := (len(s) + 1023) / 1024
	return fmt.Sprintf("%d lines, %d KB", lines, kb)
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func reportSaved(id int64, project string, tags []string, files int) {
	fmt.Println(savedLine(id, project, tags, files))
}

func savedLine(id int64, project string, tags []string, files int) string {
	line := fmt.Sprintf("#%d saved (%s)", id, project)
	if len(tags) > 0 {
		line += " [" + strings.Join(tags, ",") + "]"
	}
	if files > 0 {
		line += fmt.Sprintf(" \U0001F4CE%d", files)
	}
	return line
}
