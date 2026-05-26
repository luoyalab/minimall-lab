package kit

import (
	"context"
	"encoding/json"
	"log/slog"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// WatchJSONConfig loads key once and watches for updates; empty key is a no-op.
func WatchJSONConfig[T any](ctx context.Context, cli *clientv3.Client, key string, apply func(T)) {
	if cli == nil || key == "" {
		return
	}
	load := func() {
		resp, err := cli.Get(ctx, key)
		if err != nil || len(resp.Kvs) == 0 {
			return
		}
		var cfg T
		if err := json.Unmarshal(resp.Kvs[0].Value, &cfg); err != nil {
			slog.Warn("invalid etcd config", "key", key, "error", err)
			return
		}
		apply(cfg)
	}
	load()

	wch := cli.Watch(ctx, key)
	go func() {
		for wresp := range wch {
			if wresp.Canceled {
				return
			}
			for _, ev := range wresp.Events {
				if ev.Kv == nil {
					continue
				}
				var cfg T
				if err := json.Unmarshal(ev.Kv.Value, &cfg); err != nil {
					slog.Warn("invalid etcd config event", "key", key, "error", err)
					continue
				}
				apply(cfg)
			}
		}
	}()
}
