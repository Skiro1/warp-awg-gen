package pcap

import (
	"fmt"
	"strings"
)

func HexToCPS(hexStr string) string {
	cleaned := strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
			return r
		}
		return -1
	}, hexStr)

	// Need at least 32 bytes (64 hex chars) and an even-length hex string.
	if len(cleaned) < 64 || len(cleaned)%2 != 0 {
		return ""
	}

	return fmt.Sprintf("<b 0x%s>", cleaned)
}
