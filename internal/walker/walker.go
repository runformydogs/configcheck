package walker

import (
	"fmt"
	"maps"
	"slices"
)

type Node struct {
	Path     string
	KeyNames []string
	Value    any
}

func Walk(root any, visit func(Node)) {
	walk(root, "", nil, visit)
}

func walk(v any, path string, names []string, visit func(Node)) {
	switch x := v.(type) {
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(x)) {
			childPath := key
			if path != "" {
				childPath = path + "." + key
			}
			childNames := append(slices.Clone(names), key)
			walk(x[key], childPath, childNames, visit)
		}
	case []any:
		for i, item := range x {
			walk(item, fmt.Sprintf("%s[%d]", path, i), names, visit)
		}
	default:
		visit(Node{Path: path, KeyNames: names, Value: v})
	}
}
