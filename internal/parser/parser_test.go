package parser

import (
	"errors"
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    any
		wantErr error
	}{
		{
			name:    "empty input",
			input:   "",
			wantErr: ErrInvalidInput,
		},
		{
			name:    "whitespace only",
			input:   "   \n\t\n",
			wantErr: ErrInvalidInput,
		},
		{
			name:  "simple JSON",
			input: `{"debug": true}`,
			want:  map[string]any{"debug": true},
		},
		{
			name:  "simple YAML",
			input: "debug: true\n",
			want:  map[string]any{"debug": true},
		},
		{
			name:  "nested YAML",
			input: "log:\n  level: debug\n",
			want:  map[string]any{"log": map[string]any{"level": "debug"}},
		},
		{
			name:    "broken JSON",
			input:   `{"debug": }`,
			wantErr: ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse([]byte(tt.input))
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
