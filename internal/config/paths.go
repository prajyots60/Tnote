package config

import (
	"fmt"
	"os"
)

var VaultDir string

func InitPaths() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	VaultDir = fmt.Sprintf("%s/.tnote", home)
	return nil
}
