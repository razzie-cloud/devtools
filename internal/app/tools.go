package app

type Field struct {
	ID, Label, Kind, Placeholder string
	Options                      []string
}
type Action struct{ ID, Label string }
type Tool struct {
	Slug, Name, Description, Category, Icon string
	Fields                                  []Field
	Actions                                 []Action
}

func selectField(id, label string, options ...string) Field {
	return Field{ID: id, Label: label, Kind: "select", Options: options}
}
func inputField(id, label, kind, placeholder string) Field {
	return Field{ID: id, Label: label, Kind: kind, Placeholder: placeholder}
}

var Tools = []Tool{
	{"json", "JSON formatter", "Format, minify and validate JSON without changing values.", "Data", "{ }", []Field{selectField("indent", "Indentation", "2 spaces", "4 spaces", "Tabs"), inputField("input", "JSON", "textarea", "Paste JSON")}, []Action{{"format", "Format"}, {"minify", "Minify"}, {"validate", "Validate"}}},
	{"tokens", "Token inspector", "Read JWT and PASETO messages, claims and footers.", "Data", "◇", []Field{selectField("mode", "Token format", "JWT", "PASETO"), inputField("input", "Token", "textarea", "Paste a JWT or PASETO token")}, []Action{{"inspect", "Inspect"}}},
	{"time", "Time converter", "Convert Unix timestamps and ISO dates with explicit units.", "Data", "◷", []Field{selectField("mode", "Input format", "Unix seconds", "Unix milliseconds", "ISO 8601"), selectField("zone", "Display time zone", "UTC", "Browser local"), inputField("input", "Timestamp or date", "text", "Enter a timestamp or date with an explicit offset")}, []Action{{"convert", "Convert"}}},
	{"encoding", "Encoding", "Encode and decode Base64, Base64URL and URL components.", "Text", "A↔", []Field{selectField("mode", "Encoding", "Base64", "Base64URL", "URL component"), selectField("operation", "Action", "Encode", "Decode"), inputField("input", "Text", "textarea", "Enter UTF-8 text or encoded data")}, []Action{{"run", "Run"}}},
	{"urls", "URL editor", "Inspect URL components and repeated query parameters.", "Text", "↗", []Field{inputField("input", "URL", "textarea", "https://example.com/search?tag=go&tag=web#results")}, []Action{{"parse", "Parse"}}},
	{"uuid", "UUID generator", "Generate UUID v4/v7 and inspect identifiers.", "Data", "#", []Field{selectField("mode", "Version", "UUID v4", "UUID v7"), selectField("count", "Count", "1", "5", "10"), inputField("input", "UUID to inspect", "text", "Enter a UUID to inspect")}, []Action{{"generate", "Generate"}, {"inspect", "Inspect"}}},
	{"diff", "Text diff", "Compare two texts, line by line.", "Text", "±", []Field{inputField("input", "Original", "textarea", "Paste the original text"), inputField("right", "Changed", "textarea", "Paste the changed text")}, []Action{{"compare", "Compare"}}},
	{"hashes", "Hashes & random data", "SHA hashes, HMAC and secure random strings.", "Security", "⌁", []Field{selectField("mode", "Operation", "SHA-256", "SHA-384", "SHA-512", "HMAC-SHA-256 generate", "HMAC-SHA-256 verify", "Secure random string"), inputField("input", "Message", "textarea", "Enter UTF-8 text"), inputField("key", "HMAC key (UTF-8)", "password", "Key stays in this tool"), inputField("signature", "Expected HMAC (hex)", "text", "For verification"), inputField("length", "Random string length", "number", "32"), selectField("alphabet", "Alphabet", "Letters and digits", "Hex", "URL-safe")}, []Action{{"run", "Run"}}},
	{"dns", "DNS lookup", "Look up records through the configured DNS resolver.", "Networking", "◎", []Field{selectField("record-type", "Record type", "A", "AAAA", "CNAME", "MX", "TXT", "NS", "SOA", "PTR", "CAA"), inputField("input", "Name or IP address", "text", "example.com")}, []Action{{"lookup", "Lookup"}}},
}
