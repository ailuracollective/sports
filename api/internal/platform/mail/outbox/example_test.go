package outbox_test

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"

	dbsqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/mail"
	"github.com/ailuracollective/sports/api/internal/platform/mail/memory"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox/migrations"
	"github.com/ailuracollective/sports/api/internal/platform/mail/outbox/sqlite"
)

// These examples are the code the mail delivery guide shows. They compile and
// run against the package contract, so a documented call site cannot drift from
// the implemented interface.

func exampleMessage() mail.Message {
	return mail.Message{
		From:    mail.Address{Name: "Sports", Email: "no-reply@sports.local"},
		To:      []mail.Address{{Name: "Ada", Email: "ada@example.com"}},
		Subject: "Welcome to Sports",
		Text:    "Your account is ready.",
	}
}

// exampleStore opens an isolated in-memory outbox. Examples are not tests: they
// have no *testing.T, so they own their cleanup.
func exampleStore(name string) (*sqlite.Store, *bun.DB, func()) {
	db, err := dbsqlite.Open("file:"+name+"?mode=memory&cache=shared", 1)
	if err != nil {
		panic(err)
	}
	if err := dbsqlite.Migrate(context.Background(), db, migrations.Migrations()); err != nil {
		panic(err)
	}
	return sqlite.New(db), db, func() { _ = db.Close() }
}

// Sending immediately hands the message to the transport and returns the
// provider result or error. Nothing is persisted.
func ExampleService_SendNow() {
	transport := memory.New()
	store, _, cleanup := exampleStore("example-send-now")
	defer cleanup()

	dispatcher, err := outbox.New(transport, store)
	if err != nil {
		panic(err)
	}
	if _, err := dispatcher.SendNow(context.Background(), exampleMessage()); err != nil {
		panic(err)
	}

	fmt.Println("messages delivered:", len(transport.Messages()))
	// Output: messages delivered: 1
}

// Enqueueing persists the message and returns a durable identifier. The same
// key returns the original identifier instead of storing a second job.
func ExampleService_Enqueue() {
	transport := memory.New()
	store, _, cleanup := exampleStore("example-enqueue")
	defer cleanup()
	ctx := context.Background()

	dispatcher, err := outbox.New(transport, store)
	if err != nil {
		panic(err)
	}
	first, err := dispatcher.Enqueue(ctx, outbox.Request{
		Message: exampleMessage(),
		Key:     "welcome:ada",
	})
	if err != nil {
		panic(err)
	}
	second, err := dispatcher.Enqueue(ctx, outbox.Request{
		Message: exampleMessage(),
		Key:     " welcome:ada ",
	})
	if err != nil {
		panic(err)
	}
	job, err := store.Get(ctx, first)
	if err != nil {
		panic(err)
	}

	fmt.Println("same job:", first == second)
	fmt.Println("state:", job.State)
	fmt.Println("sent during the request:", len(transport.Messages()))
	// Output:
	// same job: true
	// state: pending
	// sent during the request: 0
}

// EnqueueInTx stores the job inside the caller's transaction, so a business
// write and the deferred mail commit or roll back together.
func ExampleStore_EnqueueInTx() {
	store, db, cleanup := exampleStore("example-enqueue-tx")
	defer cleanup()
	ctx := context.Background()

	if _, err := db.ExecContext(ctx, `CREATE TABLE members (id INTEGER PRIMARY KEY AUTOINCREMENT)`); err != nil {
		panic(err)
	}
	err := db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO members DEFAULT VALUES`); err != nil {
			return err
		}
		_, err := store.EnqueueInTx(ctx, tx, outbox.Request{Message: exampleMessage()})
		return err
	})
	if err != nil {
		panic(err)
	}

	var jobs int
	if err := db.NewRaw(`SELECT COUNT(*) FROM mail_outbox`).Scan(ctx, &jobs); err != nil {
		panic(err)
	}
	fmt.Println("jobs committed with the business write:", jobs)
	// Output: jobs committed with the business write: 1
}
