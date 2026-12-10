package app

func init() {
	registerTool(Tool{
		Slug: "xml", Name: "XML inspector", Category: "Data", Icon: "</>",
		Description: "Format XML, inspect namespaces and query bounded XPath paths.",
		Fields: []Field{
			selectField("indent", "Indentation", "2 spaces", "4 spaces", "Tabs"),
			inputField("input", "XML", "textarea", "Paste XML without a DTD"),
			inputField("xpath", "XPath 1.0 path", "text", "/catalog/item[@id='2']"),
			inputField("namespaces", "XPath namespaces (JSON)", "text", `{"p":"urn:example"}`),
		},
		Actions: []Action{{"format", "Format"}, {"minify", "Minify"}, {"inspect", "Inspect"}, {"xpath", "Query XPath"}},
	})
}
