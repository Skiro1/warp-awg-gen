package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	if cfg.Mask != "random" {
		t.Fatalf("mask=%s", cfg.Mask)
	}
	if cfg.Transport != "" {
		t.Fatalf("transport=%q", cfg.Transport)
	}
	if cfg.Keepalive != 25 {
		t.Fatalf("keepalive=%d", cfg.Keepalive)
	}
	if cfg.MTU != 1280 {
		t.Fatalf("mtu=%d", cfg.MTU)
	}
	if cfg.DNS == "" {
		t.Fatal("dns empty")
	}
	if cfg.Endpoint != "" {
		t.Fatalf("endpoint=%q", cfg.Endpoint)
	}
}

func TestLoadYAML(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "c.yaml")
	data := "license_key: abc\noutput: out.conf\ndns: 1.1.1.1\nendpoint: e:1\nkeepalive: 10\nmtu: 1400\nmask: none\ntransport: quic\nfrom_hex: deadbeef\nreg_cache: r.json\nfresh_reg: true\nawg:\n  jc: 1\n  jmin: 2\n  jmax: 3\n  s1: 4\n  s2: 5\n  s3: 6\n  s4: 7\n  h1: '1-2'\n  h2: '3-4'\n  h3: '5-6'\n  h4: '7-8'\ncps:\n  i1: '<b 0xaa>'\n  i2: '<b 0xbb>'\n  i3: '<b 0xcc>'\n  i4: '<b 0xdd>'\n  i5: '<b 0xee>'\n"
	if err := os.WriteFile(p, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LicenseKey != "abc" {
		t.Fatal(cfg.LicenseKey)
	}
	if cfg.Output != "out.conf" {
		t.Fatal(cfg.Output)
	}
	if cfg.Endpoint != "e:1" {
		t.Fatal(cfg.Endpoint)
	}
	if cfg.Keepalive != 10 {
		t.Fatal(cfg.Keepalive)
	}
	if cfg.MTU != 1400 {
		t.Fatal(cfg.MTU)
	}
	if cfg.Mask != "none" {
		t.Fatal(cfg.Mask)
	}
	if cfg.Transport != "quic" {
		t.Fatal(cfg.Transport)
	}
	if cfg.RegCache != "r.json" {
		t.Fatal(cfg.RegCache)
	}
	if !cfg.FreshReg {
		t.Fatal("fresh_reg")
	}
	if cfg.AWG.Jc == nil || *cfg.AWG.Jc != 1 {
		t.Fatal("jc")
	}
	if cfg.AWG.H1 == nil || *cfg.AWG.H1 != "1-2" {
		t.Fatal("h1")
	}
	if cfg.CPS.I5 == nil || *cfg.CPS.I5 != "<b 0xee>" {
		t.Fatal("i5")
	}
}

