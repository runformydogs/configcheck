package rules

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"

	"gopkg.in/yaml.v3"
)

//go:embed data/*.yaml
var dataFS embed.FS

func Load() ([]Rule, error) {
	entries, err := fs.ReadDir(dataFS, "data")
	if err != nil {
		return nil, fmt.Errorf("read rules dir: %w", err)
	}

	var all []Rule
	seen := make(map[string]string)

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		file := "data/" + e.Name()

		raw, err := fs.ReadFile(dataFS, file)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", file, err)
		}

		var batch []Rule
		dec := yaml.NewDecoder(bytes.NewReader(raw))
		dec.KnownFields(true)
		if err := dec.Decode(&batch); err != nil {
			if errors.Is(err, io.EOF) {
				continue
			}
			return nil, fmt.Errorf("%w: %s: %w", ErrInvalidRule, file, err)
		}

		for i := range batch {
			if err := batch[i].prepare(); err != nil {
				return nil, fmt.Errorf("%s: rule %q: %w", file, batch[i].ID, err)
			}
			if prev, dup := seen[batch[i].ID]; dup {
				return nil, fmt.Errorf("%w: duplicate id %q in %s (already in %s)",
					ErrInvalidRule, batch[i].ID, file, prev)
			}
			seen[batch[i].ID] = file
		}
		all = append(all, batch...)
	}
	return all, nil
}
