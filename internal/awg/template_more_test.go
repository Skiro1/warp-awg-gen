package awg

import (
	"strings"
	"testing"

	"warp-awg-gen/internal/warp"
)

func TestBuild_JcZeroOmitted(t *testing.T) {
	p := GenerateDefaultParams()
	p.Jc = 0
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: p, CPS: &CPSPackets{}, Endpoint: "e:1", Keepalive: 25, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Jc =") {
		t.Fatal(out)
	}
}

func TestBuild_JminJmaxZeroOmitted(t *testing.T) {
	p := GenerateDefaultParams()
	p.Jmin = 0
	p.Jmax = 0
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: p, CPS: &CPSPackets{}, Endpoint: "e:1", Keepalive: 25, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Jmin =") || strings.Contains(out, "Jmax =") {
		t.Fatal(out)
	}
}

func TestBuild_HValuesEmptyOmitted(t *testing.T) {
	p := GenerateDefaultParams()
	p.H1 = ""
	p.H2 = ""
	p.H3 = ""
	p.H4 = ""
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: p, CPS: &CPSPackets{}, Endpoint: "e:1", Keepalive: 25, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "H1 =") || strings.Contains(out, "H4 =") {
		t.Fatal(out)
	}
}

func TestBuild_CPSFieldsPresent(t *testing.T) {
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), CPS: &CPSPackets{I1: "i1", I2: "i2", I3: "i3", I4: "i4", I5: "i5"}, Endpoint: "e:1", Keepalive: 25, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"I1 = i1", "I2 = i2", "I3 = i3", "I4 = i4", "I5 = i5"} {
		if !strings.Contains(out, s) {
			t.Fatal(s)
		}
	}
}

func TestBuild_AddressesStripped(t *testing.T) {
	r := sampleWarp()
	r.Config.Addresses = warp.InterfaceAddresses{V4: "10.0.0.1/32", V6: "fd00::1/128"}
	wc := &WireConfig{WarpConfig: r, PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), CPS: &CPSPackets{}, Endpoint: "e:1", Keepalive: 25, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Address = 10.0.0.1, fd00::1") {
		t.Fatal(out)
	}
	if strings.Contains(out, "/32") || strings.Contains(out, "/128") {
		t.Fatal(out)
	}
}
