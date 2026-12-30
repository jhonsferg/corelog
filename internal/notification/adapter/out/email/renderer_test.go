package email

import (
	"strings"
	"testing"

	"github.com/jhonsferg/corelog/internal/notification/application/port"
	"github.com/jhonsferg/corelog/internal/notification/domain"
)

func TestNoticeGolden(t *testing.T) {
	got := NewRenderer().Notice(port.Email{
		Event: domain.EventIssueTransitioned, Greeting: "Luis", IssueKey: "WEB-7", Summary: "Broken page", ActorName: "Ana",
		Detail: "Open -> Done", Link: "https://app.example.test/browse/WEB-7", Preference: "https://app.example.test/profile/notifications",
	})
	if got.Subject != "[WEB-7] Ana changed the status of an issue: Broken page" {
		t.Fatalf("subject %q", got.Subject)
	}
	wantText := "Hello Luis,\n\nAna changed the status of an issue\nWEB-7 Broken page\nOpen -> Done\n\n" +
		"View in CoreLog: https://app.example.test/browse/WEB-7\n" +
		"\n--\nYou receive this email because of your notification preferences. You can change them at: https://app.example.test/profile/notifications\n"
	if got.Text != wantText {
		t.Fatalf("text:\n%q\nwant:\n%q", got.Text, wantText)
	}
	for _, fragment := range []string{
		`<html lang="en">`, "Hello Luis,", "<strong>Ana changed the status of an issue</strong>", ">WEB-7</span> Broken page",
		"Open -&gt; Done", `href="https://app.example.test/browse/WEB-7"`, "View in CoreLog", `href="https://app.example.test/profile/notifications"`,
	} {
		if !strings.Contains(got.HTML, fragment) {
			t.Errorf("HTML lacks %q", fragment)
		}
	}
}

func TestEveryEventRendersAKeyedSubject(t *testing.T) {
	for _, event := range domain.AllEvents {
		out := NewRenderer().Notice(port.Email{Event: event, IssueKey: "K-1", Summary: "s", ActorName: "Ana", Link: "https://x.test/browse/K-1", Preference: "https://x.test/p"})
		if !strings.HasPrefix(out.Subject, "[K-1] ") || out.Text == "" || out.HTML == "" {
			t.Errorf("%s: %+v", event, out.Subject)
		}
	}
}

func TestUserControlledValuesAreEscapedAndNeverBreakHeaders(t *testing.T) {
	out := NewRenderer().Notice(port.Email{
		Event: domain.EventIssueCommented, Greeting: `<script>alert(1)</script>`, IssueKey: "WEB-1",
		Summary: "Hello\r\nBcc: victima@example.test <img src=x onerror=alert(1)>", ActorName: "Ana\nBcc: x@y.z", Detail: `"quoted" & <b>bold</b>`,
		Link: "javascript:alert(1)", Preference: "https://x.test/p",
	})
	if strings.ContainsAny(out.Subject, "\r\n") {
		t.Fatalf("subject has a line break: %q", out.Subject)
	}
	for _, bad := range []string{"<script>", "<img", "<b>bold</b>", "javascript:"} {
		if strings.Contains(out.HTML, bad) {
			t.Errorf("HTML contains unescaped %q", bad)
		}
	}
	for _, good := range []string{"&lt;script&gt;", "&lt;img src=x onerror=alert(1)&gt;", "&amp;", "&lt;b&gt;bold&lt;/b&gt;"} {
		if !strings.Contains(out.HTML, good) {
			t.Errorf("HTML lacks escaped %q", good)
		}
	}
}

func TestDigestAndFilterMessages(t *testing.T) {
	lines := []port.EmailLine{
		{Label: "WEB-1", Text: "One <i>x</i>", Detail: "Ana created an issue", Link: "https://x.test/browse/WEB-1"},
		{Label: "WEB-2", Text: "Two", Link: "https://x.test/browse/WEB-2"},
	}
	digest := NewRenderer().Digest(port.Email{Greeting: "Luis", Lines: lines, Total: 5, Preference: "https://x.test/p"})
	if digest.Subject != "Daily digest: 5 updates" || !strings.Contains(digest.Text, "* WEB-1 - One <i>x</i> (Ana created an issue)") || !strings.Contains(digest.Text, "... and 3 more") {
		t.Fatalf("digest text:\n%s", digest.Text)
	}
	if strings.Contains(digest.HTML, "<i>x</i>") || !strings.Contains(digest.HTML, "and 3 more") {
		t.Fatal("digest HTML not escaped or missing the remainder")
	}
	one := NewRenderer().Digest(port.Email{Lines: lines[:1], Total: 1})
	if one.Subject != "Daily digest: 1 update" || !strings.HasPrefix(one.Text, "Hello,") {
		t.Fatalf("single digest %q", one.Subject)
	}

	filter := NewRenderer().FilterSubscription(port.Email{Greeting: "Luis", FilterName: "My open ones", Lines: lines, Total: 2, Link: "https://x.test/issues?filter=1", Preference: "https://x.test/p"})
	if filter.Subject != `Filter "My open ones": 2 issues` || !strings.Contains(filter.HTML, "Open the filter") {
		t.Fatalf("filter subject %q", filter.Subject)
	}
	single := NewRenderer().FilterSubscription(port.Email{FilterName: "F", Lines: lines[:1], Total: 1})
	if single.Subject != `Filter "F": 1 issue` {
		t.Fatalf("single filter %q", single.Subject)
	}
}
