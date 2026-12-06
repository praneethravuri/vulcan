package developer

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	inputPath := registry.Flag("in", "", "Input file or directory path")

	reg.MustRegister("base64", base64Encode)
	reg.MustRegister("base64-decode", base64Decode)
	reg.MustRegister("hash-generator", hashGenerator,
		registry.Flag("algo", "sha256", "Hash algorithm"),
		registry.Flag("key", "", "HMAC key when using an HMAC algorithm"),
	)
	reg.MustRegister("uuid-generator", uuidGenerator,
		registry.Flag("count", 1, "Number of UUIDs to generate"),
		registry.Flag("version", 4, "UUID version (4)"),
	)
	reg.MustRegister("url-encoder", urlEncoder)
	reg.MustRegister("url-decoder", urlDecoder)
	reg.MustRegister("chmod-calculator", chmodCalculator)
	reg.MustRegister("html-entities", htmlEntities,
		registry.Flag("mode", "encode", "Conversion mode"),
	)
	reg.MustRegister("http-status", httpStatus)
	reg.MustRegister("regex-tester", regexTester,
		registry.Flag("pattern", "", "Regular expression"),
	)
	reg.MustRegister("url-parser", urlParser)
	reg.MustRegister("xml-formatter", xmlFormatter)
	reg.MustRegister("subnet-calculator", subnetCalculator)
	reg.MustRegister("user-agent", userAgent)

	reg.MustRegister("snake-case", caseTool("snake"))
	reg.MustRegister("kebab-case", caseTool("kebab"))
	reg.MustRegister("camel-case", caseTool("camel"))
	reg.MustRegister("pascal-case", caseTool("pascal"))
	reg.MustRegister("constant-case", caseTool("constant"))
	reg.MustRegister("dot-case", caseTool("dot"))
	reg.MustRegister("path-case", caseTool("path"))
	reg.MustRegister("sentence-case", caseTool("sentence"))
	reg.MustRegister("title-case", caseTool("title"))
	reg.MustRegister("slug-generator", slugGenerator)

	reg.MustRegister("base32-encoder", base32Encoder,
		registry.Flag("mode", "encode", "Conversion mode"),
	)
	reg.MustRegister("hex-encoder", hexEncoder)
	reg.MustRegister("hex-decoder", hexDecoder)
	reg.MustRegister("hex-viewer", hexViewer,
		inputPath,
	)
	reg.MustRegister("rot13", rot13)
	reg.MustRegister("ascii-converter", asciiConverter,
		registry.Flag("mode", "to-codes", "Conversion mode"),
	)
	reg.MustRegister("binary-converter", baseConverter(2),
		registry.Flag("mode", "encode", "Conversion mode"),
	)
	reg.MustRegister("octal-converter", baseConverter(8),
		registry.Flag("mode", "encode", "Conversion mode"),
	)
	reg.MustRegister("number-base-converter", numberBaseConverter,
		registry.DecimalFlag("from", 10, "Input radix"),
		registry.DecimalFlag("to", 16, "Output radix"),
	)
	reg.MustRegister("code-point-converter", codePointConverter,
		registry.Flag("mode", "to", "Conversion mode"),
	)
	reg.MustRegister("unicode-inspector", unicodeInspector)
	reg.MustRegister("ascii-table", asciiTable)

	reg.MustRegister("regex-escape", regexEscape)
	reg.MustRegister("regex-match-extractor", regexMatchExtractor,
		registry.Flag("pattern", "", "Regular expression"),
	)
	reg.MustRegister("regex-splitter", regexSplitter,
		registry.Flag("pattern", `\s+`, "Regular expression"),
	)
	reg.MustRegister("regex-library", regexLibrary,
		registry.Flag("name", "", "Name of the pattern to show"),
	)
	reg.MustRegister("html-decode", htmlDecode)
	reg.MustRegister("html-formatter", htmlFormatter)
	reg.MustRegister("html-minifier", htmlMinifier)
	reg.MustRegister("css-formatter", cssFormatter)
	reg.MustRegister("css-minifier", cssMinifier)
	reg.MustRegister("yaml-formatter", yamlFormatter)
	reg.MustRegister("xml-validator", xmlValidator)
	reg.MustRegister("sql-formatter", sqlFormatter)
	reg.MustRegister("sql-minifier", sqlMinifier)
	reg.MustRegister("sql-in-clause", sqlInClause,
		registry.BoolValueFlag("quote", true, "Quote SQL string values"),
	)
	reg.MustRegister("sql-insert-generator", sqlInsertGenerator,
		registry.Flag("columns", "", "Comma-separated column names"),
		registry.Flag("table", "table", "SQL table name"),
	)
	reg.MustRegister("query-string-builder", queryStringBuilder)
	reg.MustRegister("query-string-parser", queryStringParser)
	reg.MustRegister("url-cleaner", urlCleaner)
	reg.MustRegister("utm-builder", utmBuilder,
		registry.Flag("campaign", "", "UTM campaign (alias of --utm_campaign)"),
		registry.Flag("content", "", "UTM content (alias of --utm_content)"),
		registry.Flag("medium", "", "UTM medium (alias of --utm_medium)"),
		registry.Flag("source", "", "UTM source (alias of --utm_source)"),
		registry.Flag("term", "", "UTM term (alias of --utm_term)"),
		registry.Flag("url", "", "URL"),
		registry.Flag("utm_campaign", "", "UTM campaign (takes precedence over --campaign)"),
		registry.Flag("utm_content", "", "UTM content (takes precedence over --content)"),
		registry.Flag("utm_medium", "", "UTM medium (takes precedence over --medium)"),
		registry.Flag("utm_source", "", "UTM source (takes precedence over --source)"),
		registry.Flag("utm_term", "", "UTM term (takes precedence over --term)"),
	)
	reg.MustRegister("whitespace-visualizer", whitespaceVisualizer)
	reg.MustRegister("diff-checker", diffChecker)
	reg.MustRegister("px-to-rem", pxToRem,
		registry.Flag("base", 16.0, "Base size in pixels"),
	)
	reg.MustRegister("clamp-generator", clampGenerator,
		registry.Flag("max", "2rem", "Maximum CSS length"),
		registry.Flag("min", "1rem", "Minimum CSS length"),
		registry.Flag("preferred", "2vw", "Preferred CSS length"),
	)
	reg.MustRegister("viewport-calculator", viewportCalculator,
		registry.Option{Name: "px", Type: "float64", Help: "Size in pixels"},
		registry.Flag("width", 1440, "Width in pixels"),
	)

	reg.MustRegister("cidr-splitter", cidrSplitter,
		registry.Option{Name: "prefix", Type: "int", Decimal: true, Help: "Target prefix length (default: input prefix + 1)"},
	)
	reg.MustRegister("ip-converter", ipConverter)
	reg.MustRegister("ip-range-to-cidr", ipRangeToCIDR)
	reg.MustRegister("ipv6-calculator", ipv6Calculator)
	reg.MustRegister("git-branch-name", gitBranchName,
		registry.Flag("prefix", "", "Prefix to add to the branch name"),
	)
	reg.MustRegister("git-commands", gitCommands)
	reg.MustRegister("github-url-parser", githubURLParser)
	reg.MustRegister("gitignore-generator", gitignoreGenerator,
		registry.Flag("stack", "go", "Project stack for the ignore rules"),
	)
	reg.MustRegister("conventional-commit", conventionalCommit,
		registry.Flag("message", "update", "Commit message summary"),
		registry.Flag("scope", "", "Commit scope"),
		registry.Flag("type", "feat", "Conventional commit type"),
	)
	reg.MustRegister("rsa-key-generator", rsaKeyGenerator,
		registry.DecimalFlag("bits", 2048, "RSA key size in bits"),
	)
	reg.MustRegister("secret-generator", secretGenerator,
		registry.Flag("format", "hex", "Secret encoding (hex or base64)"),
		registry.Flag("length", 32, "Number of random bytes"),
	)
	reg.MustRegister("nanoid-generator", nanoidGenerator,
		registry.Flag("length", 21, "Number of characters to generate"),
	)
	reg.MustRegister("totp-generator", totpGenerator,
		registry.DecimalFlag("digits", 6, "Number of digits in each code"),
		registry.DecimalFlag("period", int64(30), "Time step in seconds"),
		registry.Flag("secret", "JBSWY3DPEHPK3PXP", "Base32 TOTP secret"),
	)
	reg.MustRegister("semver-parser", semverParser)
	reg.MustRegister("semver-calculator", semverCalculator,
		registry.Flag("bump", "patch", "Version part to increment (major, minor, patch)"),
	)
	reg.MustRegister("cron-helper", cronHelper,
		registry.Flag("expr", "*/5 * * * *", "Cron expression"),
	)
	reg.MustRegister("golden-ratio", goldenRatio)
	reg.MustRegister("grid-calculator", gridCalculator,
		registry.DecimalFlag("columns", 12, "Number of columns"),
		registry.DecimalFlag("gutter", 16, "Gap between columns in pixels"),
		registry.Flag("width", 1200, "Width in pixels"),
	)
	reg.MustRegister("morse-code", morseCode,
		registry.Flag("mode", "encode", "Conversion mode"),
	)

	reg.MustRegister("curl-generator", curlGenerator,
		registry.Flag("body", "", "HTTP request body"),
		registry.Flag("method", "GET", "HTTP request method"),
		registry.Flag("url", "https://example.com", "URL"),
	)
	reg.MustRegister("fetch-generator", fetchGenerator,
		registry.Flag("body", "", "HTTP request body"),
		registry.Flag("method", "GET", "HTTP request method"),
		registry.Flag("url", "https://example.com", "URL"),
	)
	reg.MustRegister("axios-generator", axiosGenerator,
		registry.Flag("method", "get", "HTTP request method"),
		registry.Flag("url", "https://example.com", "URL"),
	)
	reg.MustRegister("httpie-generator", httpieGenerator,
		registry.Flag("method", "GET", "HTTP request method"),
		registry.Flag("url", "https://example.com", "URL"),
	)
	reg.MustRegister("http-headers-reference", httpHeadersReference)
	reg.MustRegister("browser-info", browserInfo,
		registry.Flag("ua", "Mozilla/5.0", "User-Agent string"),
	)
	reg.MustRegister("mock-json", mockJSON,
		registry.Flag("count", 3, "Number of records to generate"),
	)
	reg.MustRegister("css-playground", cssPlayground)
	reg.MustRegister("html-playground", htmlPlayground)
	reg.MustRegister("color-tools", colorTools,
		registry.Flag("color", "#336699", "CSS color"),
	)
	reg.MustRegister("contrast-checker", contrastChecker,
		registry.Flag("bg", "#ffffff", "Background color"),
		registry.Flag("fg", "#000000", "Foreground color"),
	)
}
