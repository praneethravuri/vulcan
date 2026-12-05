package security

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("password-generator", passwordGenerator)
	reg.MustRegister("pin-generator", pinGenerator)
	reg.MustRegister("passphrase-generator", passphraseGenerator)
	reg.MustRegister("jwt-decoder", jwtDecoder)
	reg.MustRegister("random-base64", randomBase64)
	reg.MustRegister("random-hex", randomHex)
	reg.MustRegister("exif-viewer", exifViewer)
	reg.MustRegister("exif-remover", exifRemover)
}
