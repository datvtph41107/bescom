package reqctx

import "context"

/**
 * type requestIDKey struct{}
 * type traceIDKey struct{}
 * type unknownKey struct{}
 */

type RequestContext interface {
	context.Context
	RequestDataStore
}

type requestContext struct {
	context.Context
	RequestDataStore
}

func (c *requestContext) Value(key any) any {
	if v := c.GetContextValue(key); v != nil {
		return v
	}

	return c.Context.Value(key)
}

// Tìm lại instance ctx o day la *requestContext
func GetRequestDataStore(ctx context.Context) RequestDataStore {
	if store, ok := ctx.Value(RequestDataStoreKey).(*requestDataStore); ok {
		return store
	}

	return nil
}

// rc := FromContext(ctx) ctx -> *requestContext
func FromContext(ctx context.Context) RequestContext {
	if rc, ok := ctx.(RequestContext); ok {
		return rc
	}

	// 	child, cancel := context.WithTimeout(
	//     ctx,
	//     2*time.Second,
	// )
	// defer cancel()
	// 	Tại đây, ctx là child Context hiện tại, không phải context ban đầu.
	// Nếu trả về context ban đầu thì sẽ mất deadline riêng được thiết lập bởi WithTimeout() ở parent
	// recovered := FromContext(child)
	if store := GetRequestDataStore(ctx); store != nil {
		// New wrapper + Same Store before parent
		return &requestContext{
			Context:          ctx,
			RequestDataStore: store,
		}
	}

	return nil
}

//	parent := context.WithValue(
//	   context.Background(),
//	   traceIDKey{},
//	   "trace-105",
//
// )
// ctx, finished := NewRequestContext(parent) // parent -> *requestContext
// defer finished()
func NewRequestContext(parent context.Context) (context.Context, func()) {
	ctx, cancel := context.WithCancel(parent)

	store := &requestDataStore{
		values: make(map[any]any),
	}

	rc := &requestContext{
		Context:          ctx,
		RequestDataStore: store,
	}

	return rc, func() {
		defer cancel()
		store.cleanUp()
	}
}
