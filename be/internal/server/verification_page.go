package server

import (
	"context"
	"html/template"
	"net/http"

	"aitourguide/internal/traveler"
)

// The Verification Link opens in a browser, not in the app, so it gets a page
// instead of JSON. English only until the page is translated (#25).

type htmlPage struct {
	status      int
	Title, Text string
}

var verificationPages = map[traveler.VerifyEmailOutcome]htmlPage{
	traveler.EmailVerified: {http.StatusOK, "Email verified",
		"Your email is verified. Go back to the AI Tour Guide app to continue."},
	traveler.VerificationLinkUsed: {http.StatusConflict, "Link already used",
		"This link has already been used, so your email is verified. Go back to the AI Tour Guide app to continue."},
	traveler.VerificationLinkExpired: {http.StatusGone, "Link expired",
		"This link has expired, or a newer one was sent. Open the AI Tour Guide app to send a new link."},
}

var pageTemplate = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} · AI Tour Guide</title>
<style>
body { margin: 0; padding: 48px 20px; font: 17px/1.5 system-ui, sans-serif; color: #1c1917; background: #faf8f5; }
main { max-width: 32rem; margin: 0 auto; }
h1 { font-size: 1.5rem; margin: 0 0 12px; }
</style>
</head>
<body>
<main>
<h1>{{.Title}}</h1>
<p>{{.Text}}</p>
</main>
</body>
</html>
`))

func verificationPage(fn func(context.Context, string) (traveler.VerifyEmailOutcome, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		outcome, err := fn(r.Context(), r.PathValue("secret"))
		if err != nil {
			writeError(w, r, err)
			return
		}
		p := verificationPages[outcome]
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(p.status)
		_ = pageTemplate.Execute(w, p)
	}
}
