package notes

import (
	"fmt"
	"os"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/prajyots60/tnote/internal/config"
)

type NoteItem struct {
	TitleText string
	DescText  string
	Path      string
}

func (n NoteItem) Title() string       { return n.TitleText }
func (n NoteItem) Description() string { return n.DescText }
func (n NoteItem) FilterValue() string { return n.TitleText }

func ListNotes() []list.Item {
	items := []list.Item{}

	files, err := os.ReadDir(config.VaultDir)
	if err != nil {
		return items
	}

	for _, f := range files {
		if f.IsDir() {
			continue
		}

		info, _ := f.Info()
		mod := info.ModTime().Format(time.RFC822)

		items = append(items, NoteItem{
			TitleText: f.Name(),
			DescText:  fmt.Sprintf("Last modified: %s", mod),
			Path:      config.VaultDir + "/" + f.Name(),
		})
	}

	return items
}
