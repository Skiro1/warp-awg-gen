package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"warp-awg-gen/internal/awg"
	"warp-awg-gen/internal/config"
	"warp-awg-gen/internal/pcap"
	"warp-awg-gen/internal/warp"
)

func main() {
	flags := parseFlags()
	cfg := loadConfig(flags)

	// Backward-compat alias: --transport maps to mask when --mask is not set.
	// --transport none disables CPS (same as --mask none).
	if flags.Mask == "" && flags.Transport != "" {
		switch flags.Transport {
		case "none":
			cfg.Mask = "none"
		default:
			cfg.Mask = flags.Transport
		}
	} else if flags.Mask == "" && flags.Transport == "" && cfg.Transport != "" && cfg.Transport != "none" && cfg.Mask == "random" {
		// YAML transport as alias (only when it names a transport and mask wasn't explicitly set).
		cfg.Mask = cfg.Transport
	}

	if cfg.FromHex != "" {
		cps := pcap.HexToCPS(cfg.FromHex)
		if cps != "" {
			cfg.CPS.I1 = &cps
			if cfg.Mask == "random" {
				cfg.Mask = "none"
				log.Println("Info: --from-hex set custom I1; disabling random I2-I5 padding (set --mask explicitly to override)")
			}
		} else {
			log.Println("Warning: --from-hex data invalid (need >= 32 bytes / 64 hex chars, even length), ignoring")
		}
	}

	var kp *warp.KeyPair
	var reg *warp.RegistrationResponse
	var err error
	cachePath := *flagRegCache
	if cachePath == "warp-reg.json" && cfg.RegCache != "" {
		cachePath = cfg.RegCache
	}
	freshReg := *flagFreshReg || cfg.FreshReg

	if !freshReg {
		kp, reg, err = warp.LoadRegistrationCache(cachePath)
		if err == nil {
			log.Printf("Loaded cached registration (account_type=%s, ipv4=%s)",
				reg.Account.AccountType, reg.Config.Addresses.V4)
			if cfg.LicenseKey != "" {
				log.Println("Info: license key ignored when using cached registration (use --fresh-reg to re-register)")
			}
		}
	}

	if kp == nil {
		log.Println("Generating Curve25519 key pair...")
		kp, err = warp.GenerateKeyPair()
		if err != nil {
			log.Fatalf("Failed to generate key pair: %v", err)
		}

		log.Println("Registering with Cloudflare WARP API...")
		reg, err = warp.Register(kp)
		if err != nil {
			log.Fatalf("Failed to register with WARP: %v", err)
		}
		log.Printf("Registered: account_type=%s, ipv4=%s",
			reg.Account.AccountType, reg.Config.Addresses.V4)

		if cfg.LicenseKey != "" {
			log.Println("Applying WARP+ license key...")
			if err := warp.ApplyLicenseKey(reg.ID, cfg.LicenseKey, reg.Token); err != nil {
				log.Printf("Warning: failed to apply license key: %v", err)
			} else {
				log.Println("WARP+ activated successfully")
			}
		}

		if err := warp.SaveRegistrationCache(cachePath, kp, reg); err != nil {
			log.Printf("Warning: failed to save registration cache: %v", err)
		}
	}

	awgParams := config.ConfigToAWGParams(cfg)
	cpsPackets := config.ConfigToCPS(cfg)

	wc := &awg.WireConfig{
		WarpConfig: reg,
		PrivateKey: kp.PrivateKey,
		Params:     awgParams,
		CPS:        cpsPackets,
		DNS:        cfg.DNS,
		Endpoint:   cfg.Endpoint,
		Keepalive:  cfg.Keepalive,
		MTU:        cfg.MTU,
	}

	conf, err := wc.Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	outputPath := cfg.Output
	if outputPath == "" {
		outputPath = "warp-awg.conf"
	}

	if err := os.WriteFile(outputPath, []byte(conf), 0644); err != nil {
		log.Fatalf("Failed to write config: %v", err)
	}

	fmt.Printf("Configuration saved to: %s\n", outputPath)
}

var (
	flagRegCache = flag.String("reg-cache", "warp-reg.json", "Registration cache file path")
	flagFreshReg = flag.Bool("fresh-reg", false, "Force fresh registration (ignore cache)")
)

