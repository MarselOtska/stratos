package providers

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestUpstreamContract(t *testing.T) {
	for _, tc := range []struct {
		name          string
		status        int
		stream        bool
		body          string
		retry, failed bool
	}{
		{"json", 200, false, `{"choices":[{"message":{"content":"hi"}}],"usage":{"prompt_tokens":3,"completion_tokens":1}}`, false, false},
		{"sse", 200, true, "data: {\"choices\":[{\"delta\":{\"content\":\"hi\"}}]}\n\ndata: [DONE]\n\n", false, false},
		{"truncated", 200, true, "data: {\"choices\":[{\"delta\":{\"content\":\"hi\"}}]}\n\n", false, true},
		{"rate", 429, false, "", true, true}, {"client", 400, false, "", false, true}, {"down", 503, false, "", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer test" {
					t.Error("credential missing")
				}
				w.Header().Set("Retry-After", "2")
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			var out string
			v, e := (Adapter{URL: server.URL, Key: "test"}).Run(context.Background(), Request{Stream: tc.stream}, func(part string) error { out += part; return nil })
			if (e != nil) != tc.failed || v.Retry != tc.retry || tc.status == 200 && out != "hi" || tc.retry && v.Wait != 2*time.Second || tc.name == "json" && (!v.Confirmed || v.Usage.Input != 3) {
				t.Fatal(v, e, out)
			}
		})
	}
}
