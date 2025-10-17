package ipTools

import (
	"net"
)

func HasLocalIPAddr(_ip string) bool {
	ip := net.ParseIP(_ip)
	if ip == nil {
		return false
	}

	if ip.IsPrivate() {
		return true
	}
	if ip.IsLoopback() {
		return true
	}
	return false
}
