package reqctx

import (
	"io"
	"sync"
)

type RequestDataStore interface {
	GetData() ContextData

	SetContextValue(key, value any)
	GetContextValue(key any) any

	AddCleanUp(f func())
	AddCloser(c io.Closer)
}

type requestDataStore struct {
	data ContextData // req: body

	mu           sync.RWMutex
	values       map[any]any
	cleanUpFuncs []func()
}

type requestDataStoreKeyType struct{}

var RequestDataStoreKey requestDataStoreKeyType

func (r *requestDataStore) GetData() ContextData {
	if r.data == nil {
		r.data = make(ContextData)
	}

	return r.data
}

func (r *requestDataStore) GetContextValue(key any) any {
	if key == RequestDataStoreKey {
		return r
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.values[key]
}

// rc.SetContextValue(requestIDKey{}, "req-001")
/**
 * Parent -> context.go -> NewRequestContext
 * Native values = {key:value} traceIDKey:"trace-105"
 * /// native - datastore state
 * Store A
 * values = {key:value} requestIDKey:"req-001"
 */
func (r *requestDataStore) SetContextValue(key, value any) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.values[key] = value
}
