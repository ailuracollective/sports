package smtp

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/mail"
)

type serverOptions struct {
	// rcptReply answers RCPT TO; the default accepts every recipient.
	rcptReply string
	// stallGreeting accepts the connection but never sends the 220 greeting,
	// which exercises timeouts and cancellation.
	stallGreeting bool
}

// testServer is a minimal plaintext SMTP server: it accepts every sender, uses
// one configurable reply for recipients, and records each DATA payload.
type testServer struct {
	options serverOptions
	ln      net.Listener
	wg      sync.WaitGroup

	mu          sync.Mutex
	connections int
	conns       map[net.Conn]struct{}
	messages    []string
	recipients  []string
}

func startTestServer(t *testing.T, options serverOptions) *testServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	if options.rcptReply == "" {
		options.rcptReply = "250 OK"
	}

	server := &testServer{options: options, ln: ln, conns: map[net.Conn]struct{}{}}
	server.wg.Add(1)
	go server.accept()
	t.Cleanup(func() {
		// Close open sessions first: a stalled exchange would otherwise keep the
		// goroutine blocked and the cleanup waiting forever.
		_ = ln.Close()
		server.mu.Lock()
		for conn := range server.conns {
			_ = conn.Close()
		}
		server.mu.Unlock()
		server.wg.Wait()
	})
	return server
}

func (s *testServer) accept() {
	defer s.wg.Done()
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		s.connections++
		s.conns[conn] = struct{}{}
		s.mu.Unlock()

		s.wg.Add(1)
		go s.serve(conn)
	}
}

func (s *testServer) serve(conn net.Conn) {
	defer s.wg.Done()
	defer func() {
		s.mu.Lock()
		delete(s.conns, conn)
		s.mu.Unlock()
		_ = conn.Close()
	}()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)
	send := func(line string) bool {
		if _, err := writer.WriteString(line + "\r\n"); err != nil {
			return false
		}
		return writer.Flush() == nil
	}

	if s.options.stallGreeting {
		_, _ = io.Copy(io.Discard, reader)
		return
	}
	if !send("220 test.local ESMTP") {
		return
	}

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		command := strings.ToUpper(line)

		switch {
		case strings.HasPrefix(command, "EHLO"), strings.HasPrefix(command, "HELO"):
			if !send("250-test.local") || !send("250 OK") {
				return
			}
		case strings.HasPrefix(command, "MAIL FROM"):
			if !send("250 OK") {
				return
			}
		case strings.HasPrefix(command, "RCPT TO"):
			s.mu.Lock()
			s.recipients = append(s.recipients, envelopeAddress(line))
			s.mu.Unlock()
			if !send(s.options.rcptReply) {
				return
			}
		case command == "DATA":
			if !send("354 End data with <CR><LF>.<CR><LF>") {
				return
			}
			var body strings.Builder
			for {
				data, err := reader.ReadString('\n')
				if err != nil {
					return
				}
				if data == ".\r\n" {
					break
				}
				body.WriteString(strings.TrimSuffix(data, "\r\n"))
				body.WriteString("\n")
			}
			s.mu.Lock()
			s.messages = append(s.messages, body.String())
			s.mu.Unlock()
			if !send("250 OK queued") {
				return
			}
		case command == "QUIT":
			send("221 Bye")
			return
		default:
			if !send("250 OK") {
				return
			}
		}
	}
}

func (s *testServer) captured() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.messages...)
}

func (s *testServer) dials() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.connections
}

func (s *testServer) envelopeRecipients() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.recipients...)
}

// envelopeAddress extracts the address from "RCPT TO:<address>".
func envelopeAddress(line string) string {
	start := strings.IndexByte(line, '<')
	end := strings.LastIndexByte(line, '>')
	if start < 0 || end <= start {
		return ""
	}
	return line[start+1 : end]
}

