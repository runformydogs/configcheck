package walker

import (
	"reflect"
	"testing"
)

func TestWalkSimple(t *testing.T) {
	input := map[string]any{
		"log": map[string]any{
			"level": "debug",
		},
		"port": 8080,
	}

	var paths []string
	Walk(input, func(n Node) {
		paths = append(paths, n.Path)
	})

	want := []string{"log.level", "port"}
	if !reflect.DeepEqual(paths, want) {
		t.Errorf("got %v, want %v", paths, want)
	}
}

func TestWalkArray(t *testing.T) {
	input := map[string]any{
		"servers": []any{
			map[string]any{"host": "a"},
			map[string]any{"host": "b"},
		},
	}

	var paths []string
	Walk(input, func(n Node) {
		paths = append(paths, n.Path)
	})

	want := []string{"servers[0].host", "servers[1].host"}
	if !reflect.DeepEqual(paths, want) {
		t.Errorf("got %v, want %v", paths, want)
	}
}

func TestWalkKeyNames(t *testing.T) {
	input := map[string]any{
		"tls": map[string]any{
			"skip_verify": true,
		},
	}

	var got []string
	Walk(input, func(n Node) {
		got = n.KeyNames
	})

	want := []string{"tls", "skip_verify"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
