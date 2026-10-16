//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// What a user makes in their own temporary directory is theirs: the ACL
// gives them access, and the config, the status directory are refused.
func TestWhatAUserCanReachIsRefused(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config")
	if err := os.WriteFile(p, []byte(goodConfig()), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := configIsPrivate(p, f); err == nil || !strings.Contains(err.Error(), "only SYSTEM and the administrators") {
		t.Fatalf("a config the user may read was accepted: %v", err)
	}
	fi, _ := os.Stat(dir)
	if err := dirIsOurs(dir, fi); err == nil {
		t.Fatal("a directory the user may write was accepted")
	}
}

// The ACL the app gives its directory (protected: SYSTEM and the
// administrators, nothing inherited) passes. The test's user owns the file,
// so it may read the ACL back without being in it.
func TestAnAdministratorsOnlyACLPasses(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;SY)(A;;FA;;;BA)")
	if err != nil {
		t.Fatal(err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if err := windows.SetNamedSecurityInfo(p, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		t.Fatal(err)
	}
	if err := aclOnlyAdmins(p, readRights|writeRights); err != nil {
		t.Fatal(err)
	}
}
