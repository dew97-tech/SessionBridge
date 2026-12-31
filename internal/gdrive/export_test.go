package gdrive

import (
	"context"
	"testing"
	"time"
)

// Quick removes the waits between attempts and makes upload parts small.
func Quick(t testing.TB, part int64) {
	oldSleep, oldPart := sleep, partSize
	sleep = func(ctx context.Context, _ time.Duration) error { return ctx.Err() }
	partSize = part
	t.Cleanup(func() { sleep, partSize = oldSleep, oldPart })
}
