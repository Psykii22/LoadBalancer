package balancer

import (
	"net"
	"time"
)

// This helper function performs a simple TCP connectivity check to see if a backend server is reachable.
func isBackendAlive(host string) bool {
	conn, err := net.DialTimeout("tcp", host, 2*time.Second)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// checking health of all backends
func (sp *ServerPool) HealthCheck() {
	for _, backend := range sp.backends {
		alive := isBackendAlive(backend.URL.Host)
		backend.SetAlive(alive)
	}
}

// checks the health of the servers every 10 second
func (sp *ServerPool) StartHealthCheck() {
	ticker := time.NewTicker(10 * time.Second)

	go func() {
		for range ticker.C {
			sp.HealthCheck()
		}
	}()
}
