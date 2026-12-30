package providers

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type Request struct {
	Model    string            `json:"model"`
	Messages []Message         `json:"messages"`
	Stream   bool              `json:"stream"`
	Max      int               `json:"max_tokens"`
	Tools    []json.RawMessage `json:"tools,omitempty"`
	Format   map[string]any    `json:"response_format,omitempty"`
	Options  map[string]bool   `json:"stream_options,omitempty"`
}
type Usage struct {
	Input   int `json:"prompt_tokens"`
	Output  int `json:"completion_tokens"`
	Details struct {
		Cached int `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
}
type Result struct {
	Text             string
	Tools            json.RawMessage
	Usage            Usage
	Confirmed, Retry bool
	Wait             time.Duration
}
type Provider interface {
	Run(context.Context, Request, func(string) error) (Result, error)
}
type Adapter struct {
	URL, Key, Fault string
	Delay           time.Duration
}

var Failure = errors.New("upstream failure")

func (a Adapter) Run(ctx context.Context, r Request, emit func(string) error) (v Result, err error) {
	if a.URL == "" {
		select {
		case <-ctx.Done():
			v.Retry = true
			return v, ctx.Err()
		case <-time.After(a.Delay):
		}
		if a.Fault == "offline" {
			v.Retry = true
			return v, Failure
		}
		s := "STRATOS mock response. Request processed locally."
		if r.Format != nil {
			s = `{"status":"ok"}`
		}
		if a.Fault == "json" {
			s = "{"
		}
		for i, part := range strings.SplitAfter(s, " ") {
			if i == r.Max {
				break
			}
			if i == 1 && a.Fault == "interrupt" {
				v.Retry = true
				return v, Failure
			}
			if err = ctx.Err(); err != nil {
				return
			}
			v.Text += part
			v.Usage.Output++
			if err = emit(part); err != nil {
				return
			}
		}
		for _, m := range r.Messages {
			v.Usage.Input += len(strings.Fields(m.Content))
		}
		v.Confirmed = true
		return
	}
	if r.Stream {
		r.Options = map[string]bool{"include_usage": true}
	}
	b, _ := json.Marshal(r)
	q, e := http.NewRequestWithContext(ctx, "POST", a.URL, bytes.NewReader(b))
	if e != nil {
		return v, e
	}
	q.Header.Set("Content-Type", "application/json")
	if a.Key != "" {
		q.Header.Set("Authorization", "Bearer "+a.Key)
	}
	res, e := http.DefaultClient.Do(q)
	if e != nil {
		v.Retry = true
		return v, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		v.Retry = res.StatusCode == 429 || res.StatusCode >= 500
		h := res.Header.Get("Retry-After")
		if n, e := strconv.Atoi(h); e == nil {
			v.Wait = time.Duration(n) * time.Second
		} else if t, e := http.ParseTime(h); e == nil {
			v.Wait = time.Until(t)
		}
		return v, Failure
	}
	parse := func(b []byte) error {
		var x struct {
			Choices []struct {
				Message, Delta struct {
					Content string
					Tools   json.RawMessage `json:"tool_calls"`
				}
			}
			Usage *Usage
			Error any
		}
		if json.Unmarshal(b, &x) != nil || x.Error != nil {
			return Failure
		}
		if x.Usage != nil {
			v.Usage = *x.Usage
			v.Confirmed = true
		}
		if len(x.Choices) == 0 {
			if r.Stream {
				return nil
			}
			return Failure
		}
		m := x.Choices[0].Message
		if r.Stream {
			m = x.Choices[0].Delta
		}
		v.Tools = m.Tools
		v.Text += m.Content
		if m.Content != "" {
			return emit(m.Content)
		}
		return nil
	}
	reader := io.LimitReader(res.Body, 4<<20)
	if !r.Stream {
		b, e := io.ReadAll(reader)
		if e != nil {
			return v, e
		}
		err = parse(b)
		return
	}
	sc := bufio.NewScanner(reader)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		s := sc.Text()
		if !strings.HasPrefix(s, "data:") {
			continue
		}
		s = strings.TrimSpace(s[5:])
		if s == "[DONE]" {
			return
		}
		if err = parse([]byte(s)); err != nil {
			return
		}
	}
	return v, Failure
}
