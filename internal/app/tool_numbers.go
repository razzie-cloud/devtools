package app

func init() {
	registerTool(Tool{
		Slug: "numbers", Name: "Number converter", Category: "Data", Icon: "01",
		Description: "Convert integer bases, inspect bits and convert exact byte sizes.",
		Fields: []Field{
			selectField("mode", "Number operation", "Base conversion", "Bit inspection", "Byte sizes"),
			selectField("base", "Input base", "Decimal", "Binary", "Octal", "Hexadecimal"),
			selectField("width", "Bit width", "8", "16", "32", "64", "128", "256"),
			selectField("interpretation", "Bit interpretation", "Unsigned", "Signed two's complement"),
			selectField("from-unit", "From unit", "B", "kB", "MB", "GB", "TB", "PB", "EB", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"),
			selectField("to-unit", "To unit", "KiB", "B", "kB", "MB", "GB", "TB", "PB", "EB", "MiB", "GiB", "TiB", "PiB", "EiB"),
			inputField("input", "Number or byte amount", "textarea", "Enter a number in the selected base or unit"),
		},
		Actions: []Action{{ID: "convert", Label: "Convert"}},
	})
}
