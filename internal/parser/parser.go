package parser

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"
)

var ErrInvalidInput = errors.New("invalid input")

func Parse(data []byte) (any, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("%w: empty data", ErrInvalidInput)
	}

	var cfg any
	if trimmed[0] == '{' || trimmed[0] == '[' {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("%w: parse JSON: %w", ErrInvalidInput, err)
		}
		return cfg, nil
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%w: parse YAML: %w", ErrInvalidInput, err)
	}
	return cfg, nil
}
