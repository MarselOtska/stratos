package budgets

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"stratos/internal/storage"
	"sync"
	"time"
)

type Account struct {
	record             *storage.RecordUsageParams
	Limit, Spent, Held int64
	Pending            map[string]int64
	Events             []json.RawMessage
}
type Book struct {
	totals   map[dimension]storage.UsageReportRow
	mu       sync.Mutex
	db       *pgxpool.Pool
	accounts map[string]Account
	limit    int64
}
type BudgetManager interface {
	Reserve(string, string, int64) error
}
type UsageRecorder interface {
	Settle(string, string, int64, any) error
}

var Denied = errors.New("budget exhausted or duplicate reservation")

func New(db *pgxpool.Pool, limit int64) *Book {
	return &Book{totals: make(map[dimension]storage.UsageReportRow), db: db, accounts: map[string]Account{}, limit: limit}
}
func (b *Book) change(k string, f func(*Account) error) error {
	a := Account{Limit: b.limit, Pending: map[string]int64{}, Events: []json.RawMessage{}}
	if b.db == nil {
		b.mu.Lock()
		defer b.mu.Unlock()
		if x, ok := b.accounts[k]; ok {
			a = x
		}
		if err := f(&a); err != nil {
			return err
		}
		if a.record != nil {
			b.accumulate(*a.record)
			a.record = nil
		}
		b.accounts[k] = a
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	tx, e := b.db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	_, e = tx.Exec(ctx, "insert into accounts values ($1,$2) on conflict do nothing", k, a)
	if e != nil {
		return e
	}
	if e = tx.QueryRow(ctx, "select state from accounts where name=$1 for update", k).Scan(&a); e != nil {
		return e
	}
	if e = f(&a); e != nil {
		return e
	}
	if a.record != nil {
		if e = storage.New(tx).RecordUsage(ctx, *a.record); e != nil {
			return e
		}
	}
	if _, e = tx.Exec(ctx, "update accounts set state=$2 where name=$1", k, a); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
func (b *Book) Get(k string) (a Account, e error) {
	a.Limit = b.limit
	a.Events = []json.RawMessage{}
	if b.db != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		e = b.db.QueryRow(ctx, "select state - 'Pending' from accounts where name=$1", k).Scan(&a)
		if errors.Is(e, pgx.ErrNoRows) {
			e = nil
		}
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if current, exists := b.accounts[k]; exists {
		a = current
		a.Pending = nil
	}
	return
}
func (b *Book) Limit(k string, n int64) error {
	return b.change(k, func(a *Account) error {
		if n < a.Spent+a.Held {
			return Denied
		}
		a.Limit = n
		return nil
	})
}
func (b *Book) Reserve(k, id string, n int64) error {
	return b.change(k, func(a *Account) error {
		if _, ok := a.Pending[id]; ok || n < 0 || n > a.Limit-a.Spent-a.Held {
			return Denied
		}
		a.Held += n
		a.Pending[id] = n
		return nil
	})
}
func (b *Book) Settle(k, id string, n int64, event any) error {
	return b.change(k, func(a *Account) error {
		r, ok := a.Pending[id]
		if !ok {
			return nil
		}
		if n < 0 || n > r {
			return Denied
		}
		data, e := json.Marshal(event)
		if e != nil {
			return e
		}
		var stamp struct{ At time.Time }
		_ = json.Unmarshal(data, &stamp)
		if stamp.At.IsZero() {
			stamp.At = time.Now().UTC()
		}
		a.record = &storage.RecordUsageParams{Ledger: k, AttemptID: id, Cost: n, Event: data, OccurredAt: stamp.At}
		delete(a.Pending, id)
		a.Held -= r
		a.Spent += n
		a.Events = append(a.Events, data)
		if len(a.Events) > 500 {
			a.Events = a.Events[1:]
		}
		return nil
	})
}
