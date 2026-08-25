package main

import (
	"net/http"
)

const (
	serviceName    = "medicalgas"
	serviceVersion = "1.0.0"
)

func (s *service) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"service": serviceName,
		"version": serviceVersion,
	})
}
