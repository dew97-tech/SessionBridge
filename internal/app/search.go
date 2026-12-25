package app

import (
	"context"
	"os"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"

	"sessionbridge/internal/catalog"
)

// ChatHit is a chat whose messages contain the searched text.
type ChatHit struct {
	Key     string `json:"key"`
	Snippet string `json:"snippet"`
}

// SearchChats looks for text inside the messages of every readable chat on this computer.
func (s *Service) SearchChats(ctx context.Context, query string) ([]ChatHit, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return []ChatHit{}, nil
	}
	ss, err := s.ScanSessions(nil)
	if err != nil {
		return nil, err
	}
	hits := make([]*ChatHit, len(ss))
	next := make(chan int)
	var wg sync.WaitGroup
	for range min(4, runtime.NumCPU()) {
		wg.Go(func() {
			for i := range next {
				if snip := searchSession(ctx, &ss[i], q); snip != "" {
					hits[i] = &ChatHit{Key: ss[i].Key, Snippet: snip}
				}
			}
		})
	}
	for i := range ss {
		if ctx.Err() != nil {
			break
		}
		next <- i
	}
	close(next)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := []ChatHit{}
	for _, h := range hits {
		if h != nil {
			out = append(out, *h)
		}
	}
	return out, nil
}

func searchSession(ctx context.Context, ss *catalog.Session, q string) (snippet string) {
	for _, f := range ss.Files {
		if !catalog.IsTranscript(f.ArchivePath(), ss.ID) {
			continue
		}
		fh, err := os.Open(f.Abs)
		if err != nil {
			return ""
		}
		defer fh.Close()
		catalog.EachMessage(fh, func(m catalog.Message) bool {
			snippet = around(m.Text, q)
			return snippet == "" && ctx.Err() == nil
		})
		return snippet
	}
	return ""
}

// around returns the text near the first match of q (lower case), or "".
func around(text, q string) string {
	low := strings.ToLower(text)
	i := strings.Index(low, q)
	if i < 0 {
		return ""
	}
	if len(low) != len(text) { // lower-casing changed byte positions (rare letters)
		text = low
	}
	from, to := max(0, i-40), min(len(text), i+len(q)+80)
	for from > 0 && !utf8.RuneStart(text[from]) {
		from--
	}
	for to < len(text) && !utf8.RuneStart(text[to]) {
		to++
	}
	out := strings.Join(strings.Fields(text[from:to]), " ")
	if from > 0 {
		out = "…" + out
	}
	if to < len(text) {
		out += "…"
	}
	return out
}
