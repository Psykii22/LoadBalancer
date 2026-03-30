package balancer

import "sync/atomic" //atomic is used to protect from dirty read

type ServerPool struct {
	backends []*Backend
	current  uint64
}

func (sp *ServerPool) AddBackend(b *Backend) {
	sp.backends = append(sp.backends, b)
}

//function to select the next server to handle the request using the ROund-RObin
func (sp *ServerPool) GetNextPeer() *Backend {
	n := uint64(len(sp.backends))
	for i := uint64(0); i < n; i++ {
		idx := atomic.AddUint64(&sp.current, 1) % n
		backend := sp.backends[idx]
		if backend.IsAlive() {
			return backend
		}
	}
	return nil
}
