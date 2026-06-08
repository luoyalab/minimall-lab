package kit

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"go.etcd.io/etcd/client/v3"
)

func WatchJSONConfig[T any](ctx context.Context, cli *clientv3.Client, key string, apply func(T)) {
	if cli == nil || key == "" {
		return
	}

	// 抽出核心加载逻辑，增加返回值判断是否成功
	load := func() bool {
		// 生产环境建议给单次拉取增加短暂的超时保护
		getCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()

		resp, err := cli.Get(getCtx, key)
		if err != nil {
			slog.Error("etcd config init load failed", "key", key, "error", err)
			return false
		}
		if len(resp.Kvs) == 0 {
			slog.Warn("etcd config key not found during init", "key", key)
			return false
		}

		var cfg T
		if err := json.Unmarshal(resp.Kvs[0].Value, &cfg); err != nil {
			slog.Error("invalid etcd config json during init", "key", key, "error", err)
			return false
		}
		apply(cfg)
		return true
	}

	// 1. 启动时先加载一次
	load()

	// 2. 异步常驻协程，带断线重连守护
	go func() {
		for {
			select {
			case <-ctx.Done():
				slog.Info("stop watching config due to context canceled", "key", key)
				return
			default:
				// 建立监听流
				wch := cli.Watch(ctx, key)

				// 消费监听流
				for wresp := range wch {
					if wresp.Canceled {
						slog.Warn("etcd watch canceled by server, restarting watch...", "key", key, "error", wresp.Err())
						break // 🔴 跳出内循环，触发外层 default 重新建立 Watch
					}

					for _, ev := range wresp.Events {
						// 🔵 防御 1：严格限制只处理 PUT 事件
						if ev.Type != clientv3.EventTypePut || ev.Kv == nil {
							continue
						}

						var cfg T
						if err := json.Unmarshal(ev.Kv.Value, &cfg); err != nil {
							slog.Error("invalid etcd config event json", "key", key, "error", err)
							continue
						}

						// Callers must publish via kit.AtomicConfig.Store or equivalent (lock-free).
						apply(cfg)
					}
				}

				// 🔴 防御 3：如果由于网络崩溃跳出了内循环，等待 1 秒后再尝试重建流，防止死循环把 CPU 跑满
				slog.Warn("etcd watch stream disconnected, retrying in 1s...", "key", key)
				time.Sleep(1 * time.Second)
			}
		}
	}()
}
