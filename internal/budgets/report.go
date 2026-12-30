package budgets

import (
	"context"
	"encoding/json"
	"sort"
	"stratos/internal/storage"
	"time"
)

// In-memory mode retains daily aggregates without retaining every request.
type dimension struct{ day, ledger, project, credential, provider, model string }

func (b *Book) accumulate(r storage.RecordUsageParams) {
	var event struct {
		Project, Credential, Provider, Model string
		Confirmed                            bool
		Reserved                             int64
		Usage                                struct {
			Input   int64 `json:"prompt_tokens"`
			Output  int64 `json:"completion_tokens"`
			Details struct {
				Cached int64 `json:"cached_tokens"`
			} `json:"prompt_tokens_details"`
		}
	}
	_ = json.Unmarshal(r.Event, &event)
	k := dimension{r.OccurredAt.UTC().Format(time.DateOnly), r.Ledger, event.Project, event.Credential, event.Provider, event.Model}
	a := b.totals[k]
	a.Attempts++
	a.Cost += r.Cost
	if event.Confirmed {
		a.ConfirmedCost += r.Cost
	}
	a.Reserved += event.Reserved
	a.InputTokens += event.Usage.Input
	a.OutputTokens += event.Usage.Output
	a.CachedTokens += event.Usage.Details.Cached
	b.totals[k] = a
}

// Report accepts UTC midnight boundaries. End is exclusive.
func (b *Book) Report(ctx context.Context, start, end time.Time, monthly bool) ([]storage.UsageReportRow, error) {
	if b.db != nil {
		pattern := "YYYY-MM-DD"
		if monthly {
			pattern = "YYYY-MM"
		}
		return storage.New(b.db).UsageReport(ctx, storage.UsageReportParams{StartAt: start, EndAt: end, Pattern: pattern})
	}
	first, last := start.Format(time.DateOnly), end.Format(time.DateOnly)
	grouped := map[dimension]storage.UsageReportRow{}
	b.mu.Lock()
	for k, a := range b.totals {
		if k.day < first || k.day >= last {
			continue
		}
		if monthly {
			k.day = k.day[:7]
		}
		row := grouped[k]
		row.Period = k.day
		row.Ledger = k.ledger
		row.Project = k.project
		row.Credential = k.credential
		row.Provider = k.provider
		row.Model = k.model
		row.Attempts += a.Attempts
		row.Cost += a.Cost
		row.ConfirmedCost += a.ConfirmedCost
		row.Reserved += a.Reserved
		row.InputTokens += a.InputTokens
		row.OutputTokens += a.OutputTokens
		row.CachedTokens += a.CachedTokens
		grouped[k] = row
	}
	b.mu.Unlock()
	out := make([]storage.UsageReportRow, 0, len(grouped))
	for _, row := range grouped {
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool {
		a, c := out[i], out[j]
		if a.Period != c.Period {
			return a.Period > c.Period
		}
		if a.Ledger != c.Ledger {
			return a.Ledger < c.Ledger
		}
		if a.Project != c.Project {
			return a.Project < c.Project
		}
		if a.Credential != c.Credential {
			return a.Credential < c.Credential
		}
		if a.Provider != c.Provider {
			return a.Provider < c.Provider
		}
		return a.Model < c.Model
	})
	return out, nil
}
