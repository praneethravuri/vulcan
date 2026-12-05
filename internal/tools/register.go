package tools

import (
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/data"
	"github.com/praneethravuri/vulcan/internal/tools/developer"
	"github.com/praneethravuri/vulcan/internal/tools/images"
	"github.com/praneethravuri/vulcan/internal/tools/security"
	"github.com/praneethravuri/vulcan/internal/tools/text"
	"github.com/praneethravuri/vulcan/internal/tools/utilities"
)

// RegisterAll wires wave-1 (and later) implementations into the registry.
func RegisterAll(reg *registry.Registry) {
	text.Register(reg)
	data.Register(reg)
	developer.Register(reg)
	utilities.Register(reg)
	security.Register(reg)
	images.Register(reg)
}
