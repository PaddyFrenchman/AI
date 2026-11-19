package stage18

import (
	"errors"
	"os"
	"path/filepath"
)

func Check(directory string) error {
	for _, name := range []string{"architecture.md", "evaluation.json", "limitations.md"} {
		s, err := os.Stat(filepath.Join(directory, name))
		if err != nil {
			return err
		}
		if !s.Mode().IsRegular() || s.Size() == 0 {
			return errors.New("missing nonempty portfolio artifact")
		}
	}
	return nil
}
