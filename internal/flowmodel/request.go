package flowmodel

import "context"

type AssetRequest struct {
	Key string
	ctx context.Context
}

func NewAssetRequest(ctx context.Context, key string) AssetRequest {
	return AssetRequest{Key: key, ctx: context.Background()}
}

func (r AssetRequest) Context() context.Context {
	return r.ctx
}
