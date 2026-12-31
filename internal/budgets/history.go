package budgets

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"stratos/internal/storage"
	"strings"
	"time"
)

const shadowPage = 500

var BadCursor = errors.New("invalid history cursor")

func encodeCursor(at time.Time, id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(at.UTC().Format(time.RFC3339Nano) + " " + id))
}
func decodeCursor(s string) (time.Time, string, error) {
	if s == "" {
		return time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), "", nil
	}
	raw, e := base64.RawURLEncoding.DecodeString(s)
	stamp, id, ok := strings.Cut(string(raw), " ")
	at, bad := time.Parse(time.RFC3339Nano, stamp)
	if e != nil || !ok || bad != nil || id == "" || strings.ContainsRune(id, 0) || strings.ToValidUTF8(id, "") != id {
		return at, "", BadCursor
	}
	return at, id, nil
}

// ShadowHistory returns events newest first and a cursor for the next older page.
// The in-memory book keeps one unfiltered window, so it has no older page.
func (b *Book) ShadowHistory(ctx context.Context, run, direction, before string) ([]json.RawMessage, string, error) {
	at, id, e := decodeCursor(before)
	if e != nil {
		return nil, "", e
	}
	if b.db == nil {
		if before != "" {
			return nil, "", nil
		}
		a, e := b.Get("shadow")
		out := slices.Clone(a.Events)
		slices.Reverse(out)
		return out, "", e
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	// One extra row reveals whether an older page exists.
	rows, e := storage.New(b.db).ShadowPage(ctx, storage.ShadowPageParams{BeforeAt: at, BeforeID: id, Run: run, Direction: direction, PageSize: shadowPage + 1})
	if e != nil {
		return nil, "", e
	}
	next := ""
	if len(rows) > shadowPage {
		rows = rows[:shadowPage]
		last := rows[shadowPage-1]
		next = encodeCursor(last.OccurredAt, last.AttemptID)
	}
	out := make([]json.RawMessage, len(rows))
	for i, r := range rows {
		out[i] = r.Event
	}
	return out, next, nil
}
