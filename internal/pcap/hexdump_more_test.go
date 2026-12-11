package pcap

import (
	"strings"
	"testing"
)

func TestHexToCPS_Table(t *testing.T) {
	valid := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	tests := []struct {
		name      string
		in        string
		wantEmpty bool
		want      string
	}{
		{"valid_lower", valid, false, "<b 0x" + valid + ">"},
		{"valid_upper", strings.ToUpper(valid), false, "<b 0x" + strings.ToUpper(valid) + ">"},
		{"with_spaces", "01 23 45 67 89 ab cd ef 01 23 45 67 89 ab cd ef 01 23 45 67 89 ab cd ef 01 23 45 67 89 ab cd ef", false, "<b 0x" + valid + ">"},
		{"with_colons", "01:23:45:67:89:ab:cd:ef:01:23:45:67:89:ab:cd:ef:01:23:45:67:89:ab:cd:ef:01:23:45:67:89:ab:cd:ef", false, "<b 0x" + valid + ">"},
		{"with_newlines", "0123456789abcdef\n0123456789abcdef\n0123456789abcdef\n0123456789abcdef", false, "<b 0x" + valid + ">"},
		{"too_short_62", strings.Repeat("a", 62), true, ""},
		{"too_short_empty", "", true, ""},
		{"odd_len_65", valid + "a", true, ""},
		{"odd_len_3", "abc", true, ""},
		{"non_hex_only", "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", true, ""},
		{"min_64", strings.Repeat("0", 64), false, "<b 0x" + strings.Repeat("0", 64) + ">"},
		{"long_128", strings.Repeat("ab", 64), false, "<b 0x" + strings.Repeat("ab", 64) + ">"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := HexToCPS(tc.in)
			if tc.wantEmpty {
				if got != "" {
					t.Fatalf("expected empty, got %q", got)
				}
				return
			}
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
