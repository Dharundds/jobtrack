package gmail

import (
	"encoding/base64"
	"strings"
	"testing"

	"google.golang.org/api/gmail/v1"
)

func textPart(mimeType, body string) *gmail.MessagePart {
	return &gmail.MessagePart{
		MimeType: mimeType,
		Body:     &gmail.MessagePartBody{Data: base64.URLEncoding.EncodeToString([]byte(body))},
	}
}

func container(mimeType string, parts ...*gmail.MessagePart) *gmail.MessagePart {
	return &gmail.MessagePart{MimeType: mimeType, Body: &gmail.MessagePartBody{}, Parts: parts}
}

// Most applicant tracking systems wrap the text in multipart/mixed or /related.
func TestExtractBody_nestedMultipart(t *testing.T) {
	html := "<html><body><p>Unfortunately we will not be moving forward.</p></body></html>"
	cases := map[string]*gmail.MessagePart{
		"html only, nested": container("multipart/mixed", container("multipart/alternative", textPart("text/html", html))),
		"plain and html, nested": container("multipart/mixed", container("multipart/alternative",
			textPart("text/plain", "Unfortunately we will not be moving forward."), textPart("text/html", html))),
		"related around html": container("multipart/related", textPart("text/html", html), &gmail.MessagePart{MimeType: "image/png"}),
		"three levels": container("multipart/mixed", container("multipart/related", container("multipart/alternative", textPart("text/html", html)))),
	}
	for name, part := range cases {
		got, _ := extractBody(part)
		if !strings.Contains(got, "will not be moving forward") {
			t.Errorf("%s: body = %q", name, got)
		}
		if strings.Contains(got, "<p>") {
			t.Errorf("%s: html not converted: %q", name, got)
		}
	}
}
