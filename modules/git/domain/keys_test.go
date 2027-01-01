package domain

import (
	"reflect"
	"testing"
)

func TestIssueKeys(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []IssueKey
	}{
		{"plain keys in a title", "Fix KAN-12 and KAN-3.", []IssueKey{{"KAN", 12}, {"KAN", 3}}},
		{"lower case branch name", "feature/kan-7-login", []IssueKey{{"KAN", 7}}},
		{"adjacent keys separated by a space", "KAN-1 KAN-2", []IssueKey{{"KAN", 1}, {"KAN", 2}}},
		{"duplicates are reported once", "KAN-4 and KAN-4 again", []IssueKey{{"KAN", 4}}},
		{"a letter before the dash belongs to the project key", "xKAN-12", []IssueKey{{"XKAN", 12}}},
		{"a digit before the key is not a boundary", "1KAN-12", nil},
		{"a letter after the number is not a boundary", "KAN-12abc", nil},
		{"zero is not a number", "KAN-0", nil},
		{"key longer than ten letters", "ABCDEFGHIJKL-5", nil},
		{"a standalone UTF-8 is read as a candidate key", "use UTF-8 here", []IssueKey{{"UTF", 8}}},
		{"no keys", "plain text", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := IssueKeys(tc.text)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("IssueKeys(%q) = %v, want %v", tc.text, got, tc.want)
			}
		})
	}
}

func TestIssueKeyString(t *testing.T) {
	if got := (IssueKey{ProjectKey: "KAN", Number: 12}).String(); got != "KAN-12" {
		t.Fatalf("String() = %q", got)
	}
}
