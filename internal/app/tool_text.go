package app

func init() {
	registerTool(Tool{
		Slug: "text", Name: "Text utilities", Category: "Text", Icon: "Aa",
		Description: "Count text, sort or deduplicate lines, and convert letter case.",
		Fields: []Field{
			selectField("mode", "Operation", "Analyze", "Sort ascending", "Sort descending", "Deduplicate lines", "Uppercase", "Lowercase", "snake_case", "kebab-case", "camelCase", "PascalCase"),
			selectField("comparison", "Line comparison", "Case sensitive", "Ignore case"),
			selectField("blanks", "Empty lines", "Keep empty lines", "Remove empty lines"),
			inputField("input", "Text", "textarea", "Paste text or lines to transform"),
		},
		Actions: []Action{{ID: "run", Label: "Run"}},
	})
}
