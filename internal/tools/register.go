package tools

import (
	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/praneethravuri/agent-tools/internal/tools/data"
	"github.com/praneethravuri/agent-tools/internal/tools/developer"
	"github.com/praneethravuri/agent-tools/internal/tools/security"
	"github.com/praneethravuri/agent-tools/internal/tools/text"
	"github.com/praneethravuri/agent-tools/internal/tools/utilities"
)

// RegisterAll wires wave-1 (and later) implementations into the registry.
func RegisterAll(reg *registry.Registry) {
	text.Register(reg)
	data.Register(reg)
	developer.Register(reg)
	utilities.Register(reg)
	security.Register(reg)
}
