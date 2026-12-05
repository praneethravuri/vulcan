package developer

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("base64", base64Encode)
	reg.MustRegister("base64-decode", base64Decode)
	reg.MustRegister("hash-generator", hashGenerator)
	reg.MustRegister("uuid-generator", uuidGenerator)
	reg.MustRegister("url-encoder", urlEncoder)
	reg.MustRegister("url-decoder", urlDecoder)
}
