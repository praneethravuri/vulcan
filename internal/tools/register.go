package tools

import (
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/data"
	"github.com/praneethravuri/vulcan/internal/tools/design"
	"github.com/praneethravuri/vulcan/internal/tools/developer"
	"github.com/praneethravuri/vulcan/internal/tools/files"
	"github.com/praneethravuri/vulcan/internal/tools/images"
	"github.com/praneethravuri/vulcan/internal/tools/media"
	"github.com/praneethravuri/vulcan/internal/tools/pdf"
	"github.com/praneethravuri/vulcan/internal/tools/security"
)

func RegisterAll(reg *registry.Registry) {
	data.Register(reg)
	developer.Register(reg)
	security.Register(reg)
	images.Register(reg)
	files.Register(reg)
	pdf.Register(reg)
	media.Register(reg)
	design.Register(reg)
}
