package reqctx

import "io"

func (r *requestDataStore) AddCleanUp(f func()) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.cleanUpFuncs = append(r.cleanUpFuncs, f)
}

func (r *requestDataStore) AddCloser(c io.Closer) {
	r.AddCleanUp(func() {
		_ = c.Close()
	})
}

func (r *requestDataStore) cleanUp() {
	for _, f := range r.cleanUpFuncs {
		f()
	}
}
