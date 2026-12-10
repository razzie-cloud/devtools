package app

func init() {
	registerTool(Tool{
		Slug: "convert", Name: "YAML/CSV converter", Category: "Data", Icon: "⇄",
		Description: "Convert YAML, JSON and CSV with explicit conversion limits.",
		Fields: []Field{
			selectField("mode", "Conversion", "YAML to JSON", "JSON to YAML", "CSV to JSON", "JSON to CSV"),
			selectField("delimiter", "CSV delimiter", "Comma", "Semicolon", "Tab"),
			selectField("shape", "CSV rows", "Header objects", "Row arrays"),
			inputField("input", "Source data", "textarea", "Paste YAML, JSON or CSV"),
		},
		Actions: []Action{{ID: "convert", Label: "Convert"}},
	})
}
