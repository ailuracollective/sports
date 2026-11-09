// Package mail defines the provider-neutral mail transport contract shared by
// the API slices.
//
// Business code depends on Transport, never on an SMTP client. The SMTP
// implementation lives in the mail/smtp subpackage so the provider can be
// replaced without touching features. A Transport performs one send attempt:
// queuing, retries, templates and bounce handling are separate concerns and are
// deliberately out of scope. A nil error only means the provider accepted the
// message for delivery; it never proves the message reached an inbox.
package mail

import (
	"context"
	"errors"
	"fmt"
	netmail "net/mail"
	"regexp"
	"strings"
)

// Limits keep one message within what SMTP and providers accept.
const (
	// MaxAddressLength bounds one bare address, per RFC 5321.
	MaxAddressLength = 254
	// MaxDisplayNameLength bounds one display name in bytes.
	MaxDisplayNameLength = 256
	// MaxSubjectLength bounds the Subject header, per RFC 5322.
	MaxSubjectLength = 998
	// MaxRecipients bounds To, Cc and Bcc combined.
	MaxRecipients = 100
	// MaxAttachments bounds the number of attachments.
	MaxAttachments = 20
	// MaxAttachmentBytes bounds one attachment.
	MaxAttachmentBytes = 10 << 20
	// MaxTotalAttachmentBytes bounds all attachments of one message.
	MaxTotalAttachmentBytes = 25 << 20
	// MaxAttachmentNameLength bounds one attachment filename.
	MaxAttachmentNameLength = 255
)

var (
	// ErrInvalidMessage reports a message the contract rejects before any
	// provider is contacted. It is a programming error, not an outage.
	ErrInvalidMessage = errors.New("mail: invalid message")
	// ErrUnavailable reports that the transport could not reach or complete the
	// exchange with the provider. Retrying may succeed.
	ErrUnavailable = errors.New("mail: unavailable")
	// ErrRejected reports that the provider refused the message permanently, for
	// example an unknown recipient or rejected credentials. Retrying the same
	// message fails the same way.
	ErrRejected = errors.New("mail: rejected")
)

// Address is one sender or recipient. Name is an optional display name; Email
// is the bare address, without the display name.
type Address struct {
	Name  string
	Email string
}

// String renders the address as "Name <email>", or the bare email when Name is
// empty.
func (a Address) String() string {
	if a.Name == "" {
		return a.Email
	}
	return (&netmail.Address{Name: a.Name, Address: a.Email}).String()
}

// Attachment is one file attached to a message. ContentType is an optional
// "type/subtype" MIME type; an empty value lets the provider infer one.
type Attachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

// Message is one provider-neutral email. Text and HTML are both optional, but at
// least one body is required. To, Cc and Bcc are the recipients; the transport
// decides how they appear in the envelope and headers.
type Message struct {
	From        Address
	To          []Address
	Cc          []Address
	Bcc         []Address
	Subject     string
	Text        string
	HTML        string
	Attachments []Attachment
}

// Result reports what a Transport observed. A zero Result is valid when the
// provider exposes nothing, and no Result field implies confirmed inbox
// delivery.
type Result struct {
	// MessageID is the provider-assigned identifier, empty when the provider
	// does not return one.
	MessageID string
}

// Transport sends messages through one provider. Implementations must be safe
// for concurrent use by multiple goroutines.
//
// Send validates msg first: an invalid message returns ErrInvalidMessage
// without contacting the provider. Provider failures wrap ErrUnavailable when a
// retry may succeed and ErrRejected when it cannot. A cancelled or expired
// context returns an error matching ctx.Err().
type Transport interface {
	Send(ctx context.Context, msg Message) (Result, error)
}

