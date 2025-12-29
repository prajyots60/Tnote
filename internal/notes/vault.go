package notes

import (
	"os"

	"github.com/prajyots60/tnote/internal/config"
)

func InitVault() error {
	return os.MkdirAll(config.VaultDir, os.ModePerm)
}
