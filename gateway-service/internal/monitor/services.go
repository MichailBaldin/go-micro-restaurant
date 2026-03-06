package monitor

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"gateway-service/internal/clients"
)

type ServiceMonitor struct {
	logger        *slog.Logger
	services      []*clients.ServiceClient
	checkInterval time.Duration
	checkTimeout  time.Duration
	onFailure     func(serviceName string)
	once          sync.Once
}

func New(logger *slog.Logger, services []*clients.ServiceClient, checkInterval, checkTimeout time.Duration, onFailure func(serviceName string)) *ServiceMonitor {
	return &ServiceMonitor{
		logger:        logger,
		services:      services,
		checkInterval: checkInterval,
		checkTimeout:  checkTimeout,
		onFailure:     onFailure,
	}
}

func (m *ServiceMonitor) CheckAllOnStart(ctx context.Context) error {
	for _, svc := range m.services {
		if err := m.checkService(ctx, svc); err != nil {
			return err
		}
	}
	return nil
}

func (m *ServiceMonitor) Run(ctx context.Context) {
	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for _, svc := range m.services {
				if err := m.checkService(ctx, svc); err != nil {
					m.once.Do(func() {
						m.logger.Error("service unavailable, restaurant temporarily out of service", "service", svc.Name, "error", err)
						if m.onFailure != nil {
							m.onFailure(svc.Name)
						}
					})
					return
				}
			}
		}
	}
}

func (m *ServiceMonitor) checkService(parent context.Context, svc *clients.ServiceClient) error {
	ctx, cancel := context.WithTimeout(parent, m.checkTimeout)
	defer cancel()
	return svc.Health(ctx)
}
