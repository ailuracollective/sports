package outbox_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
)

func TestValidateRequest(t *testing.T) {
	tests := []struct {
		name    string
		req     outbox.Request
		wantErr error
	}{
		{
			name: "valid without key",
			req:  outbox.Request{Message: testMessage()},
		},
		{
			name: "valid with key",
			req:  outbox.Request{Message: testMessage(), Key: "reset:ada@example.com:token"},
		},
		{
			name: "key at the limit",
			req:  outbox.Request{Message: testMessage(), Key: strings.Repeat("k", outbox.MaxDedupeKeyLength)},
		},
		{
			name: "padded key whose trimmed form fits",
			req:  outbox.Request{Message: testMessage(), Key: strings.Repeat(" ", 120) + "reset"},
		},
		{
			name:    "invalid message",
			req:     outbox.Request{Message: testMessageWithNoRecipient()},
			wantErr: outbox.ErrInvalidRequest,
		},
		{
			name:    "key too long",
			req:     outbox.Request{Message: testMessage(), Key: strings.Repeat("k", outbox.MaxDedupeKeyLength+1)},
			wantErr: outbox.ErrInvalidRequest,
		},
		{
			name:    "key with a control character",
			req:     outbox.Request{Message: testMessage(), Key: "reset\ninjected"},
			wantErr: outbox.ErrInvalidRequest,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := outbox.ValidateRequest(test.req)
			if test.wantErr == nil {
				if err != nil {
					t.Fatalf("ValidateRequest() error = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("ValidateRequest() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func testMessageWithNoRecipient() mail.Message {
	msg := testMessage()
	msg.To = nil
	return msg
}
