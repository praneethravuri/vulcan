package data

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("json-formatter", jsonFormatter,
		registry.DecimalFlag("indent", 2, "Spaces per indentation level"),
		registry.Flag("minify", false, "Emit compact JSON"),
	)
	reg.MustRegister("json-validator", jsonValidator)
	reg.MustRegister("json-minifier", jsonMinifier)
	reg.MustRegister("csv-to-json", csvToJSON)
	reg.MustRegister("yaml-json", yamlJSON,
		registry.Flag("to", "json", "Output format (json or yaml)"),
	)
	reg.MustRegister("toml-json", tomlJSON,
		registry.Flag("to", "json", "Output format (json or toml)"),
	)
	reg.MustRegister("json-diff", jsonDiff)
	reg.MustRegister("json-patch", jsonPatch)
	reg.MustRegister("jsonl-validator", jsonlValidator)
	reg.MustRegister("jsonl-json", jsonlJSON,
		registry.Flag("to", "json", "Output format (json or jsonl)"),
	)

	reg.MustRegister("csv-to-tsv", csvToTSV)
	reg.MustRegister("tsv-to-csv", tsvToCSV)
	reg.MustRegister("csv-delimiter-converter", csvDelimiterConverter,
		registry.Flag("from", ",", "Input delimiter"),
		registry.Flag("to", "\t", "Output delimiter"),
	)
	reg.MustRegister("csv-formatter", csvFormatter)
	reg.MustRegister("csv-validator", csvValidator)
	reg.MustRegister("csv-cleaner", csvCleaner)
	reg.MustRegister("csv-duplicates", csvDuplicates)
	reg.MustRegister("csv-missing", csvMissing)
	reg.MustRegister("csv-analyzer", csvAnalyzer)
	reg.MustRegister("csv-chart", csvChart,
		registry.BoolValueFlag("header", true, "Skip the header row"),
	)
	reg.MustRegister("csv-merge-columns", csvMergeColumns,
		registry.DecimalFlag("a", 1, "First column number (1-based)"),
		registry.DecimalFlag("b", 2, "Second column number (1-based)"),
		registry.Flag("sep", " ", "Text to place between merged values"),
	)
	reg.MustRegister("csv-split-column", csvSplitColumn,
		registry.DecimalFlag("column", 1, "Column number (1-based)"),
		registry.Flag("sep", " ", "Text to split on"),
	)
	reg.MustRegister("csv-sort-filter", csvSortFilter,
		registry.DecimalFlag("column", 1, "Column number (1-based)"),
		registry.Flag("contains", "", "Only keep rows containing this text in the selected column"),
		registry.BoolValueFlag("header", true, "Treat the first row as a header"),
	)
	reg.MustRegister("csv-to-sql", csvToSQL,
		registry.Flag("table", "data", "SQL table name"),
	)
	reg.MustRegister("json-to-csv", jsonToCSV)
	reg.MustRegister("json-to-sql", jsonToSQL,
		registry.Flag("table", "data", "SQL table name"),
	)
	reg.MustRegister("json-to-typescript", jsonToTypescript)
	reg.MustRegister("json-escape", jsonEscape)
	reg.MustRegister("json-unescape", jsonUnescape)
	reg.MustRegister("json-sort-keys", jsonSortKeys)
	reg.MustRegister("json-flatten", jsonFlatten)
	reg.MustRegister("json-unflatten", jsonUnflatten)
	reg.MustRegister("json-path", jsonPath,
		registry.Flag("path", "", "JSON path expression"),
	)
	reg.MustRegister("json-schema", jsonSchema,
		registry.Flag("mode", "infer", "Operation (infer or validate)"),
	)
	reg.MustRegister("mock-csv", mockCSV,
		registry.DecimalFlag("rows", 3, "Number of rows"),
	)
	reg.MustRegister("mock-data-generator", mockDataGenerator,
		registry.Flag("count", 3, "Number of records to generate"),
	)
	reg.MustRegister("statistics-calculator", statisticsCalculator)
	reg.MustRegister("standard-deviation", standardDeviation)
	reg.MustRegister("percentile-calculator", percentileCalculator,
		registry.Flag("p", 50.0, "Percentile to compute"),
	)
}
