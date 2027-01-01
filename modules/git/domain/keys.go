package domain

import (
	"regexp"
	"strconv"
	"strings"
)

// IssueKey is a human issue key such as KAN-12: the project key and the per-project number.
type IssueKey struct {
	ProjectKey string
	Number     int
}

// String returns the key in its display form.
func (k IssueKey) String() string {
	return k.ProjectKey + "-" + strconv.Itoa(k.Number)
}

// keyCandidate finds runs shaped like a key. The letter case is not checked here: branch names are often lower case
// and the result is upper-cased. Boundaries are checked by IssueKeys, because the regular expression engine has no
// lookbehind.
var keyCandidate = regexp.MustCompile(`[A-Za-z][A-Za-z0-9]{1,9}-[0-9]{1,9}`)

// IssueKeys returns the distinct issue keys in a text, in order of appearance. A candidate is a key only when no
// letter or digit touches it on either side, so "UTF-8" in a word such as "xUTF-8" is not taken for a key. The
// caller decides whether a key belongs to the project of the connection.
func IssueKeys(text string) []IssueKey {
	matches := keyCandidate.FindAllStringIndex(text, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := map[IssueKey]bool{}
	var keys []IssueKey
	for _, m := range matches {
		start, end := m[0], m[1]
		if start > 0 && isAlnum(text[start-1]) {
			continue
		}
		if end < len(text) && isAlnum(text[end]) {
			continue
		}
		cut := strings.IndexByte(text[start:end], '-')
		number, err := strconv.Atoi(text[start+cut+1 : end])
		if err != nil || number < 1 || number > 2147483647 {
			continue
		}
		key := IssueKey{ProjectKey: strings.ToUpper(text[start : start+cut]), Number: number}
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	return keys
}

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}
