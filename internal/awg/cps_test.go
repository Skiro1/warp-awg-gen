package awg

import "testing"

func TestGenerateCPS_None(t *testing.T) {
	cps := GenerateCPS("none")
	if cps.I1 != "" || cps.I2 != "" || cps.I3 != "" || cps.I4 != "" || cps.I5 != "" {
		t.Fatalf("expected empty CPS for none, got %+v", cps)
	}
	cps = GenerateCPS("")
	if cps.I1 != "" || cps.I2 != "" || cps.I3 != "" || cps.I4 != "" || cps.I5 != "" {
		t.Fatalf("expected empty CPS for empty mask, got %+v", cps)
	}
}

func TestGenerateCPS_MasksProducePackets(t *testing.T) {
	for _, mask := range []string{"quic", "dns", "sip", "random", "unknown"} {
		cps := GenerateCPS(mask)
		if cps.I1 == "" || cps.I2 == "" || cps.I3 == "" || cps.I4 == "" || cps.I5 == "" {
			t.Fatalf("mask %s produced empty field: %+v", mask, cps)
		}
		if len(cps.I1) < 1000 {
			t.Fatalf("mask %s: expected I1 to be real WARP payload, got len=%d", mask, len(cps.I1))
		}
	}
}
