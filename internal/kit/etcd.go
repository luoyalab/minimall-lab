package kit

import (
	"context"
	"fmt"
	"strings"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type EtcdDiscovery struct {
	client *clientv3.Client
	prefix string
	ttl    int64
}

func NewEtcdDiscovery(cfg EtcdConfig) (*EtcdDiscovery, error) {
	if len(cfg.Endpoints) == 0 {
		cfg.Endpoints = []string{"localhost:2379"}
	}
	if cfg.TTL == 0 {
		cfg.TTL = 10
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var cli *clientv3.Client
	var err error
	for {
		cli, err = clientv3.New(clientv3.Config{
			Endpoints:   cfg.Endpoints,
			DialTimeout: 3 * time.Second,
		})
		if err == nil {
			if _, statusErr := cli.Status(ctx, cfg.Endpoints[0]); statusErr == nil {
				break
			}
			cli.Close()
		}
		if ctx.Err() != nil {
			if cli != nil {
				cli.Close()
			}
			return nil, fmt.Errorf("etcd: %w", ctx.Err())
		}
		time.Sleep(time.Second)
	}
	return &EtcdDiscovery{client: cli, prefix: "/minimall/services", ttl: cfg.TTL}, nil
}

func (d *EtcdDiscovery) Close() error {
	return d.client.Close()
}

func (d *EtcdDiscovery) Client() *clientv3.Client {
	if d == nil {
		return nil
	}
	return d.client
}

func (d *EtcdDiscovery) Ready(ctx context.Context) error {
	if d == nil || d.client == nil {
		return fmt.Errorf("etcd client is not initialized")
	}
	if len(d.client.Endpoints()) == 0 {
		return fmt.Errorf("etcd endpoints are not configured")
	}
	_, err := d.client.Status(ctx, d.client.Endpoints()[0])
	return err
}

func (d *EtcdDiscovery) Register(ctx context.Context, name, address string) error {
	lease, err := d.client.Grant(ctx, d.ttl)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("%s/%s/%s", d.prefix, name, strings.ReplaceAll(address, "/", "_"))
	if _, err := d.client.Put(ctx, key, address, clientv3.WithLease(lease.ID)); err != nil {
		return err
	}
	ch, err := d.client.KeepAlive(ctx, lease.ID)
	if err != nil {
		return err
	}
	go func() {
		for range ch {
		}
	}()
	return nil
}

func (d *EtcdDiscovery) Resolve(ctx context.Context, name string) (string, error) {
	key := fmt.Sprintf("%s/%s/", d.prefix, name)
	resp, err := d.client.Get(ctx, key, clientv3.WithPrefix())
	if err != nil {
		return "", err
	}
	if len(resp.Kvs) == 0 {
		return "", fmt.Errorf("service %s not found", name)
	}
	idx := int(time.Now().UnixNano() % int64(len(resp.Kvs)))
	return string(resp.Kvs[idx].Value), nil
}
