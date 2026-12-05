package text

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("character-counter", characterCounter)
	reg.MustRegister("case-converter", caseConverter)
	reg.MustRegister("lowercase", lowerCase)
	reg.MustRegister("uppercase", upperCase)
	reg.MustRegister("lorem-ipsum", loremIpsum)
	reg.MustRegister("find-replace", findReplace)
	reg.MustRegister("text-diff", textDiff)
	reg.MustRegister("markdown-to-html", markdownToHTML)
}
