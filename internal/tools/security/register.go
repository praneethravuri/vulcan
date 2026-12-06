package security

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	inputPath := registry.Flag("in", "", "Input file or directory path")
	binaryOutput := registry.Flag("out", "", "Output file path (omit for base64)")

	reg.MustRegister("password-generator", passwordGenerator,
		registry.Flag("charset", "alnum", "Character set (alnum, alpha, hex, ascii)"),
		registry.Flag("length", 16, "Number of characters to generate"),
	)
	reg.MustRegister("pin-generator", pinGenerator,
		registry.Flag("length", 6, "Number of digits to generate"),
	)
	reg.MustRegister("passphrase-generator", passphraseGenerator,
		registry.Flag("count", 4, "Number of words to generate"),
		registry.Flag("words", 4, "Word count (alias of --count)"),
	)
	reg.MustRegister("jwt-decoder", jwtDecoder)
	reg.MustRegister("random-base64", randomBase64,
		registry.Flag("length", 32, "Number of random bytes"),
	)
	reg.MustRegister("random-hex", randomHex,
		registry.Flag("length", 16, "Number of random bytes"),
	)
	reg.MustRegister("exif-viewer", exifViewer,
		inputPath,
	)
	reg.MustRegister("exif-remover", exifRemover,
		inputPath,
		binaryOutput,
	)
}
