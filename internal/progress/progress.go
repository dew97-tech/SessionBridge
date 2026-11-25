// Package progress defines structured progress events shared across backup,
// restore, verification, and remote transfer operations.
package progress

// Event describes a single progress update during a long-running operation.
type Event struct {
	Stage      string `json:"stage"`
	Index      int    `json:"index"`
	Total      int    `json:"total"`
	BytesDone  int64  `json:"bytes_done"`
	BytesTotal int64  `json:"bytes_total"`
	Label      string `json:"label"`
}

// Func receives progress events as an operation runs.
type Func func(Event)

// Emit calls fn with ev if fn is non-nil.
func Emit(fn Func, ev Event) {
	if fn != nil {
		fn(ev)
	}
}
