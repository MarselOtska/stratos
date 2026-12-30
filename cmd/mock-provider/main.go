package main

import (
	"encoding/json"
	"log"
	"net/http"
	"stratos/internal/providers"
	"time"
)

func main() {
	http.HandleFunc("POST /v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var q providers.Request
		if json.NewDecoder(r.Body).Decode(&q) != nil || q.Stream {
			http.Error(w, "non-stream only", 400)
			return
		}
		if q.Max == 0 {
			q.Max = 256
		}
		v, _ := (providers.Adapter{Delay: 24 * time.Millisecond}).Run(r.Context(), q, func(string) error { return nil })
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": v.Text}}}, "usage": v.Usage})
	})
	log.Fatal(http.ListenAndServe("127.0.0.1:8788", nil))
}
