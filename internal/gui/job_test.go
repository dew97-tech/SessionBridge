package gui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sessionbridge/internal/progress"
)

// The last message says the job is done; a burst of progress must not push it out.
func TestJobDoneAlwaysArrives(t *testing.T) {
	for i := range 20 {
		s := newServer(nil, "")
		srv := httptest.NewServer(s.routes())
		start := make(chan struct{})
		id := s.startJob("verify", func(p progress.Func) (any, error) {
			<-start
			for k := range 3000 {
				p(progress.Event{Stage: "Verifying", Index: k, Total: 3000, Label: "claude-code/home/projects/x/file.jsonl"})
			}
			return map[string]string{"ok": "yes"}, nil
		})
		req, _ := http.NewRequest("GET", srv.URL+"/api/jobs/"+id+"/events", nil)
		req.Header.Set("X-SB-Token", s.token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		got := make(chan string, 1)
		go func() { b, _ := io.ReadAll(resp.Body); got <- string(b) }()
		close(start)
		select {
		case b := <-got:
			if !strings.Contains(b, `"done":true`) {
				t.Fatalf("run %d: stream ended without the final message", i)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("run %d: the final message never arrived", i)
		}
		resp.Body.Close()
		srv.Close()
	}
}
