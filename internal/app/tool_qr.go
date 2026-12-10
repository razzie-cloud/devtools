package app

func init() {
	registerTool(Tool{
		Slug: "qr", Name: "QR code generator", Category: "Encoding", Icon: "▦",
		Description: "Generate QR codes locally and download SVG or PNG images.",
		Fields: []Field{
			selectField("correction", "Error correction", "M", "L", "Q", "H"),
			selectField("size", "Image size (pixels)", "512", "256", "1024"),
			inputField("input", "Text or URL", "textarea", "Enter text or a URL to encode"),
		},
		Actions: []Action{{ID: "generate", Label: "Generate"}},
	})
}
