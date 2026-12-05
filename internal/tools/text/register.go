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
	reg.MustRegister("text-encoding", textEncoding)
	reg.MustRegister("markdown-to-html", markdownToHTML)

	reg.MustRegister("word-counter", wordCounter)
	reg.MustRegister("line-counter", lineCounter)
	reg.MustRegister("sentence-counter", sentenceCounter)
	reg.MustRegister("paragraph-counter", paragraphCounter)
	reg.MustRegister("reading-time", readingTime)
	reg.MustRegister("text-analyzer", textAnalyzer)

	reg.MustRegister("trim-whitespace", trimWhitespace)
	reg.MustRegister("remove-empty-lines", removeEmptyLines)
	reg.MustRegister("remove-extra-spaces", removeExtraSpaces)
	reg.MustRegister("remove-duplicate-lines", removeDuplicateLines)
	reg.MustRegister("sort-lines", sortLines)
	reg.MustRegister("reverse-lines", reverseLines)
	reg.MustRegister("shuffle-lines", shuffleLines)
	reg.MustRegister("line-numbers", lineNumbers)

	reg.MustRegister("extract-emails", extractEmails)
	reg.MustRegister("extract-urls", extractURLs)
	reg.MustRegister("extract-hashtags", extractHashtags)
	reg.MustRegister("extract-mentions", extractMentions)
	reg.MustRegister("extract-numbers", extractNumbers)
	reg.MustRegister("extract-phone-numbers", extractPhoneNumbers)

	reg.MustRegister("bold-text-generator", boldTextGenerator)
	reg.MustRegister("italic-text-generator", italicTextGenerator)
	reg.MustRegister("cursive-text-generator", cursiveTextGenerator)
	reg.MustRegister("bubble-text", bubbleText)
	reg.MustRegister("small-caps-text", smallCapsText)
	reg.MustRegister("upside-down-text", upsideDownText)
	reg.MustRegister("strikethrough-text", strikethroughText)
	reg.MustRegister("fancy-text-generator", fancyTextGenerator)
	reg.MustRegister("fancy-to-plain-text", fancyToPlainText)

	reg.MustRegister("strip-html-tags", stripHTMLTags)
	reg.MustRegister("smart-quotes", smartQuotes)
	reg.MustRegister("text-cleaner", textCleaner)
	reg.MustRegister("duplicate-word-finder", duplicateWordFinder)
	reg.MustRegister("repeated-phrase-finder", repeatedPhraseFinder)
	reg.MustRegister("text-redactor", textRedactor)

	reg.MustRegister("html-to-markdown", htmlToMarkdown)
	reg.MustRegister("markdown-toc", markdownTOC)
	reg.MustRegister("markdown-link-extractor", markdownLinkExtractor)
	reg.MustRegister("markdown-formatter", markdownFormatter)
	reg.MustRegister("markdown-preview", markdownPreview)
	reg.MustRegister("markdown-editor", markdownEditor)
	reg.MustRegister("markdown-diff", markdownDiff)

	reg.MustRegister("encrypt-text", encryptText)
	reg.MustRegister("decrypt-text", decryptText)
}