func newTransport(t *testing.T, server *testServer, timeout time.Duration) *Transport {
	t.Helper()
	host, portText, err := net.SplitHostPort(server.ln.Addr().String())
	if err != nil {
		t.Fatalf("split server address: %v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("parse server port: %v", err)
	}
	transport, err := New(Config{Host: host, Port: port, Timeout: timeout})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return transport
}

func plainTextMessage() mail.Message {
	return mail.Message{
		From:    mail.Address{Name: "Sports", Email: "no-reply@example.com"},
		To:      []mail.Address{{Name: "Ada Lovelace", Email: "ada@example.com"}},
		Subject: "Reset your Sports password",
		Text:    "Open the link to choose a new password.",
	}
}

func TestSendDeliversPlainText(t *testing.T) {
	server := startTestServer(t, serverOptions{})
	transport := newTransport(t, server, time.Second)

	if _, err := transport.Send(context.Background(), plainTextMessage()); err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	captured := server.captured()
	if len(captured) != 1 {
		t.Fatalf("server captured %d messages, want 1", len(captured))
	}
	for _, want := range []string{
		"Subject: Reset your Sports password",
		"ada@example.com",
		"Open the link to choose a new password.",
	} {
		if !strings.Contains(captured[0], want) {
			t.Errorf("message does not contain %q:\n%s", want, captured[0])
		}
	}
}

func TestSendDeliversHTMLAlternativeAndAttachment(t *testing.T) {
	server := startTestServer(t, serverOptions{})
	transport := newTransport(t, server, time.Second)

	msg := plainTextMessage()
	msg.HTML = "<p>Open the link</p>"
	msg.Attachments = []mail.Attachment{{
		Filename:    "report.pdf",
		ContentType: "application/pdf",
		Data:        []byte("%PDF-1.4 fake"),
	}}

	if _, err := transport.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	captured := server.captured()
	if len(captured) != 1 {
		t.Fatalf("server captured %d messages, want 1", len(captured))
	}
	for _, want := range []string{
		"text/html",
		"<p>Open the link</p>",
		"application/pdf",
		"report.pdf",
	} {
		if !strings.Contains(captured[0], want) {
			t.Errorf("message does not contain %q:\n%s", want, captured[0])
		}
	}
}

func TestSendKeepsBccOutOfTheHeaders(t *testing.T) {
	server := startTestServer(t, serverOptions{})
	transport := newTransport(t, server, time.Second)

	msg := plainTextMessage()
	msg.Bcc = []mail.Address{{Email: "audit@example.com"}}
	if _, err := transport.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	recipients := server.envelopeRecipients()
	for _, want := range []string{"ada@example.com", "audit@example.com"} {
		if !slices.Contains(recipients, want) {
			t.Errorf("envelope recipients = %v, want %q", recipients, want)
		}
	}
	if captured := server.captured(); strings.Contains(captured[0], "audit@example.com") {
		t.Errorf("headers carry the Bcc address:\n%s", captured[0])
	}
}

func TestSendRejectsInvalidMessageWithoutDialing(t *testing.T) {
	server := startTestServer(t, serverOptions{})
	transport := newTransport(t, server, time.Second)

	msg := plainTextMessage()
	msg.From = mail.Address{}

	_, err := transport.Send(context.Background(), msg)
	if !errors.Is(err, mail.ErrInvalidMessage) {
		t.Fatalf("Send() error = %v, want ErrInvalidMessage", err)
	}
	if got := server.dials(); got != 0 {
		t.Errorf("server saw %d connections, want none for an invalid message", got)
	}
}

func TestSendMapsPermanentRejection(t *testing.T) {
	server := startTestServer(t, serverOptions{rcptReply: "550 5.1.1 no such user"})
	transport := newTransport(t, server, time.Second)

	_, err := transport.Send(context.Background(), plainTextMessage())
	if !errors.Is(err, mail.ErrRejected) {
		t.Fatalf("Send() error = %v, want ErrRejected", err)
	}
	if mail.IsUnavailable(err) {
		t.Error("IsUnavailable(rejected) = true, want false")
	}
}

func TestSendMapsTemporaryFailure(t *testing.T) {
	server := startTestServer(t, serverOptions{rcptReply: "451 4.3.0 try again later"})
	transport := newTransport(t, server, time.Second)

	_, err := transport.Send(context.Background(), plainTextMessage())
	if !errors.Is(err, mail.ErrUnavailable) {
		t.Fatalf("Send() error = %v, want ErrUnavailable", err)
	}
}

func TestSendDoesNotDialWithACancelledContext(t *testing.T) {
	server := startTestServer(t, serverOptions{})
	transport := newTransport(t, server, time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := transport.Send(ctx, plainTextMessage())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Send() error = %v, want context.Canceled", err)
	}
	if mail.IsUnavailable(err) {
		t.Error("IsUnavailable(cancelled) = true, want false")
	}
	if got := server.dials(); got != 0 {
		t.Errorf("server saw %d connections, want none for a cancelled context", got)
	}
}

func TestSendReturnsTheContextDeadlineWhileStalled(t *testing.T) {
	server := startTestServer(t, serverOptions{stallGreeting: true})
	transport := newTransport(t, server, 200*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := transport.Send(ctx, plainTextMessage())
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Send() error = %v, want context.DeadlineExceeded", err)
	}
	if mail.IsUnavailable(err) {
		t.Error("IsUnavailable(deadline) = true, want false")
	}
}

func TestSendReportsAStalledServerAsUnavailable(t *testing.T) {
	server := startTestServer(t, serverOptions{stallGreeting: true})
	transport := newTransport(t, server, 100*time.Millisecond)

	_, err := transport.Send(context.Background(), plainTextMessage())
	if !mail.IsUnavailable(err) {
		t.Fatalf("Send() error = %v, want ErrUnavailable", err)
	}
}

func TestSendIsSafeForConcurrentUse(t *testing.T) {
	server := startTestServer(t, serverOptions{})
	transport := newTransport(t, server, 2*time.Second)

	const senders = 8
	var wg sync.WaitGroup
	errs := make([]error, senders)
	for i := 0; i < senders; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			msg := plainTextMessage()
			msg.Subject = fmt.Sprintf("Reset %d", i)
			_, errs[i] = transport.Send(context.Background(), msg)
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Errorf("Send(%d) error = %v", i, err)
		}
	}
	if got := len(server.captured()); got != senders {
		t.Errorf("server captured %d messages, want %d", got, senders)
	}
}

func TestSendRequiresTLSWhenConfigured(t *testing.T) {
	server := startTestServer(t, serverOptions{})
	host, portText, err := net.SplitHostPort(server.ln.Addr().String())
	if err != nil {
		t.Fatalf("split server address: %v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("parse server port: %v", err)
	}
	transport, err := New(Config{Host: host, Port: port, TLS: true, Timeout: time.Second})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	// The test server speaks plaintext SMTP and advertises no STARTTLS, so a
	// mandatory TLS policy must refuse instead of downgrading.
	_, err = transport.Send(context.Background(), plainTextMessage())
	if !mail.IsUnavailable(err) {
		t.Fatalf("Send() error = %v, want ErrUnavailable", err)
	}
	if got := len(server.captured()); got != 0 {
		t.Errorf("server captured %d messages, want none without TLS", got)
	}
}

func TestNewValidatesConfig(t *testing.T) {
	cases := map[string]Config{
		"empty host":   {Port: 587},
		"zero port":    {Host: "smtp.example.com"},
		"port too big": {Host: "smtp.example.com", Port: 70000},
	}
	for name, cfg := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := New(cfg); err == nil {
				t.Fatal("New() error = nil, want an error")
			}
		})
	}
}
