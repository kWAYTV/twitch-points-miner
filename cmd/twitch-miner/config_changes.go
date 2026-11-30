package main

import (
	"encoding/json"
	"reflect"
	"sort"
)

// changedSettings names the top-level settings whose value differs between
// two config files, in alphabetical order. Only names are returned, never
// values: a value may be a token. comparable is false when either file is not
// a JSON object, and then nothing can be said about what changed.
func changedSettings(before, after []byte) (names []string, comparable bool) {
	var old, current map[string]interface{}
	if json.Unmarshal(before, &old) != nil || json.Unmarshal(after, &current) != nil {
		return nil, false
	}
	for name, value := range current {
		if previous, ok := old[name]; !ok || !reflect.DeepEqual(previous, value) {
			names = append(names, name)
		}
	}
	for name := range old {
		if _, ok := current[name]; !ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, true
}
