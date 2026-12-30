package mail

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	testCode    = "A1B2C3"
	testWebLink = "https://example.com/en/enroll#token:opaque"

	testCredential = "pbdf.sidn-pbdf.email"
)

var templateFiles = []string{"templates/email_en.html", "templates/email_nl.html"}

func TestRenderHTMLtemplateWithoutAppLink(t *testing.T) {
	for _, file := range templateFiles {
		t.Run(file, func(t *testing.T) {
			body, err := RenderHTMLtemplate(file, testWebLink, "", testCredential, testCode)
			require.NoError(t, err)

			require.Contains(t, body, "<strong>"+testCode+"</strong>")
			require.Contains(t, body, `href="`+testWebLink+`"`)
			require.NotContains(t, body, "Open Yivi")
			require.NotContains(t, body, "#code=")
		})
	}
}

// The code is only in the link: on a device without the app, open.yivi.app shows it.
func TestRenderHTMLtemplateWithAppLink(t *testing.T) {
	for _, file := range templateFiles {
		t.Run(file, func(t *testing.T) {
			body, err := RenderHTMLtemplate(file, testWebLink, "https://open.yivi.app/-/email", testCredential, testCode)
			require.NoError(t, err)

			require.Contains(t, body, `href="https://open.yivi.app/-/email#code=A1B2C3&amp;credential=pbdf.sidn-pbdf.email">Open Yivi</a>`)
			require.Contains(t, body, ">https://open.yivi.app/-/email#code=A1B2C3&amp;credential=pbdf.sidn-pbdf.email</a>")
			require.NotContains(t, body, "<strong>"+testCode+"</strong>")
			require.NotContains(t, body, testWebLink)
		})
	}
}

func TestRenderHTMLtemplateAppLinkEscapesCode(t *testing.T) {
	body, err := RenderHTMLtemplate("templates/email_en.html", testWebLink, "https://open.yivi.app/-/email", testCredential, `a&b"c`)
	require.NoError(t, err)
	require.Contains(t, body, `href="https://open.yivi.app/-/email#code=a%26b%22c&amp;credential=pbdf.sidn-pbdf.email"`)
}
