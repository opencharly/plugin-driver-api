// Package driverapi serves the capability type `driver_api`: the programming interface of a container engine or a hypervisor.
//
// cmd/serve starts the server as a process of its own. A charly binary that carries the plugin calls NewServer in
// its own process (D-CORE-4, D-PROTO-3).
package driverapi

import (
	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// NewServer is the plugin's method-table server. The driver of the deployment grants the capability itself, so the type has no `bind` (D-ROLE-1).
func NewServer() pb.CharlyServer {
	return sdk.NewTypeServer("github.com/opencharly/plugin-driver-api", "driver_api", nil)
}
