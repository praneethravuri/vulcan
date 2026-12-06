package files

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	inputPath := registry.Flag("in", "", "Input file or directory path")
	binaryOutput := registry.Flag("out", "", "Output file path (omit for base64)")
	outputDir := registry.Flag("out", "", "Output directory")

	reg.MustRegister("zip-create", zipCreate,
		binaryOutput,
	)
	reg.MustRegister("zip-browser", zipBrowser,
		inputPath,
	)
	reg.MustRegister("zip-tool", zipTool,
		inputPath,
		outputDir,
	)
	reg.MustRegister("file-hash", fileHash,
		registry.Flag("algo", "sha256", "Hash algorithm"),
		inputPath,
	)
	reg.MustRegister("checksum-verify", checksumVerify,
		registry.Flag("algo", "sha256", "Hash algorithm"),
		inputPath,
	)
	reg.MustRegister("archive-inspect", archiveInspect,
		registry.Flag("format", "", "Archive format (zip, tar, or gzip). Omit to detect it"),
		inputPath,
	)
	reg.MustRegister("gzip", gzipTool,
		inputPath,
		registry.DecimalFlag("limit", defaultGzipDecodeLimit, "Maximum decompressed size in bytes"),
		registry.Flag("mode", "compress", "Operation (compress or decompress)"),
		binaryOutput,
	)
	reg.MustRegister("file-compare", fileCompare)
	reg.MustRegister("file-type-detector", fileTypeDetector,
		inputPath,
	)
	reg.MustRegister("mime-lookup", mimeLookup,
		inputPath,
	)
	reg.MustRegister("encrypt-file", encryptFile,
		inputPath,
		binaryOutput,
		registry.Flag("passphrase", "", "Encryption passphrase"),
	)
	reg.MustRegister("decrypt-file", decryptFile,
		inputPath,
		binaryOutput,
		registry.Flag("passphrase", "", "Encryption passphrase"),
	)
	reg.MustRegister("file-inspector", fileInspector,
		inputPath,
	)
	reg.MustRegister("folder-inspector", folderInspector,
		inputPath,
	)
	reg.MustRegister("duplicate-files", duplicateFiles,
		inputPath,
	)
	reg.MustRegister("batch-rename", batchRename,
		registry.Flag("apply", "false", "Set to true to apply the renames"),
		registry.Flag("find", "", "Filename text to replace"),
		registry.Flag("replace", "", "Replacement filename text"),
	)
}
