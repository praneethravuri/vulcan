package utilities

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("bytes-converter", bytesConverter)
	reg.MustRegister("unix-timestamp", unixTimestamp)
	reg.MustRegister("timestamp-converter", timestampConverter)
	reg.MustRegister("percentage-calculator", percentageCalculator)
	reg.MustRegister("temperature-converter", temperatureConverter)
	reg.MustRegister("roman-numerals", romanNumerals)
}
