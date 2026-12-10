package app

import "sort"

type Field struct {
	ID, Label, Kind, Placeholder string
	Options                      []string
	Value                        string
}

var toolGroups = []struct {
	Name  string
	Slugs []string
}{
	{"Data", []string{"json", "json-explorer", "convert", "sql", "xml", "uuid", "numbers"}},
	{"Text", []string{"diff", "text", "unicode", "regex"}},
	{"Encoding", []string{"encoding", "qr"}},
	{"Time", []string{"time", "cron"}},
	{"Networking", []string{"dns", "ip"}},
	{"Security", []string{"tokens", "hashes", "certificates", "passwords", "chmod"}},
	{"Web", []string{"urls", "http", "colors"}},
}

func registerTool(tool Tool) { Tools = append(Tools, tool) }

func toolCategories() []string {
	categories := make([]string, len(toolGroups))
	for i, group := range toolGroups {
		categories[i] = group.Name
	}
	return categories
}

func orderedTools() []Tool {
	tools := append([]Tool(nil), Tools...)
	rank := make(map[string]int)
	for _, group := range toolGroups {
		for _, slug := range group.Slugs {
			rank[slug] = len(rank)
		}
	}
	sort.SliceStable(tools, func(i, j int) bool { return rank[tools[i].Slug] < rank[tools[j].Slug] })
	return tools
}

type Action struct{ ID, Label string }
type Tool struct {
	Slug, Name, Description, Category, Icon string
	Fields                                  []Field
	Actions                                 []Action
}

func (t Tool) InputLimit() string {
	limits := map[string]string{
		"dns": "4 KiB", "ip": "256 bytes", "json-explorer": "256 KiB", "sql": "256 KiB",
		"chmod": "32 bytes", "http": "64 KiB", "passwords": "8–128 characters / 4–12 words", "text": "256 KiB", "regex": "256 KiB", "numbers": "4 KiB", "colors": "256 bytes", "xml": "64 KiB", "unicode": "64 KiB", "cron": "512 bytes", "qr": "2 KiB", "certificates": "256 KiB",
	}
	if limit := limits[t.Slug]; limit != "" {
		return limit
	}
	return "1 MiB"
}

func selectField(id, label string, options ...string) Field {
	return Field{ID: id, Label: label, Kind: "select", Options: options}
}
func inputField(id, label, kind, placeholder string) Field {
	return Field{ID: id, Label: label, Kind: kind, Placeholder: placeholder}
}

var Tools = []Tool{
	{"json", "JSON formatter", "Format, minify and validate JSON without changing values.", "Data", "{ }", []Field{selectField("indent", "Indentation", "2 spaces", "4 spaces", "Tabs"), inputField("input", "JSON", "textarea", "Paste JSON")}, []Action{{"format", "Format"}, {"minify", "Minify"}, {"validate", "Validate"}}},
	{"tokens", "Token inspector", "Read JWT and PASETO messages, claims and footers.", "Security", "◇", []Field{selectField("mode", "Token format", "JWT", "PASETO"), inputField("input", "Token", "textarea", "Paste a JWT or PASETO token")}, []Action{{"inspect", "Inspect"}}},
	{"time", "Time converter", "Convert Unix timestamps and ISO dates with explicit units.", "Time", "◷", []Field{selectField("mode", "Input format", "Unix seconds", "Unix milliseconds", "ISO 8601"), selectField("zone", "Display time zone", "UTC", "Browser local"), inputField("input", "Timestamp or date", "text", "Enter a timestamp or date with an explicit offset")}, []Action{{"convert", "Convert"}}},
	{"urls", "URL editor", "Inspect URL components and repeated query parameters.", "Web", "↗", []Field{inputField("input", "URL", "textarea", "https://example.com/search?tag=go&tag=web#results")}, []Action{{"parse", "Parse"}}},
	{"uuid", "UUID generator", "Generate UUID v4/v7 and inspect identifiers.", "Data", "#", []Field{selectField("mode", "Version", "UUID v4", "UUID v7"), selectField("count", "Count", "1", "5", "10"), inputField("input", "UUID to inspect", "text", "Enter a UUID to inspect")}, []Action{{"generate", "Generate"}, {"inspect", "Inspect"}}},
	{"diff", "Text diff", "Compare two texts, line by line.", "Text", "±", []Field{inputField("input", "Original", "textarea", "Paste the original text"), inputField("right", "Changed", "textarea", "Paste the changed text")}, []Action{{"compare", "Compare"}}},
	{"hashes", "Hashes & random data", "SHA hashes, HMAC and secure random strings.", "Security", "⌁", []Field{selectField("mode", "Operation", "SHA-256", "SHA-384", "SHA-512", "HMAC-SHA-256 generate", "HMAC-SHA-256 verify", "Secure random string"), inputField("input", "Message", "textarea", "Enter UTF-8 text"), inputField("key", "HMAC key (UTF-8)", "password", "Key stays in this tool"), inputField("signature", "Expected HMAC (hex)", "text", "For verification"), Field{ID: "length", Label: "Random string length", Kind: "number", Placeholder: "32", Value: "32"}, selectField("alphabet", "Alphabet", "Letters and digits", "Hex", "URL-safe")}, []Action{{"run", "Run"}}},
	{"dns", "DNS lookup", "Look up records through the configured DNS resolver.", "Networking", "◎", []Field{selectField("record-type", "Record type", "A", "AAAA", "CNAME", "MX", "TXT", "NS", "SOA", "PTR", "CAA"), inputField("input", "Name or IP address", "text", "example.com")}, []Action{{"lookup", "Lookup"}}},
}
