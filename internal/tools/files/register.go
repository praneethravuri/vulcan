package files

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("zip-create", zipCreate)
	reg.MustRegister("zip-browser", zipBrowser)
	reg.MustRegister("zip-tool", zipTool)
	reg.MustRegister("file-hash", fileHash)
	reg.MustRegister("checksum-verify", checksumVerify)
	reg.MustRegister("archive-inspect", archiveInspect)
	reg.MustRegister("gzip", gzipTool)
	reg.MustRegister("file-compare", fileCompare)
	reg.MustRegister("file-type-detector", fileTypeDetector)
	reg.MustRegister("mime-lookup", mimeLookup)
	reg.MustRegister("encrypt-file", encryptFile)
	reg.MustRegister("decrypt-file", decryptFile)
	reg.MustRegister("file-inspector", fileInspector)
	reg.MustRegister("file-size-analyzer", fileSizeAnalyzer)
	reg.MustRegister("folder-inspector", folderInspector)
	reg.MustRegister("duplicate-files", duplicateFiles)
	reg.MustRegister("batch-rename", batchRename)
}
