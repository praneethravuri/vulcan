package data

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("json-formatter", jsonFormatter)
	reg.MustRegister("json-validator", jsonValidator)
	reg.MustRegister("json-minifier", jsonMinifier)
	reg.MustRegister("csv-to-json", csvToJSON)
	reg.MustRegister("yaml-json", yamlJSON)
	reg.MustRegister("json-diff", jsonDiff)
}
