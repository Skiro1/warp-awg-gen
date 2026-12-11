package config

import "testing"

func TestConfigToAWGParams_AWG31Defaults(t *testing.T) {
	p := ConfigToAWGParams(Default())
	if p.ContentPaddingAddition != "10-100" {
		t.Fatal(p.ContentPaddingAddition)
	}
	if p.RekeyAfterTime != "100-120" {
		t.Fatal(p.RekeyAfterTime)
	}
	if p.RekeyTimeout != "3-7" {
		t.Fatal(p.RekeyTimeout)
	}
	if p.RejectAfterTime != "150-180" {
		t.Fatal(p.RejectAfterTime)
	}
	if p.KeepaliveTimeout != "5-15" {
		t.Fatal(p.KeepaliveTimeout)
	}
	if p.MaxHandshakeAttempts != "15-20" {
		t.Fatal(p.MaxHandshakeAttempts)
	}
	if p.RandomTrailers != "off" {
		t.Fatal(p.RandomTrailers)
	}
	if p.DisableCookies != "off" {
		t.Fatal(p.DisableCookies)
	}
	if p.HeaderProtectionKey != "" {
		t.Fatal(p.HeaderProtectionKey)
	}
}

func TestMerge_AWG31Overrides(t *testing.T) {
	cfg := Default()
	hpk := "hpk"
	cp := "1-2"
	ra := "3-4"
	rt := "5-6"
	rj := "7-8"
	kt := "9-10"
	mh := "11-12"
	tr := "off"
	dc := "off"
	cfg.AWG.HeaderProtectionKey = &hpk
	cfg.AWG.ContentPaddingAddition = &cp
	cfg.AWG.RekeyAfterTime = &ra
	cfg.AWG.RekeyTimeout = &rt
	cfg.AWG.RejectAfterTime = &rj
	cfg.AWG.KeepaliveTimeout = &kt
	cfg.AWG.MaxHandshakeAttempts = &mh
	cfg.AWG.RandomTrailers = &tr
	cfg.AWG.DisableCookies = &dc
	flags := &CLIFlags{S1: -1, S2: -1, S3: -1, S4: -1, Jc: -1, Jmin: -1, Jmax: -1, Keepalive: -1, MTU: -1}
	r := Merge(cfg, flags)
	p := ConfigToAWGParams(r)
	if p.HeaderProtectionKey != "hpk" || p.ContentPaddingAddition != "1-2" || p.RekeyAfterTime != "3-4" || p.RekeyTimeout != "5-6" {
		t.Fatalf("%+v", p)
	}
	if p.RejectAfterTime != "7-8" || p.KeepaliveTimeout != "9-10" || p.MaxHandshakeAttempts != "11-12" {
		t.Fatalf("%+v", p)
	}
	if p.RandomTrailers != "off" || p.DisableCookies != "off" {
		t.Fatalf("%+v", p)
	}
}
