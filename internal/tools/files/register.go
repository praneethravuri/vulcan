package files

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("zip-create", zipCreate)
	reg.MustRegister("zip-browser", zipBrowser)
	reg.MustRegister("zip-tool", zipTool)
	reg.MustRegister("file-hash", fileHash)
	reg.MustRegister("file-compare", fileCompare)
	reg.MustRegister("file-type-detector", fileTypeDetector)
	reg.MustRegister("mime-lookup", mimeLookup)
}
