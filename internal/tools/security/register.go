package security

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("password-generator", passwordGenerator)
	reg.MustRegister("pin-generator", pinGenerator)
	reg.MustRegister("passphrase-generator", passphraseGenerator)
	reg.MustRegister("random-string", randomString)
	reg.MustRegister("jwt-decoder", jwtDecoder)
}
