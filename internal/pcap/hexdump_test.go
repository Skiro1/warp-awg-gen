package pcap

import "testing"

func TestHexToCPS(t *testing.T) {
	if got := HexToCPS("abc"); got != "" {
		t.Fatalf("short/odd should be empty, got %q", got)
	}
	if got := HexToCPS("ab"); got != "" {
		t.Fatalf("short should be empty, got %q", got)
	}
	valid := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	got := HexToCPS(valid)
	want := "<b 0x" + valid + ">"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	withSpaces := "01 23 45 67 89 ab cd ef 01 23 45 67 89 ab cd ef 01 23 45 67 89 ab cd ef 01 23 45 67 89 ab cd ef"
	if got := HexToCPS(withSpaces); got != want {
		t.Fatalf("spaces: got %q want %q", got, want)
	}
	oddLong := valid + "a" // 65 chars
	if got := HexToCPS(oddLong); got != "" {
		t.Fatalf("odd-length hex should be rejected, got %q", got)
	}
}