// ValidateMessage reports the first rule msg violates as an error wrapping
// ErrInvalidMessage. It is deterministic: the same message always fails the same
// way, so callers may treat the error as a programming error.
func ValidateMessage(msg Message) error {
	if err := validateAddress("from", msg.From); err != nil {
		return err
	}

	recipients := len(msg.To) + len(msg.Cc) + len(msg.Bcc)
	switch {
	case recipients == 0:
		return invalidf("at least one recipient is required")
	case recipients > MaxRecipients:
		return invalidf("%d recipients exceed the limit of %d", recipients, MaxRecipients)
	}

	for _, group := range []struct {
		field     string
		addresses []Address
	}{
		{"to", msg.To},
		{"cc", msg.Cc},
		{"bcc", msg.Bcc},
	} {
		for i, address := range group.addresses {
			if err := validateAddress(fmt.Sprintf("%s[%d]", group.field, i), address); err != nil {
				return err
			}
		}
	}

	switch {
	case len(msg.Subject) > MaxSubjectLength:
		return invalidf("subject is longer than %d bytes", MaxSubjectLength)
	case hasControl(msg.Subject):
		return invalidf("subject contains a control character")
	case msg.Text == "" && msg.HTML == "":
		return invalidf("a text or html body is required")
	case len(msg.Attachments) > MaxAttachments:
		return invalidf("%d attachments exceed the limit of %d", len(msg.Attachments), MaxAttachments)
	}

	total := 0
	for i, attachment := range msg.Attachments {
		field := fmt.Sprintf("attachments[%d]", i)
		switch {
		case attachment.Filename == "":
			return invalidf("%s: filename is required", field)
		case len(attachment.Filename) > MaxAttachmentNameLength:
			return invalidf("%s: filename is longer than %d bytes", field, MaxAttachmentNameLength)
		case hasControl(attachment.Filename):
			return invalidf("%s: filename contains a control character", field)
		case attachment.ContentType != "" && !contentTypePattern.MatchString(attachment.ContentType):
			return invalidf("%s: content type %q is not type/subtype", field, attachment.ContentType)
		case len(attachment.Data) > MaxAttachmentBytes:
			return invalidf("%s: data is larger than %d bytes", field, MaxAttachmentBytes)
		}
		total += len(attachment.Data)
	}
	if total > MaxTotalAttachmentBytes {
		return invalidf("attachments total more than %d bytes", MaxTotalAttachmentBytes)
	}
	return nil
}

// ParseAddress parses one address in "Name <email>" or bare form. It rejects
// values that do not parse, so a configuration typo fails at startup.
func ParseAddress(value string) (Address, error) {
	parsed, err := netmail.ParseAddress(strings.TrimSpace(value))
	if err != nil {
		return Address{}, fmt.Errorf("mail: %q is not a valid address", value)
	}
	return Address{Name: parsed.Name, Email: parsed.Address}, nil
}

// IsUnavailable reports whether err is a transport failure that a retry may fix.
// Invalid messages, rejected messages and context errors are deliberately
// excluded.
func IsUnavailable(err error) bool {
	return errors.Is(err, ErrUnavailable)
}

// SafeName returns name unless it contains a control character, in which case
// it returns "". A display name is user input and must not break out of its
// header; dropping the name keeps the message deliverable instead of failing
// validation.
func SafeName(name string) string {
	if hasControl(name) {
		return ""
	}
	return name
}

func validateAddress(field string, address Address) error {
	switch {
	case address.Email == "":
		return invalidf("%s: address is required", field)
	case len(address.Email) > MaxAddressLength:
		return invalidf("%s: address is longer than %d bytes", field, MaxAddressLength)
	case len(address.Name) > MaxDisplayNameLength:
		return invalidf("%s: display name is longer than %d bytes", field, MaxDisplayNameLength)
	case hasControl(address.Name):
		return invalidf("%s: display name contains a control character", field)
	}

	parsed, err := netmail.ParseAddress(address.Email)
	if err != nil || parsed.Address != address.Email || !strings.Contains(address.Email, "@") {
		return invalidf("%s: %q is not a bare email address", field, address.Email)
	}
	return nil
}

// hasControl reports bytes that would let a value break out of its header: any
// C0 control except a tab, plus DEL.
func hasControl(value string) bool {
	for _, r := range value {
		if (r < 0x20 && r != '\t') || r == 0x7f {
			return true
		}
	}
	return false
}

func invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidMessage, fmt.Sprintf(format, args...))
}

var contentTypePattern = regexp.MustCompile(`^[A-Za-z0-9!#$&^_.+-]+/[A-Za-z0-9!#$&^_.+-]+$`)
