package flowmodel

import (
	"context"
	"time"
)

type AsyncTask struct {
	AssetID string
	ctx     context.Context
}

func NewAsyncTask(ctx context.Context, assetID string) AsyncTask {
	detached, _ := context.WithTimeout(context.Background(), 50*time.Millisecond)
	return AsyncTask{AssetID: assetID, ctx: detached}
}

func (t AsyncTask) Context() context.Context {
	return t.ctx
}
