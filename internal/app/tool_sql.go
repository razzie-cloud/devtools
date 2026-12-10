package app

func init() {
	registerTool(Tool{
		Slug: "sql", Name: "SQL formatter", Category: "Data", Icon: "SQL",
		Description: "Format SQL with an explicit dialect, without executing queries.",
		Fields: []Field{
			selectField("dialect", "SQL dialect", "PostgreSQL", "MySQL", "SQLite", "SQL Server", "Standard SQL"),
			selectField("indent", "Indentation", "2 spaces", "4 spaces", "Tabs"),
			inputField("input", "SQL", "textarea", "Paste a SQL query"),
		},
		Actions: []Action{{"format", "Format"}},
	})
}
