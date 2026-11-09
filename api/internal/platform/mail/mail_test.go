package mail

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func validMessage() Message {
	return Message{
		From:    Address{Email: "no-reply@example.com"},
		To:      []Address{{Name: "Ada Lovelace", Email: "ada@example.com"}},
		Subject: "Reset your Sports password",
		Text:    "Open the link to choose a new password.",
	}
}

func TestValidateMessageAcceptsValidMessages(t *testing.T) {
	htmlOnly := validMessage()
	htmlOnly.Text = ""
	htmlOnly.HTML = "<p>Open the link</p>"

	withRecipients := validMessage()
	withRecipients.Cc = []Address{{Email: "ops@example.com"}}
	withRecipients.Bcc = []Address{{Email: "audit@example.com"}}
	withRecipients.Attachments = []Attachment{{
		Filename:    "reset.txt",
		ContentType: "text/plain",
		Data:        []byte("token"),
	}}

	for name, msg := range map[string]Message{
		"plain text":     validMessage(),
		"html only":      htmlOnly,
		"cc, bcc, files": withRecipients,
	} {
		t.Run(name, func(t *testing.T) {
			if err := ValidateMessage(msg); err != nil {
				t.Fatalf("ValidateMessage() error = %v, want nil", err)
			}
		})
	}
}

func TestValidateMessageRejectsInvalidMessages(t *testing.T) {
	tooManyRecipients := validMessage()
	for i := 0; i <= MaxRecipients; i++ {
		tooManyRecipients.To = append(tooManyRecipients.To, Address{Email: fmt.Sprintf("user%d@example.com", i)})
	}

	tooManyAttachments := validMessage()
	for i := 0; i <= MaxAttachments; i++ {
		tooManyAttachments.Attachments = append(tooManyAttachments.Attachments, Attachment{Filename: fmt.Sprintf("f%d.txt", i)})
	}

	oversizedAttachment := validMessage()
	oversizedAttachment.Attachments = []Attachment{{
		Filename: "big.bin",
		Data:     make([]byte, MaxAttachmentBytes+1),
	}}

	oversizedTotal := validMessage()
	for i := 0; i < 3; i++ {
		oversizedTotal.Attachments = append(oversizedTotal.Attachments, Attachment{
			Filename: fmt.Sprintf("part%d.bin", i),
			Data:     make([]byte, MaxAttachmentBytes-(1<<20)),
		})
	}

	cases := []struct {
		name string
		msg  Message
		want string
	}{
		{
			name: "missing sender",
			msg: func() Message {
				msg := validMessage()
				msg.From = Address{}
				return msg
			}(),
			want: "from: address is required",
		},
		{
			name: "sender with a display name in the address",
			msg: func() Message {
				msg := validMessage()
				msg.From.Email = "Sports <no-reply@example.com>"
				return msg
			}(),
			want: "is not a bare email address",
		},
		{
			name: "no recipients",
			msg: func() Message {
				msg := validMessage()
				msg.To = nil
				return msg
			}(),
			want: "at least one recipient is required",
		},
		{
			name: "too many recipients",
			msg:  tooManyRecipients,
			want: "recipients exceed the limit",
		},
		{
			name: "invalid recipient",
			msg: func() Message {
				msg := validMessage()
				msg.To = []Address{{Email: "not-an-address"}}
				return msg
			}(),
			want: "to[0]",
		},
		{
			name: "header injection in a display name",
			msg: func() Message {
				msg := validMessage()
				msg.To[0].Name = "Ada\r\nBcc: attacker@example.com"
				return msg
			}(),
			want: "display name contains a control character",
		},
		{
			name: "header injection in the subject",
			msg: func() Message {
				msg := validMessage()
				msg.Subject = "Hello\nBcc: attacker@example.com"
				return msg
			}(),
			want: "subject contains a control character",
		},
		{
			name: "subject too long",
			msg: func() Message {
				msg := validMessage()
				msg.Subject = strings.Repeat("a", MaxSubjectLength+1)
				return msg
			}(),
			want: "subject is longer than",
		},
		{
			name: "no body",
			msg: func() Message {
				msg := validMessage()
				msg.Text = ""
				return msg
			}(),
			want: "a text or html body is required",
		},
		{
			name: "too many attachments",
			msg:  tooManyAttachments,
			want: "attachments exceed the limit",
		},
		{
			name: "attachment without a filename",
			msg: func() Message {
				msg := validMessage()
				msg.Attachments = []Attachment{{Data: []byte("x")}}
				return msg
			}(),
			want: "filename is required",
		},
		{
			name: "attachment filename with a control character",
			msg: func() Message {
				msg := validMessage()
				msg.Attachments = []Attachment{{Filename: "a\r\nb.txt"}}
				return msg
			}(),
			want: "filename contains a control character",
		},
		{
			name: "attachment with a malformed content type",
			msg: func() Message {
				msg := validMessage()
				msg.Attachments = []Attachment{{Filename: "a.bin", ContentType: "not a type"}}
				return msg
			}(),
			want: "is not type/subtype",
		},
		{
			name: "attachment too large",
			msg:  oversizedAttachment,
			want: "data is larger than",
		},
		{
			name: "attachments too large in total",
			msg:  oversizedTotal,
			want: "attachments total more than",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateMessage(tc.msg)
			if err == nil {
				t.Fatal("ValidateMessage() error = nil, want an error")
			}
			if !errors.Is(err, ErrInvalidMessage) {
				t.Errorf("error = %v, want ErrInvalidMessage", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to mention %q", err, tc.want)
			}
		})
	}
}

