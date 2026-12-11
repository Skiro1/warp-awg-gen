package warp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func sampleReg() *RegistrationResponse {
	return &RegistrationResponse{
		ID: "id1", Token: "tok1",
		Account: AccountInfo{AccountType: "free"},
		Config: &RegistrationConfig{
			ClientID:  "c1",
			Peers:     []PeerInfo{{PublicKey: "peerpub"}},
			Addresses: InterfaceAddresses{V4: "172.16.0.2/32", V6: "2606:4700:110::1/128"},
		},
	}
}

func TestGenerateKeyPair(t *testing.T) {
	kp, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	if len(kp.PrivateKey) != 32 {
		t.Fatalf("priv=%d", len(kp.PrivateKey))
	}
	if len(kp.PublicKey) != 32 {
		t.Fatalf("pub=%d", len(kp.PublicKey))
	}
	if kp.PrivateKey[0]&7 != 0 {
		t.Fatal("clamping bit0-2")
	}
	if kp.PrivateKey[31]&128 != 0 {
		t.Fatal("clamping bit255")
	}
	if kp.PrivateKey[31]&64 == 0 {
		t.Fatal("clamping bit254")
	}
}

func TestGenerateKeyPair_Unique(t *testing.T) {
	kp1, _ := GenerateKeyPair()
	kp2, _ := GenerateKeyPair()
	if string(kp1.PrivateKey) == string(kp2.PrivateKey) {
		t.Fatal("private keys should differ")
	}
	if string(kp1.PublicKey) == string(kp2.PublicKey) {
		t.Fatal("public keys should differ")
	}
}

func TestSaveLoadRegistrationCache_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "r.json")
	kp, _ := GenerateKeyPair()
	reg := sampleReg()
	if err := SaveRegistrationCache(p, kp, reg); err != nil {
		t.Fatal(err)
	}
	kp2, reg2, err := LoadRegistrationCache(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(kp2.PrivateKey) != string(kp.PrivateKey) {
		t.Fatal("priv mismatch")
	}
	if string(kp2.PublicKey) != string(kp.PublicKey) {
		t.Fatal("pub mismatch")
	}
	if reg2.ID != reg.ID || reg2.Token != reg.Token {
		t.Fatal("reg mismatch")
	}
	if reg2.Config.Addresses.V4 != reg.Config.Addresses.V4 {
		t.Fatal("v4")
	}
}

func TestLoadRegistrationCache_Missing(t *testing.T) {
	_, _, err := LoadRegistrationCache("nope.json")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadRegistrationCache_BadJSON(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "r.json")
	os.WriteFile(p, []byte("{"), 0644)
	_, _, err := LoadRegistrationCache(p)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadRegistrationCache_Expired(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "r.json")
	kp, _ := GenerateKeyPair()
	reg := sampleReg()
	cache := RegCache{SavedAt: time.Now().Add(-100 * 24 * time.Hour), PrivateKey: kp.PrivateKey, PublicKey: kp.PublicKey, Registration: reg}
	b, _ := json.Marshal(cache)
	os.WriteFile(p, b, 0644)
	_, _, err := LoadRegistrationCache(p)
	if err == nil {
		t.Fatal("expected expired error")
	}
}

func TestLoadRegistrationCache_InvalidKeys(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "r.json")
	reg := sampleReg()
	cache := RegCache{SavedAt: time.Now(), PrivateKey: []byte{1, 2}, PublicKey: []byte{3}, Registration: reg}
	b, _ := json.Marshal(cache)
	os.WriteFile(p, b, 0644)
	_, _, err := LoadRegistrationCache(p)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadRegistrationCache_NilRegistration(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "r.json")
	kp, _ := GenerateKeyPair()
	cache := RegCache{SavedAt: time.Now(), PrivateKey: kp.PrivateKey, PublicKey: kp.PublicKey, Registration: nil}
	b, _ := json.Marshal(cache)
	os.WriteFile(p, b, 0644)
	_, _, err := LoadRegistrationCache(p)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadRegistrationCache_MissingAddresses(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "r.json")
	kp, _ := GenerateKeyPair()
	reg := sampleReg()
	reg.Config.Addresses.V4 = ""
	cache := RegCache{SavedAt: time.Now(), PrivateKey: kp.PrivateKey, PublicKey: kp.PublicKey, Registration: reg}
	b, _ := json.Marshal(cache)
	os.WriteFile(p, b, 0644)
	_, _, err := LoadRegistrationCache(p)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadRegistrationCache_MissingPeer(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "r.json")
	kp, _ := GenerateKeyPair()
	reg := sampleReg()
	reg.Config.Peers = nil
	cache := RegCache{SavedAt: time.Now(), PrivateKey: kp.PrivateKey, PublicKey: kp.PublicKey, Registration: reg}
	b, _ := json.Marshal(cache)
	os.WriteFile(p, b, 0644)
	_, _, err := LoadRegistrationCache(p)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRegistrationConfig_UnmarshalMarshal(t *testing.T) {
	raw := `{"client_id":"c","peers":[{"public_key":"pk","endpoint":{"v4":"1.2.3.4:1","v6":"[::1]:1"}}],"interface":{"addresses":{"v4":"172.16.0.2/32","v6":"2606::1/128"}}}`
	var rc RegistrationConfig
	if err := json.Unmarshal([]byte(raw), &rc); err != nil {
		t.Fatal(err)
	}
	if rc.ClientID != "c" {
		t.Fatal(rc.ClientID)
	}
	if rc.Addresses.V4 != "172.16.0.2/32" {
		t.Fatal(rc.Addresses.V4)
	}
	if rc.Addresses.V6 != "2606::1/128" {
		t.Fatal(rc.Addresses.V6)
	}
	if len(rc.Peers) != 1 || rc.Peers[0].PublicKey != "pk" {
		t.Fatalf("%+v", rc.Peers)
	}
	b, err := json.Marshal(&rc)
	if err != nil {
		t.Fatal(err)
	}
	var rc2 RegistrationConfig
	if err := json.Unmarshal(b, &rc2); err != nil {
		t.Fatal(err)
	}
	if rc2.Addresses.V4 != rc.Addresses.V4 {
		t.Fatal("roundtrip v4")
	}
}
