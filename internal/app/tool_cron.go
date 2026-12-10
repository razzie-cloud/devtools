package app

func init() {
	registerTool(Tool{
		Slug: "cron", Name: "Cron explorer", Category: "Time", Icon: "◴",
		Description: "Explain five-field cron expressions and preview runs in a time zone.",
		Fields: []Field{
			inputField("input", "Cron expression (5 fields)", "text", "0 9 * * MON-FRI"),
			{ID: "zone", Label: "IANA time zone", Kind: "text", Placeholder: "Europe/Budapest", Value: "UTC"},
			inputField("reference", "Preview after (ISO 8601, optional)", "text", "Leave empty to use the current time"),
		},
		Actions: []Action{{ID: "preview", Label: "Explain and preview"}},
	})
}
