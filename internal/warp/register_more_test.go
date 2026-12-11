package warp

import (
	"encoding/json"
	"testing"
)

func TestRandomHex_Length(t *testing.T) {
	for _, n := range []int{1, 2, 4, 8, 16} {
		s := randomHex(n)
		if len(s) != n*2 {
			t.Fatalf("n=%d len=%d s=%q", n, len(s), s)
		}
	}
}

func TestRandomHex_HexChars(t *testing.T) {
	s := randomHex(16)
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Fatalf("bad char %q in %q", c, s)
		}
	}
}

func TestBuildRegRequest_Fields(t *testing.T) {
	kp, _ := GenerateKeyPair()
	r := buildRegRequest(kp)
	if r.Key == "" {
		t.Fatal("key empty")
	}
	if r.Tos == "" {
		t.Fatal("tos empty")
	}
	if r.Model != "PC" {
		t.Fatal(r.Model)
	}
	if r.Locale != "en_US" {
		t.Fatal(r.Locale)
	}
	if len(r.SerialNumber) != 16 {
		t.Fatalf("serial len=%d", len(r.SerialNumber))
	}
}

func TestAPIResponse_Unmarshal(t *testing.T) {
	raw := `{"success":true,"result":{"id":"i","token":"t","warp_enabled":true,"account":{"account_type":"free","warp_plus":false,"license":""},"config":{"client_id":"c","peers":[{"public_key":"pk","endpoint":{"v4":"1.2.3.4:1","v6":"[::1]:1"}}],"interface":{"addresses":{"v4":"172.16.0.2/32","v6":"2606::1/128"}}}}}`
	var ar apiResponse
	if err := json.Unmarshal([]byte(raw), &ar); err != nil {
		t.Fatal(err)
	}
	if !ar.Success || ar.Result == nil {
		t.Fatal("bad parse")
	}
	if ar.Result.ID != "i" || ar.Result.Token != "t" {
		t.Fatal("id/token")
	}
	if ar.Result.Config.Addresses.V4 != "172.16.0.2/32" {
		t.Fatal("v4")
	}
}
