package tools

import (
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/business"
	"github.com/praneethravuri/vulcan/internal/tools/data"
	"github.com/praneethravuri/vulcan/internal/tools/design"
	"github.com/praneethravuri/vulcan/internal/tools/developer"
	"github.com/praneethravuri/vulcan/internal/tools/files"
	"github.com/praneethravuri/vulcan/internal/tools/images"
	"github.com/praneethravuri/vulcan/internal/tools/media"
	"github.com/praneethravuri/vulcan/internal/tools/pdf"
	"github.com/praneethravuri/vulcan/internal/tools/security"
	"github.com/praneethravuri/vulcan/internal/tools/social"
	"github.com/praneethravuri/vulcan/internal/tools/text"
	"github.com/praneethravuri/vulcan/internal/tools/utilities"
)

func RegisterAll(reg *registry.Registry) {
	text.Register(reg)
	data.Register(reg)
	developer.Register(reg)
	utilities.Register(reg)
	security.Register(reg)
	images.Register(reg)
	files.Register(reg)
	pdf.Register(reg)
	media.Register(reg)
	business.Register(reg)
	design.Register(reg)
	social.Register(reg)
}
