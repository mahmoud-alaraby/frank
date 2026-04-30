package portalloc

import (
	"fmt"
	"net"
)

const (
	defaultBase = 8000
	maxScan     = 200
)

// Next returns the next available TCP port starting from base.
// If base == 0 it starts from defaultBase.
func Next(base int) (int, error) {
	if base == 0 {
		base = defaultBase
	}
	for port := base; port < base+maxScan; port++ {
		if isFree(port) {
			return port, nil
		}
	}
	return 0, fmt.Errorf("no free port found in range %d-%d", base, base+maxScan)
}

// isFree returns true if the given port is not currently bound.
func isFree(port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

// NextAdmin returns the next available admin port (base+100 range to avoid collision).
func NextAdmin(base int) (int, error) {
	return Next(base + 100)
}

// Contiguous returns n contiguous free ports starting from base.
func Contiguous(base, n int) ([]int, error) {
	if base == 0 {
		base = defaultBase
	}
	var ports []int
	for port := base; port < base+maxScan; port++ {
		if isFree(port) {
			ports = append(ports, port)
			if len(ports) == n {
				return ports, nil
			}
		} else {
			// Reset — we need contiguous
			ports = nil
		}
	}
	return nil, fmt.Errorf("could not find %d contiguous free ports in range %d-%d", n, base, base+maxScan)
}
