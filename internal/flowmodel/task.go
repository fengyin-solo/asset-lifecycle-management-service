package flowmodel

import "context"

type AsyncTask struct {
	AssetID string
	ctx     context.Context
}

// NewAsyncTask binds the task to the supplied request context so that
// canceling the request propagates to every downstream call and stops
// pending retries immediately.
func NewAsyncTask(ctx context.Context, assetID string) AsyncTask {
	if ctx == nil {
		ctx = context.Background()
	}
	return AsyncTask{AssetID: assetID, ctx: ctx}
}

func (t AsyncTask) Context() context.Context {
	return t.ctx
}