func TestLoadYAML_BadPath(t *testing.T) {
	_, err := Load("no-such-file.yaml")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadYAML_BadYAML(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "bad.yaml")
	os.WriteFile(p, []byte(":\n  - ["), 0644)
	_, err := Load(p)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMerge_FlagsOverride(t *testing.T) {
	cfg := Default()
	flags := &CLIFlags{LicenseKey: "L", Output: "o", DNS: "d", Endpoint: "e", Keepalive: 5, MTU: 900, Mask: "none", Transport: "quic", FromHex: "aa"}
	flags.Jc, flags.Jmin, flags.Jmax = 1, 2, 3
	flags.S1, flags.S2, flags.S3, flags.S4 = 9, 8, 7, 6
	flags.H1, flags.H2, flags.H3, flags.H4 = "h1", "h2", "h3", "h4"
	flags.I1, flags.I2, flags.I3, flags.I4, flags.I5 = "i1", "i2", "i3", "i4", "i5"
	r := Merge(cfg, flags)
	if r.LicenseKey != "L" || r.Output != "o" || r.DNS != "d" || r.Endpoint != "e" {
		t.Fatal("basic")
	}
	if r.Keepalive != 5 || r.MTU != 900 || r.Mask != "none" || r.Transport != "quic" || r.FromHex != "aa" {
		t.Fatal("vals")
	}
	if *r.AWG.Jc != 1 || *r.AWG.Jmin != 2 || *r.AWG.Jmax != 3 {
		t.Fatal("jc/jmin/jmax")
	}
	if *r.AWG.S1 != 9 || *r.AWG.S2 != 8 || *r.AWG.S3 != 7 || *r.AWG.S4 != 6 {
		t.Fatal("s")
	}
	if *r.AWG.H1 != "h1" || *r.AWG.H4 != "h4" {
		t.Fatal("h")
	}
	if *r.CPS.I1 != "i1" || *r.CPS.I5 != "i5" {
		t.Fatal("i")
	}
}

func TestMerge_KeepaliveZeroAllowed(t *testing.T) {
	cfg := Default()
	flags := &CLIFlags{Keepalive: 0, MTU: 0, Jc: 0, Jmin: 0, Jmax: 0, S1: -1, S2: -1, S3: -1, S4: -1}
	r := Merge(cfg, flags)
	if r.Keepalive != 0 {
		t.Fatalf("keepalive=%d", r.Keepalive)
	}
	if r.MTU != 0 {
		t.Fatalf("mtu=%d", r.MTU)
	}
	if r.AWG.Jc == nil || *r.AWG.Jc != 0 {
		t.Fatal("jc")
	}
	if r.AWG.Jmin == nil || *r.AWG.Jmin != 0 {
		t.Fatal("jmin")
	}
	if r.AWG.Jmax == nil || *r.AWG.Jmax != 0 {
		t.Fatal("jmax")
	}
}

func TestMerge_NegativeSentinelIgnored(t *testing.T) {
	cfg := Default()
	cfg.Keepalive = 25
	cfg.MTU = 1280
	flags := &CLIFlags{Keepalive: -1, MTU: -1, Jc: -1, Jmin: -1, Jmax: -1, S1: -1, S2: -1, S3: -1, S4: -1}
	r := Merge(cfg, flags)
	if r.Keepalive != 25 || r.MTU != 1280 {
		t.Fatalf("got %d %d", r.Keepalive, r.MTU)
	}
	if r.AWG.Jc != nil || r.AWG.Jmin != nil || r.AWG.Jmax != nil {
		t.Fatal("should be nil")
	}
}

func TestMerge_YAMLCarriesRegCacheFreshReg(t *testing.T) {
	cfg := Default()
	cfg.RegCache = "my.json"
	cfg.FreshReg = true
	r := Merge(cfg, &CLIFlags{S1: -1, S2: -1, S3: -1, S4: -1, Jc: -1, Jmin: -1, Jmax: -1, Keepalive: -1, MTU: -1})
	if r.RegCache != "my.json" || !r.FreshReg {
		t.Fatalf("regcache=%q fresh=%v", r.RegCache, r.FreshReg)
	}
}

func TestConfigToAWGParams_Defaults(t *testing.T) {
	p := ConfigToAWGParams(Default())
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

func TestConfigToAWGParams_Overrides(t *testing.T) {
	cfg := Default()
	v1 := 1
	v2 := 2
	v3 := 3
	v4 := 4
	v5 := 5
	v6 := 6
	v7 := 7
	h1, h2, h3, h4 := "10-20", "30-40", "50-60", "70-80"
	cfg.AWG.Jc = &v1
	cfg.AWG.Jmin = &v2
	cfg.AWG.Jmax = &v3
	cfg.AWG.S1 = &v4
	cfg.AWG.S2 = &v5
	cfg.AWG.S3 = &v6
	cfg.AWG.S4 = &v7
	cfg.AWG.H1 = &h1
	cfg.AWG.H2 = &h2
	cfg.AWG.H3 = &h3
	cfg.AWG.H4 = &h4
	p := ConfigToAWGParams(cfg)
	if p.Jc != 1 || p.Jmin != 2 || p.Jmax != 3 {
		t.Fatalf("%+v", p)
	}
	if p.S1 != 4 || p.S2 != 5 || p.S3 != 6 || p.S4 != 7 {
		t.Fatalf("%+v", p)
	}
	if p.H1 != "10-20" || p.H4 != "70-80" {
		t.Fatalf("%+v", p)
	}
}

func TestConfigToCPS_DefaultRandom(t *testing.T) {
	cfg := Default()
	cps := ConfigToCPS(cfg)
	if cps.I1 == "" || cps.I2 == "" {
		t.Fatal("expected cps")
	}
}

func TestConfigToCPS_None(t *testing.T) {
	cfg := Default()
	cfg.Mask = "none"
	cps := ConfigToCPS(cfg)
	if cps.I1 != "" || cps.I2 != "" || cps.I5 != "" {
		t.Fatalf("%+v", cps)
	}
}

func TestConfigToCPS_EmptyMaskMeansNone(t *testing.T) {
	cfg := Default()
	cfg.Mask = ""
	cps := ConfigToCPS(cfg)
	if cps.I1 != "" {
		t.Fatalf("%+v", cps)
	}
}

func TestConfigToCPS_Overrides(t *testing.T) {
	cfg := Default()
	cfg.Mask = "random"
	i1 := "I1"
	i2 := "I2"
	i3 := "I3"
	i4 := "I4"
	i5 := "I5"
	cfg.CPS.I1 = &i1
	cfg.CPS.I2 = &i2
	cfg.CPS.I3 = &i3
	cfg.CPS.I4 = &i4
	cfg.CPS.I5 = &i5
	cps := ConfigToCPS(cfg)
	if cps.I1 != "I1" || cps.I2 != "I2" || cps.I3 != "I3" || cps.I4 != "I4" || cps.I5 != "I5" {
		t.Fatalf("%+v", cps)
	}
}
