package mail

import (
	"bytes"
	"net/url"
	"text/template"
)

// RenderHTMLtemplate renders the verification e-mail. With a non-empty
// appLinkURL the e-mail gets an "Open Yivi" button to that address instead of
// the code and the website link. The code goes in the fragment of the button's
// link, which browsers do not send to the server, so it stays out of logs.
func RenderHTMLtemplate(dir string, link string, appLinkURL string, token string) (string, error) {

	tmpl, err := template.ParseFiles(dir)
	if err != nil {
		return "", err
	}
	appLink := ""
	if appLinkURL != "" {
		appLink = appLinkURL + "#code=" + url.QueryEscape(token)
	}
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, map[string]any{
		"Link":    link,
		"AppLink": appLink,
		"Token":   token,
	})
	if err != nil {
		return "", err
	}

	return buf.String(), nil

}
