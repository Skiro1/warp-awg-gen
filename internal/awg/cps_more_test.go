package awg

import (
	"strings"
	"testing"
)

func TestGenerateCPS_MaskProfiles(t *testing.T) {
	masks := []string{"quic", "dns", "sip", "random"}
	for _, m := range masks {
		t.Run(m, func(t *testing.T) {
			cps := GenerateCPS(m)
			if cps.I1 == "" {
				t.Fatal("i1 empty")
			}
			if !strings.HasPrefix(cps.I1, "<b 0x") {
				t.Fatalf("i1 prefix: %s", cps.I1[:20])
			}
			for i, v := range []string{cps.I2, cps.I3, cps.I4, cps.I5} {
				if v == "" {
					t.Fatalf("i%d empty", i+2)
				}
				if !strings.Contains(v, "<b 0x") {
					t.Fatalf("i%d bad: %q", i+2, v)
				}
			}
		})
	}
}

func TestGenerateCPS_NoneVariants(t *testing.T) {
	for _, m := range []string{"none", ""} {
		t.Run("mask_"+m, func(t *testing.T) {
			cps := GenerateCPS(m)
			if cps.I1+cps.I2+cps.I3+cps.I4+cps.I5 != "" {
				t.Fatalf("%+v", cps)
			}
		})
	}
}

func TestGenerateCPS_I1IsKnownPayload(t *testing.T) {
	known := map[string]bool{}
	for _, p := range warpCPSPayloads {
		known[p] = true
	}
	for i := 0; i < 10; i++ {
		cps := GenerateCPS("random")
		if !known[cps.I1] {
			t.Fatal("I1 not from known payloads")
		}
	}
}

func TestGenerateCPS_Randomness(t *testing.T) {
	// Very small chance of collision; acceptable.
	a := GenerateCPS("random")
	b := GenerateCPS("random")
	if a.I2 == b.I2 && a.I3 == b.I3 && a.I4 == b.I4 && a.I5 == b.I5 {
		t.Fatal("expected different random padding")
	}
}

func TestGenerateExtraCPS_Ranges(t *testing.T) {
	// dns profile should be <= 2 blocks and lengths 12-48 bytes => hex 24-96 chars per block
	for i := 0; i < 20; i++ {
		s := generateExtraCPS(1, 2, 12, 48)
		blocks := strings.Count(s, "<b 0x")
		if blocks < 1 || blocks > 2 {
			t.Fatalf("blocks=%d s=%s", blocks, s)
		}
	}
}

func TestGenerateExtraCPS_MinMaxSwapped(t *testing.T) {
	s := generateExtraCPS(5, 1, 50, 10) // should normalize
	if s == "" {
		t.Fatal("empty")
	}
	if !strings.Contains(s, "<b 0x") {
		t.Fatal(s)
	}
}
