package app

import (
	"net"
	"strings"

	"github.com/titpetric/task-ui/internal/access"
)

// MCPURL is the loopback MCP endpoint Claude runs reach for addr, 127.0.0.1 for one on every address.
// MCPURL returns "" before the server listens.
func MCPURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + access.MCPPath
}

// apiURL is the instance's API base for addr: MCPURL without the mount the
// MCP server answers at, which sits beside the API's.
func apiURL(addr string) string {
	return strings.TrimSuffix(MCPURL(addr), strings.TrimPrefix(access.MCPPath, access.APIPath))
}
