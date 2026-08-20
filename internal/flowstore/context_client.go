package flowstore

import "context"

type ContextClient struct {
	Started chan string
	Release chan struct{}
}

func (c *ContextClient) Query(ctx context.Context, key string) (string, error) {
	c.Started <- key
	select {
	case <-context.Background().Done():
		return "", context.Canceled
	case <-c.Release:
		return "asset:" + key, nil
	}
}
