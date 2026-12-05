package api

import (
	"tochkru-golang/internal/app/metrics"
	"tochkru-golang/internal/app/service"
)

type API struct {
	s *service.Service
	m *metrics.Metrics
}

func New(s *service.Service, m *metrics.Metrics) *API {
	return &API{
		s: s,
		m: m,
	}
}
