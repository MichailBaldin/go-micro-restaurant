package clients

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type ServiceClient struct {
	Name          string
	BaseURL       string
	HealthPath    string
	ShutdownPath  string
	ShutdownToken string
	HTTPClient    *http.Client
}

func NewServiceClient(name, baseURL, healthPath, shutdownPath, shutdownToken string, timeout time.Duration) *ServiceClient {
	return &ServiceClient{
		Name:          name,
		BaseURL:       strings.TrimRight(baseURL, "/"),
		HealthPath:    healthPath,
		ShutdownPath:  shutdownPath,
		ShutdownToken: shutdownToken,
		HTTPClient:    &http.Client{Timeout: timeout},
	}
}

func (c *ServiceClient) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+c.HealthPath, nil)
	if err != nil {
		return err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned status %d", c.Name, resp.StatusCode)
	}
	return nil
}

func (c *ServiceClient) Shutdown(ctx context.Context) error {
	if c.ShutdownPath == "" {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+c.ShutdownPath, nil)
	if err != nil {
		return err
	}
	if c.ShutdownToken != "" {
		req.Header.Set("X-Shutdown-Token", c.ShutdownToken)
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("%s shutdown returned status %d", c.Name, resp.StatusCode)
	}
	return nil
}
