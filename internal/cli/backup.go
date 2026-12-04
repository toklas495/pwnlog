package cli

import (
	"fmt"
	"path/filepath"
	"time"
)

func cmdBackup(home string, cfg *Config, args []string) error {
	p, err := parseArgs(args, []flagSpec{{name: "o", hasValue: true}})
	if err != nil {
		return err
	}
	dest := p.get("o", "")
	if dest == "" {
		dest = filepath.Join(home, "backup-"+time.Now().Format("20060102-150405")+".db")
	}
	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	if err := store.BackupTo(dest); err != nil {
		return err
	}
	fmt.Printf("backup written: %s\n", dest)
	return nil
}
