package client

import "testing"

// All values below are synthetic.
func TestSanitizeControllerErrorMessageRedactsDocumentedValues(t *testing.T) {
	tests := []struct {
		name, message, want string
	}{
		{"authorization header", "rejected Authorization: Bearer example123", "rejected Authorization: [redacted]"},
		{"authorization parameters", `Authorization: Digest username="example", response=example123`, "Authorization: [redacted]"},
		{"cookie header", "Cookie: first=example1; second=example2", "Cookie: [redacted]"},
		{"bearer value", "bearer example123 was rejected", "bearer [redacted] was rejected"},
		{"prefixed key", "field x_passphrase=example12 is too short", "field x_passphrase=[redacted] is too short"},
		{"hyphenated key", "X-API-Key: example12, retry", "X-API-Key: [redacted], retry"},
		{"suffixed key", "token_value=example12 is invalid", "token_value=[redacted] is invalid"},
		{"quoted secret with apostrophe", "password='it's example' is invalid", "password=[redacted] is invalid"},

		{"IPv6 prefix", "prefix 2001:db8:1234::/64 overlaps", "prefix [redacted] overlaps"},
		{"IPv6 trailing zeros", "address 2001:db8:: is invalid", "address [redacted] is invalid"},
		{"IPv6 trailing zeros at end", "invalid address 2001:db8::", "invalid address [redacted]"},
		{"IPv6 longest compressed form", "address 1:2:3:4:5:6:7:: is invalid", "address [redacted] is invalid"},
		{"IPv6 full form", "address 2001:db8:0:0:0:0:0:1 is invalid", "address [redacted] is invalid"},
		{"IPv6 loopback", "address ::1 is invalid", "address [redacted] is invalid"},

		{"quote after apostrophe", "Network can't use name 'Example SSID'", "Network can't use name [redacted]"},
		{"apostrophe inside quote", "name 'Example's SSID' is taken", "name [redacted] is taken"},
		{"possessive inside quote", "name 'Examples' SSID' is taken", "name [redacted] is taken"},
		{"two quotes", "name 'Example' conflicts with 'Other'", "name [redacted] conflicts with [redacted]"},
		{"punctuation inside quote", "name 'Example!' is taken", "name [redacted] is taken"},
		{"unterminated quote", "can't use 'Example SSID", "can't use [redacted]"},
		{"double quote after apostrophe", `can't use "Example SSID"`, "can't use [redacted]"},
		{"backtick after apostrophe", "can't use `Example SSID`", "can't use [redacted]"},
		{"unterminated double quote", `can't use "Example SSID`, "can't use [redacted]"},
		{"bearer inside double quotes", `invalid name "Example bearer abc"`, "invalid name [redacted]"},
		{"bearer inside backticks", "invalid name `Example bearer abc`", "invalid name [redacted]"},
		{"bearer inside single quotes", "invalid name 'Example bearer abc'", "invalid name [redacted]"},
		{"key inside quotes", `invalid name "Example token=abc" here`, "invalid name [redacted] here"},
		{"URL inside quotes", `invalid name "Example https://example.test/a" here`, "invalid name [redacted] here"},
		{"secret after odd quote", `5" name, password="Example one" is short`, "5[redacted]"},
		{"secret after apostrophe", "can't set password=it'sexample1 here", "can[redacted] here"},
		{"apostrophe only", "network can't be changed", "network can't be changed"},
		{"plain message", "vlan must be from 1 to 4009", "vlan must be from 1 to 4009"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := sanitizeControllerErrorMessage(tt.message, false)
			if !ok || got != tt.want {
				t.Fatalf("sanitized = (%q, %t), want (%q, true)", got, ok, tt.want)
			}
		})
	}
}

func TestSanitizeControllerErrorMessageKeepsSchemaTypeAfterApostrophe(t *testing.T) {
	const message = "can't use type 'tcp' for 'Example SSID'"
	const want = "can't use type 'tcp' for [redacted]"
	if got, ok := sanitizeControllerErrorMessage(message, true); !ok || got != want {
		t.Fatalf("sanitized = (%q, %t), want (%q, true)", got, ok, want)
	}
}
