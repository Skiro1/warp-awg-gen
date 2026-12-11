package awg

import (
	"strings"
	"testing"
)

func TestBuild_AWG31FieldsCustom(t *testing.T) {
	p := GenerateDefaultParams()
	p.HeaderProtectionKey = "mykey"
	p.ContentPaddingAddition = "1-2"
	p.RekeyAfterTime = "3-4"
	p.RekeyTimeout = "5-6"
	p.RejectAfterTime = "7-8"
	p.KeepaliveTimeout = "9-10"
	p.MaxHandshakeAttempts = "11-12"
	p.RandomTrailers = "off"
	p.DisableCookies = "off"
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: p, CPS: &CPSPackets{}, Endpoint: "e:1", Keepalive: 25, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"HeaderProtectionKey = mykey",
		"ContentPaddingAddition = 1-2",
		"RekeyAfterTime = 3-4",
		"RekeyTimeout = 5-6",
		"RejectAfterTime = 7-8",
		"KeepaliveTimeout = 9-10",
		"MaxHandshakeAttempts = 11-12",
		"RandomTrailers = off",
		"DisableCookies = off",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q", want)
		}
	}
}
