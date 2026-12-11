package config

import "testing"

func TestMerge_S1S2S3S4ZeroAllowed(t *testing.T) {
	cfg := Default()
	flags := &CLIFlags{S1: 0, S2: 0, S3: 0, S4: 0, Jc: -1, Jmin: -1, Jmax: -1, Keepalive: -1, MTU: -1}
	r := Merge(cfg, flags)
	if *r.AWG.S1 != 0 || *r.AWG.S2 != 0 || *r.AWG.S3 != 0 || *r.AWG.S4 != 0 {
		t.Fatalf("%+v", r.AWG)
	}
}

func TestMerge_YAMLValuesPreserved(t *testing.T) {
	cfg := Default()
	cfg.DNS = "9.9.9.9"
	cfg.Endpoint = "ep:1"
	cfg.Keepalive = 99
	cfg.MTU = 1420
	cfg.Mask = "dns"
	cfg.Transport = "sip"
	cfg.LicenseKey = "lic"
	cfg.Output = "o.conf"
	cfg.FromHex = "abcd"
	r := Merge(cfg, &CLIFlags{S1: -1, S2: -1, S3: -1, S4: -1, Jc: -1, Jmin: -1, Jmax: -1, Keepalive: -1, MTU: -1})
	if r.DNS != "9.9.9.9" || r.Endpoint != "ep:1" || r.Keepalive != 99 || r.MTU != 1420 {
		t.Fatal("basic")
	}
	if r.Mask != "dns" || r.Transport != "sip" || r.LicenseKey != "lic" || r.Output != "o.conf" || r.FromHex != "abcd" {
		t.Fatal("rest")
	}
}

func TestConfigToCPS_Masks(t *testing.T) {
	for _, mask := range []string{"quic", "dns", "sip", "random"} {
		t.Run(mask, func(t *testing.T) {
			cfg := Default()
			cfg.Mask = mask
			cps := ConfigToCPS(cfg)
			if cps.I1 == "" || cps.I5 == "" {
				t.Fatalf("empty cps for %s", mask)
			}
		})
	}
}

func TestConfigToCPS_PartialOverride(t *testing.T) {
	cfg := Default()
	cfg.Mask = "random"
	i1 := "custom"
	cfg.CPS.I1 = &i1
	cps := ConfigToCPS(cfg)
	if cps.I1 != "custom" {
		t.Fatal(cps.I1)
	}
	if cps.I2 == "" {
		t.Fatal("i2 should be generated")
	}
}
