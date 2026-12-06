package configcmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	tea "charm.land/bubbletea/v2"

	settings "github.com/titpetric/tools/splint/config"
	"github.com/titpetric/tools/splint/render"
)

// Run opens the setup screen on the tree's .splint.yml.
func Run(ctx context.Context, dir string, w io.Writer) error {
	path := settings.Path(dir)

	cfg, err := settings.Load(dir)
	if err != nil {
		return err
	}

	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	if !render.IsTerminal(w) || !render.IsTerminal(os.Stdin) {
		return fmt.Errorf("splint config needs a terminal: edit %s by hand", path)
	}

	final, err := tea.NewProgram(
		newModel(cfg, dir, path, raw),
		tea.WithContext(ctx),
		tea.WithInput(os.Stdin),
		tea.WithOutput(w),
	).Run()
	if err != nil {
		return fmt.Errorf("run setup screen: %w", err)
	}

	if saved, ok := final.(model); ok && saved.Saved() {
		fmt.Fprintf(w, "wrote %s\n", path)
	}
	return nil
}
