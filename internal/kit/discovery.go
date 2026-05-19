package kit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Discovery struct {
	registry string
	client   *http.Client
}

func NewDiscovery(registry string) *Discovery {
	return &Discovery{
		registry: strings.TrimRight(registry, "/"),
		client:   &http.Client{Timeout: 3 * time.Second},
	}
}

func (d *Discovery) Register(name, address string) error {
	body, _ := json.Marshal(RegisterRequest{Name: name, Address: address})
	resp, err := d.client.Post(d.registry+"/register", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("registry returned %s", resp.Status)
	}
	return nil
}

func (d *Discovery) Resolve(name string) (string, error) {
	resp, err := d.client.Get(d.registry + "/resolve/" + name)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("service %s not found: %s", name, resp.Status)
	}
	var out ResolveResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	return strings.TrimRight(out.Address, "/"), nil
}
