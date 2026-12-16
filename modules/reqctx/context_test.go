package reqctx

import (
	"context"
	"testing"
	"time"
)

func TestContextPropagation(t *testing.T) {
	type requestIDKey struct{}

	ctx, finished := NewRequestContext(context.Background())
	defer finished()

	rc := FromContext(ctx)
	rc.SetContextValue(requestIDKey{}, "req-001")

	child, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	recovered := FromContext(child)

	t.Log("Parent value:", ctx.Value(requestIDKey{}))
	t.Log("Child value:", child.Value(requestIDKey{}))

	t.Log("Same store:",
		GetRequestDataStore(ctx) ==
			GetRequestDataStore(child))

	_, ok := recovered.Deadline()
	t.Log("Child has deadline:", ok)

	recovered.SetContextValue(requestIDKey{}, "req-002")

	t.Log("Updated parent value:",
		ctx.Value(requestIDKey{}))
}
