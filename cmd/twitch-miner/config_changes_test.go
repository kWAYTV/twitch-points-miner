package main

import (
	"reflect"
	"testing"
)

func TestChangedSettings(t *testing.T) {
	for _, tc := range []struct {
		name           string
		before, after  string
		want           []string
		wantComparable bool
	}{
		{
			name:           "nothing changed",
			before:         `{"username": "me", "streamers": ["alice"]}`,
			after:          `{"username": "me", "streamers": ["alice"]}`,
			wantComparable: true,
		},
		{
			name:           "only the layout changed",
			before:         `{"username": "me", "bet": {"strategy": "KELLY", "delay": 0.75}}`,
			after:          "{\n  \"bet\": {\"delay\": 0.75, \"strategy\": \"KELLY\"},\n  \"username\": \"me\"\n}\n",
			wantComparable: true,
		},
		{
			name:           "a value changed",
			before:         `{"username": "me", "show_seconds": false}`,
			after:          `{"username": "me", "show_seconds": true}`,
			want:           []string{"show_seconds"},
			wantComparable: true,
		},
		{
			name:           "a value inside a group changed",
			before:         `{"bet": {"strategy": "KELLY"}, "username": "me"}`,
			after:          `{"bet": {"strategy": "SMART"}, "username": "me"}`,
			want:           []string{"bet"},
			wantComparable: true,
		},
		{
			name:           "a list changed its order",
			before:         `{"streamers": ["alice", "bob"]}`,
			after:          `{"streamers": ["bob", "alice"]}`,
			want:           []string{"streamers"},
			wantComparable: true,
		},
		{
			name:           "one added, one removed, one changed, in alphabetical order",
			before:         `{"username": "me", "emojis": true, "save_logs": false}`,
			after:          `{"username": "you", "save_logs": false, "debug": true}`,
			want:           []string{"debug", "emojis", "username"},
			wantComparable: true,
		},
		{
			name:   "the new file is not JSON",
			before: `{"username": "me"}`,
			after:  `{"username": "me",}`,
		},
		{
			name:   "the old file is not JSON",
			before: ``,
			after:  `{"username": "me"}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, comparable := changedSettings([]byte(tc.before), []byte(tc.after))
			if !reflect.DeepEqual(got, tc.want) || comparable != tc.wantComparable {
				t.Errorf("changedSettings() = %q, %v, want %q, %v", got, comparable, tc.want, tc.wantComparable)
			}
		})
	}
}