func TestParseAddress(t *testing.T) {
	cases := map[string]struct {
		value string
		want  Address
	}{
		"bare":   {"ada@example.com", Address{Email: "ada@example.com"}},
		"named":  {"Ada Lovelace <ada@example.com>", Address{Name: "Ada Lovelace", Email: "ada@example.com"}},
		"spaced": {"  ada@example.com  ", Address{Email: "ada@example.com"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := ParseAddress(tc.value)
			if err != nil {
				t.Fatalf("ParseAddress() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("ParseAddress() = %+v, want %+v", got, tc.want)
			}
		})
	}

	if _, err := ParseAddress("not-an-address"); err == nil {
		t.Error("ParseAddress(invalid) error = nil, want an error")
	}
}

func TestAddressString(t *testing.T) {
	if got, want := (Address{Email: "ada@example.com"}).String(), "ada@example.com"; got != want {
		t.Errorf("bare address = %q, want %q", got, want)
	}
	if got, want := (Address{Name: "Ada, the first", Email: "ada@example.com"}).String(), `"Ada, the first" <ada@example.com>`; got != want {
		t.Errorf("named address = %q, want %q", got, want)
	}
}

func TestSafeNameDropsNamesWithControlCharacters(t *testing.T) {
	cases := []struct{ name, want string }{
		{"Ada Lovelace", "Ada Lovelace"},
		{"", ""},
		{"Ada\r\nBcc: attacker@example.com", ""},
	}
	for _, tc := range cases {
		if got := SafeName(tc.name); got != tc.want {
			t.Errorf("SafeName(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestIsUnavailable(t *testing.T) {
	retryable := fmt.Errorf("smtp: %w", ErrUnavailable)
	if !IsUnavailable(retryable) {
		t.Error("IsUnavailable() = false, want true for a wrapped ErrUnavailable")
	}
	for name, err := range map[string]error{
		"invalid":   ErrInvalidMessage,
		"rejected":  ErrRejected,
		"cancelled": context.Canceled,
		"other":     errors.New("boom"),
	} {
		if IsUnavailable(err) {
			t.Errorf("IsUnavailable(%s) = true, want false", name)
		}
	}
}
