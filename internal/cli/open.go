package cli

import (
	"fmt"
	"os/exec"
	"runtime"
	"strconv"
)

func cmdOpen(home string, cfg *Config, args []string) error {
	p, err := parseArgs(args, []flagSpec{{name: "path"}, {name: "file", hasValue: true}})
	if err != nil {
		return err
	}
	if len(p.positional) != 1 {
		return &usageError{msg: "usage: pwnlog open <id> [--file N] [--path]"}
	}
	id, err := strconv.ParseInt(p.positional[0], 10, 64)
	if err != nil {
		return &usageError{msg: "id must be a number"}
	}
	which := 0
	if v := p.get("file", ""); v != "" {
		if which, err = strconv.Atoi(v); err != nil || which < 1 {
			return &usageError{msg: "--file must be a positive integer"}
		}
	}
	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	atts, err := store.Attachments(id)
	if err != nil {
		return err
	}
	if len(atts) == 0 {
		return fmt.Errorf("note %d has no attachments", id)
	}
	if which > 0 {
		if which > len(atts) {
			return fmt.Errorf("note %d has only %d attachment(s)", id, len(atts))
		}
		atts = atts[which-1 : which]
	}
	for _, a := range atts {
		full, err := store.AbsPath(a.RelPath)
		if err != nil {
			return err
		}
		if p.has("path") {
			fmt.Println(full)
		} else if err := openWithOS(full); err != nil {
			return err
		}
	}
	return nil
}

func openWithOS(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("cannot open %s: %w (use --path to print it)", path, err)
	}
	return nil
}
