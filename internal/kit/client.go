package kit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ServiceClient struct {
	discovery *Discovery
	http      *http.Client
}

func NewServiceClient(discovery *Discovery) *ServiceClient {
	return &ServiceClient{discovery: discovery, http: &http.Client{Timeout: 5 * time.Second}}
}

func (c *ServiceClient) Get(service, path string, dst any) error {
	addr, err := c.discovery.Resolve(service)
	if err != nil {
		return err
	}
	resp, err := c.http.Get(addr + path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%s GET %s returned %s", service, path, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

func (c *ServiceClient) Post(service, path string, req, dst any) error {
	addr, err := c.discovery.Resolve(service)
	if err != nil {
		return err
	}
	body, _ := json.Marshal(req)
	resp, err := c.http.Post(addr+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%s POST %s returned %s", service, path, resp.Status)
	}
	if dst == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}
