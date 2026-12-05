package developer

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("base64", base64Encode)
	reg.MustRegister("base64-decode", base64Decode)
	reg.MustRegister("hash-generator", hashGenerator)
	reg.MustRegister("uuid-generator", uuidGenerator)
	reg.MustRegister("url-encoder", urlEncoder)
	reg.MustRegister("url-decoder", urlDecoder)
	reg.MustRegister("chmod-calculator", chmodCalculator)
	reg.MustRegister("html-entities", htmlEntities)
	reg.MustRegister("http-status", httpStatus)
	reg.MustRegister("regex-tester", regexTester)
	reg.MustRegister("url-parser", urlParser)
	reg.MustRegister("xml-formatter", xmlFormatter)
	reg.MustRegister("subnet-calculator", subnetCalculator)
	reg.MustRegister("user-agent", userAgent)
}
