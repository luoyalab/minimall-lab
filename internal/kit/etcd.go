package kit

import (
	"context"
	"fmt"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type EtcdDiscovery struct {
	client *clientv3.Client
	prefix string
	ttl    int64

	regMu     sync.Mutex
	regCancel context.CancelFunc
	leaseID   clientv3.LeaseID
	regKey    string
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
			DialTimeout: 5 * time.Second,
		})
		if err == nil {
			if readyErr := etcdAnyEndpointReady(ctx, cli, cfg.Endpoints); readyErr == nil {
				break
			}
			_ = cli.Close()
			err = fmt.Errorf("no etcd endpoint ready")
		}
		if ctx.Err() != nil {
			if cli != nil {
				_ = cli.Close()
			}
			return nil, fmt.Errorf("etcd: %w", err)
		}
		time.Sleep(time.Second)
	}
	return &EtcdDiscovery{client: cli, prefix: "/minimall/services", ttl: cfg.TTL}, nil
}

func etcdAnyEndpointReady(ctx context.Context, cli *clientv3.Client, endpoints []string) error {
	var last error
	for _, ep := range endpoints {
		if _, err := cli.Status(ctx, ep); err == nil {
			return nil
		} else {
			last = err
		}
	}
	if last == nil {
		return fmt.Errorf("no endpoints")
	}
	return last
}

func (d *EtcdDiscovery) Close() error {
	if d == nil {
		return nil
	}
	d.stopRegistration()
	if d.client != nil {
		return d.client.Close()
	}
	return nil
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
	eps := d.client.Endpoints()
	if len(eps) == 0 {
		return fmt.Errorf("etcd endpoints are not configured")
	}
	return etcdAnyEndpointReady(ctx, d.client, eps)
}

func (d *EtcdDiscovery) Registered(ctx context.Context) error {
	if d == nil || d.client == nil {
		return nil
	}
	d.regMu.Lock()
	key := d.regKey
	d.regMu.Unlock()
	if key == "" {
		return fmt.Errorf("etcd: service not registered")
	}
	resp, err := d.client.Get(ctx, key)
	if err != nil {
		return err
	}
	if len(resp.Kvs) == 0 {
		return fmt.Errorf("etcd: registration key missing")
	}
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
