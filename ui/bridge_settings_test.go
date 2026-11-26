package ui

import (
	"testing"
)

// The browser-integration choice, token and port must survive an app
// restart, and an enabled bridge must be listening after reload.
func TestBridgeChoicePersistsAcrossReload(t *testing.T) {
	dir := t.TempDir()
	u, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u.LoadSettings(dir)
	if u.BridgeOn || u.BridgeRunningForTest() {
		t.Fatal("bridge must default to off")
	}
	u.BridgeOn = true
	u.bridgeSwitch.Value = true
	u.startBridge()
	if !u.BridgeRunningForTest() {
		t.Fatal("bridge did not start")
	}
	tok := u.BridgeToken
	if tok == "" {
		t.Fatal("token not generated on enable")
	}
	u.saveSettings()
	u.stopBridge()

	u2, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u2.LoadSettings(dir)
	defer u2.stopBridge()
	if !u2.BridgeOn {
		t.Fatal("bridge_on did not persist")
	}
	if u2.BridgeToken != tok {
		t.Fatal("bridge token changed across reload")
	}
	if u2.BridgePort != u.BridgePort {
		t.Fatalf("port = %d, want %d", u2.BridgePort, u.BridgePort)
	}
	if !u2.BridgeRunningForTest() {
		t.Fatal("bridge not listening after reload with bridge_on=true")
	}
}

// Disabling the bridge must persist too: no listener after reload.
func TestBridgeOffPersistsAcrossReload(t *testing.T) {
	dir := t.TempDir()
	u, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u.LoadSettings(dir)
	u.BridgeOn = false
	u.bridgeSwitch.Value = false
	u.stopBridge()
	u.saveSettings()

	u2, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u2.LoadSettings(dir)
	defer u2.stopBridge()
	if u2.BridgeOn || u2.BridgeRunningForTest() {
		t.Fatal("bridge must stay off")
	}
}