func parseFlags() *config.CLIFlags {
	f := &config.CLIFlags{}

	flag.StringVar(&f.LicenseKey, "l", "", "WARP+ license key")
	flag.StringVar(&f.LicenseKey, "license-key", "", "WARP+ license key")
	flag.StringVar(&f.Output, "o", "", "Output file path (default: warp-awg.conf)")
	flag.StringVar(&f.Output, "output", "", "Output file path")
	flag.StringVar(&f.ConfigPath, "c", "", "Path to YAML config file")
	flag.StringVar(&f.ConfigPath, "config", "", "Path to YAML config file")
	flag.StringVar(&f.DNS, "dns", "", "DNS servers (default: 1.1.1.1, 1.0.0.1, 2606:4700:4700::1111, 2606:4700:4700::1001)")
	flag.StringVar(&f.Endpoint, "endpoint", "", "WARP endpoint (default: auto-select fastest by TCP latency test)")
	flag.IntVar(&f.Keepalive, "keepalive", -1, "PersistentKeepalive interval (default: 25; 0 disables)")
	flag.IntVar(&f.MTU, "mtu", -1, "MTU (default: 1280)")
	flag.StringVar(&f.Mask, "mask", "", "CPS mask preset: quic, dns, sip, random, none (default: random; none disables CPS)")
	flag.StringVar(&f.Transport, "transport", "", "Alias for --mask (quic, dns, sip, none). Use --mask instead.")
	flag.StringVar(&f.FromHex, "from-hex", "", "Hex dump from Wireshark -> I1 CPS packet")

	flag.IntVar(&f.Jc, "jc", -1, "Junk packet count (0-10)")
	flag.IntVar(&f.Jmin, "jmin", -1, "Junk packet min size (64-1024)")
	flag.IntVar(&f.Jmax, "jmax", -1, "Junk packet max size (64-1024)")
	flag.IntVar(&f.S1, "s1", -1, "S1 random prefix length (0-64 bytes)")
	flag.IntVar(&f.S2, "s2", -1, "S2 random prefix length (0-64 bytes)")
	flag.IntVar(&f.S3, "s3", -1, "S3 random prefix length (0-64 bytes)")
	flag.IntVar(&f.S4, "s4", -1, "S4 random prefix length (0-32 bytes)")
	flag.StringVar(&f.H1, "h1", "", "H1 range (e.g. 100000-200000)")
	flag.StringVar(&f.H2, "h2", "", "H2 range")
	flag.StringVar(&f.H3, "h3", "", "H3 range")
	flag.StringVar(&f.H4, "h4", "", "H4 range")
	flag.StringVar(&f.HeaderProtectionKey, "header-protection-key", "", "AWG 3+ HeaderProtectionKey (requires S1-S4 >= 12)")
	flag.StringVar(&f.ContentPaddingAddition, "content-padding", "", "AWG 3+ ContentPaddingAddition range (default: 10-100)")
	flag.StringVar(&f.RekeyAfterTime, "rekey-after-time", "", "AWG 3+ RekeyAfterTime range/seconds (default: 100-120)")
	flag.StringVar(&f.RekeyTimeout, "rekey-timeout", "", "AWG 3+ RekeyTimeout range/seconds (default: 3-7)")
	flag.StringVar(&f.RejectAfterTime, "reject-after-time", "", "AWG 3+ RejectAfterTime range/seconds (default: 150-180)")
	flag.StringVar(&f.KeepaliveTimeout, "keepalive-timeout", "", "AWG 3+ KeepaliveTimeout range/seconds (default: 5-15)")
	flag.StringVar(&f.MaxHandshakeAttempts, "max-handshake-attempts", "", "AWG 3+ MaxHandshakeAttempts range/count (default: 15-20)")
	flag.StringVar(&f.RandomTrailers, "random-trailers", "", "AWG 3.1+ RandomTrailers (on/off)")
	flag.StringVar(&f.DisableCookies, "disable-cookies", "", "AWG 3.1+ DisableCookies (on/off)")
	flag.StringVar(&f.I1, "i1", "", "I1 CPS expression")
	flag.StringVar(&f.I2, "i2", "", "I2 CPS expression")
	flag.StringVar(&f.I3, "i3", "", "I3 CPS expression")
	flag.StringVar(&f.I4, "i4", "", "I4 CPS expression")
	flag.StringVar(&f.I5, "i5", "", "I5 CPS expression")

	flag.Parse()

	return f
}

func loadConfig(flags *config.CLIFlags) *config.Config {
	cfg := config.Default()

	if flags.ConfigPath != "" {
		loadedCfg, err := config.Load(flags.ConfigPath)
		if err != nil {
			log.Fatalf("Failed to load config file: %v", err)
		}
		cfg = loadedCfg
	}

	cfg = config.Merge(cfg, flags)
	if err := config.Validate(cfg); err != nil {
		log.Fatalf("Invalid config: %v", err)
	}
	return cfg
}

func init() {
	log.SetPrefix("[warp-awg] ")
	log.SetFlags(log.Ltime | log.Lmsgprefix)
}
