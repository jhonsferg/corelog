package clickup

import (
	"reflect"
	"testing"
	"time"
)

func TestBracketList(t *testing.T) {
	cases := map[string][]string{
		"":                     nil,
		"[]":                   nil,
		"[Ana, Luis]":          {"Ana", "Luis"},
		"Ana, Luis":            {"Ana", "Luis"},
		"[ diseño ,ui , ]":     {"diseño", "ui"},
		`["Smith, Jo", "Ana"]`: {"Smith, Jo", "Ana"},
		`['backend', "api"]`:   {"backend", "api"},
		"[,, ,]":               nil,
		"[solo]":               {"solo"},
	}
	for in, want := range cases {
		if got := bracketList(in); !reflect.DeepEqual(got, want) {
			t.Errorf("bracketList(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseAttachments(t *testing.T) {
	cases := []struct {
		name, in  string
		wantNames []string
		wantURLs  []string
		wantErr   bool
	}{
		{"empty", "", nil, nil, false},
		{"empty list", "[]", nil, nil, false},
		{
			"json objects",
			`[{"title":"boceto.png","url":"https://files.example.test/a/boceto.png"},{"name":"notas.txt"}]`,
			[]string{"boceto.png", "notas.txt"},
			[]string{"https://files.example.test/a/boceto.png", ""},
			false,
		},
		{
			"json object without name is skipped",
			`[{"url":""}]`,
			nil, nil, false,
		},
		{
			"link list names the file",
			"[https://files.example.test/d/plano.pdf?sig=1, https://files.example.test/d/]",
			[]string{"plano.pdf", "https://files.example.test/d/"},
			[]string{"https://files.example.test/d/plano.pdf?sig=1", "https://files.example.test/d/"},
			false,
		},
		{"plain names", "[acta.docx]", []string{"acta.docx"}, []string{""}, false},
		{"broken json", `[{"title":`, nil, nil, true},
	}
	for _, c := range cases {
		got, err := parseAttachments(c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, want error %v", c.name, err, c.wantErr)
			continue
		}
		var names, urls []string
		for _, a := range got {
			names = append(names, a.Name)
			urls = append(urls, a.URL)
		}
		if !reflect.DeepEqual(names, c.wantNames) || !reflect.DeepEqual(urls, c.wantURLs) {
			t.Errorf("%s: names %q urls %q, want %q %q", c.name, names, urls, c.wantNames, c.wantURLs)
		}
	}
}

func TestParseComments(t *testing.T) {
	in := `[{"author":"Luis Demo","text":"Revisar colores","date":"1767225600000"},` +
		`{"user":"Ana Ejemplo","body":"Hecho","created":"2026-01-03 10:00"},` +
		`{"author":"","text":"sin fecha","date":"no es fecha"}]`
	got, err := parseComments(in)
	if err != nil {
		t.Fatalf("parseComments: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d comments, want 3", len(got))
	}
	if got[0].AuthorRef != "Luis Demo" || got[0].Body != "Revisar colores" {
		t.Errorf("first comment = %+v", got[0])
	}
	if want := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC); got[0].Created == nil || !got[0].Created.Equal(want) {
		t.Errorf("first comment created = %v, want %v", got[0].Created, want)
	}
	if got[1].AuthorRef != "Ana Ejemplo" || got[1].Body != "Hecho" || got[1].Created == nil {
		t.Errorf("second comment = %+v", got[1])
	}
	if got[2].Created != nil || got[2].AuthorRef != "" {
		t.Errorf("third comment = %+v, want no date and no author", got[2])
	}
}

func TestParseCommentsEmptyAndBroken(t *testing.T) {
	if got, err := parseComments(""); err != nil || got != nil {
		t.Errorf("empty cell = %v, %v", got, err)
	}
	if _, err := parseComments("Luis: revisar"); err == nil {
		t.Error("plain text comments must be reported as unreadable")
	}
}
