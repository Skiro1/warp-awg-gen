package awg

import (
	"strings"
	"testing"

	"warp-awg-gen/internal/warp"
)

func sampleWarp() *warp.RegistrationResponse {
	return &warp.RegistrationResponse{
		Config: &warp.RegistrationConfig{
			Addresses: warp.InterfaceAddresses{V4: "172.16.0.2/32", V6: "2606:4700:110::1/128"},
			Peers:     []warp.PeerInfo{{PublicKey: "peerpub"}},
		},
	}
}

func TestBuild_Basic(t *testing.T) {
	wc := &WireConfig{
		WarpConfig: sampleWarp(),
		PrivateKey: make([]byte, 32),
		Params:     GenerateDefaultParams(),
		CPS:        &CPSPackets{I1: "<b 0xaa>"},
		DNS:        "1.1.1.1",
		Endpoint:   "1.2.3.4:2408",
		Keepalive:  25,
		MTU:        1280,
	}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[Interface]", "[Peer]", "PrivateKey = ", "Address = 172.16.0.2, 2606:4700:110::1", "DNS = 1.1.1.1", "MTU = 1280", "Jc = 4", "Jmin = 40", "Jmax = 70", "S1 = 0", "H1 = 1", "I1 = <b 0xaa>", "ContentPaddingAddition = 10-100", "PublicKey = peerpub", "Endpoint = 1.2.3.4:2408", "PersistentKeepalive = 25", "AllowedIPs = 0.0.0.0/0, ::/0"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in\n%s", want, out)
		}
	}
}

func TestBuild_NoCPS(t *testing.T) {
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), CPS: &CPSPackets{}, DNS: "1.1.1.1", Endpoint: "e:1", Keepalive: 25, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "I1 =") {
		t.Fatal("I1 should be absent")
	}
}

func TestBuild_NilCPS(t *testing.T) {
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), CPS: nil, DNS: "1.1.1.1", Endpoint: "e:1", Keepalive: 25, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "I1 =") {
		t.Fatal("I1 should be absent")
	}
}

func TestBuild_NilParams(t *testing.T) {
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: nil, CPS: &CPSPackets{}, DNS: "1.1.1.1", Endpoint: "e:1", Keepalive: 25, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Jc =") {
		t.Fatal("Jc should be absent")
	}
	// When Params are nil, AWG-specific fields are omitted.
	if strings.Contains(out, "ContentPaddingAddition =") {
		t.Fatal("AWG 3+ field should be absent when Params is nil")
	}
}

func TestBuild_CustomEndpointWins(t *testing.T) {
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), CPS: &CPSPackets{}, Endpoint: "custom:999", Keepalive: 1, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Endpoint = custom:999") {
		t.Fatal(out)
	}
}

func TestBuild_DefaultDNSWhenEmpty(t *testing.T) {
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), CPS: &CPSPackets{}, Endpoint: "e:1", Keepalive: 25, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "DNS = 1.1.1.1, 1.0.0.1") {
		t.Fatal(out)
	}
}

func TestBuild_KeepaliveZeroOmitted(t *testing.T) {
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), CPS: &CPSPackets{}, Endpoint: "e:1", Keepalive: 0, MTU: 1280}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "PersistentKeepalive") {
		t.Fatal(out)
	}
}

func TestBuild_MTUZeroOmitted(t *testing.T) {
	wc := &WireConfig{WarpConfig: sampleWarp(), PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), CPS: &CPSPackets{}, Endpoint: "e:1", Keepalive: 25, MTU: 0}
	out, err := wc.Build()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "MTU =") {
		t.Fatal(out)
	}
}

func TestBuild_ErrNilConfig(t *testing.T) {
	wc := &WireConfig{WarpConfig: nil, PrivateKey: make([]byte, 32), Params: GenerateDefaultParams()}
	_, err := wc.Build()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestBuild_ErrNoIPv4(t *testing.T) {
	r := sampleWarp()
	r.Config.Addresses.V4 = ""
	wc := &WireConfig{WarpConfig: r, PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), Endpoint: "e:1"}
	_, err := wc.Build()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestBuild_ErrNoIPv6(t *testing.T) {
	r := sampleWarp()
	r.Config.Addresses.V6 = ""
	wc := &WireConfig{WarpConfig: r, PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), Endpoint: "e:1"}
	_, err := wc.Build()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestBuild_ErrNoPeers(t *testing.T) {
	r := sampleWarp()
	r.Config.Peers = nil
	wc := &WireConfig{WarpConfig: r, PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), Endpoint: "e:1"}
	_, err := wc.Build()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestBuild_ErrEmptyPeerKey(t *testing.T) {
	r := sampleWarp()
	r.Config.Peers[0].PublicKey = ""
	wc := &WireConfig{WarpConfig: r, PrivateKey: make([]byte, 32), Params: GenerateDefaultParams(), Endpoint: "e:1"}
	_, err := wc.Build()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestStripCIDR(t *testing.T) {
	cases := []struct{ in, want string }{
		{"172.16.0.2/32", "172.16.0.2"},
		{"2606:4700:110::1/128", "2606:4700:110::1"},
		{"1.2.3.4", "1.2.3.4"},
		{"", ""},
	}
	for _, c := range cases {
		if got := stripCIDR(c.in); got != c.want {
			t.Fatalf("stripCIDR(%q)=%q want %q", c.in, got, c.want)
		}
	}
}

func TestGenerateDefaultParams(t *testing.T) {
	p := GenerateDefaultParams()
	if p.Jc != 4 || p.Jmin != 40 || p.Jmax != 70 {
		t.Fatalf("%+v", p)
	}
	if p.S1 != 0 || p.S2 != 0 || p.S3 != 0 || p.S4 != 0 {
		t.Fatalf("%+v", p)
	}
	if p.H1 != "1" || p.H2 != "2" || p.H3 != "3" || p.H4 != "4" {
		t.Fatalf("%+v", p)
	}
}
