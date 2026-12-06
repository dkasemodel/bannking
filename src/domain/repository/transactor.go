package repository

import "context"

// Transactor runs a unit of work inside one database transaction.
type Transactor interface {
	// WithinTransaction runs fn in a transaction. Repositories called with the
	// ctx passed to fn take part in it. The transaction commits when fn returns
	// nil and rolls back when fn returns an error or panics. A call nested in an
	// open transaction joins it instead of starting a new one.
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
