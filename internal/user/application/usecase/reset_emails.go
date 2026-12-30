package usecase

import (
	"html"
	"net/url"
	"strings"

	"github.com/jhonsferg/corelog/internal/platform/mailer"
)

// resetEmail builds the password reset message. The link carries the token in the query string of the
// frontend route /reset-password.
func resetEmail(to, name, baseURL, token string) mailer.Message {
	link := actionLink(baseURL, "/reset-password", token)
	greeting := greetingFor(name)
	text := greeting + "\n\n" +
		"We received a request to reset the password of your CoreLog account.\n" +
		"Use this link within the next hour:\n\n" + link + "\n\n" +
		"If it was not you, ignore this message: your password will not change.\n"
	page := "<p>" + html.EscapeString(greeting) + "</p>" +
		"<p>We received a request to reset the password of your CoreLog account.</p>" +
		"<p><a href=\"" + html.EscapeString(link) + "\">Reset my password</a> (valid for one hour)</p>" +
		"<p>If it was not you, ignore this message: your password will not change.</p>"
	return mailer.Message{To: to, Subject: "Reset your CoreLog password", Text: text, HTML: page}
}

// verificationEmail builds the email verification message (frontend route /verify-email).
func verificationEmail(to, name, baseURL, token string) mailer.Message {
	link := actionLink(baseURL, "/verify-email", token)
	greeting := greetingFor(name)
	text := greeting + "\n\n" +
		"Confirm your email address to finish setting up your CoreLog account:\n\n" + link + "\n\n" +
		"The link is valid for 24 hours. If you did not create the account, ignore this message.\n"
	page := "<p>" + html.EscapeString(greeting) + "</p>" +
		"<p>Confirm your email address to finish setting up your CoreLog account.</p>" +
		"<p><a href=\"" + html.EscapeString(link) + "\">Verify my email</a> (valid for 24 hours)</p>" +
		"<p>If you did not create the account, ignore this message.</p>"
	return mailer.Message{To: to, Subject: "Verify your CoreLog email", Text: text, HTML: page}
}

func greetingFor(name string) string {
	if name = strings.TrimSpace(name); name != "" {
		return "Hello " + name + ","
	}
	return "Hello,"
}

func actionLink(baseURL, path, token string) string {
	return strings.TrimRight(baseURL, "/") + path + "?token=" + url.QueryEscape(token)
}
