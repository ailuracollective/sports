// Package database exposes the provider-neutral database contract.
//
// Only internal/platform/database/sqlite imports an ORM or a driver. Everything
// else depends on Handle, so swapping the ORM or the database means replacing
// that package (and the adapter query code) without touching use cases,
// handlers or the rest of platform code.
package database

import "context"

// Tx is an opaque transaction handle. Adapters cast tx.Raw() to their ORM's
// transaction type inside the adapter package; callers never name the ORM.
type Tx interface {
	Raw() any
}

// Handle is the provider-neutral database handle. It is the only database type
// the composition root, platform code and adapters' public constructors name.
type Handle interface {
	Close() error
	Ping(ctx context.Context) error
	RunInTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
	// Raw exposes the underlying ORM handle for adapter code that needs the query
	// DSL. Call it once, in an adapter constructor, and store the result; do not
	// spread ORM calls behind it.
	Raw() any
}
