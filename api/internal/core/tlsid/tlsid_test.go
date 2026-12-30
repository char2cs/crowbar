package tlsid

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestLoad_GeneratesOnFirstCall(t *testing.T) {
	dir := t.TempDir()
	id, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if id.Fingerprint == "" {
		t.Fatal("expected a non-empty fingerprint")
	}
	if _, err := os.Stat(filepath.Join(dir, "cert.pem")); err != nil {
		t.Fatalf("expected cert.pem to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "key.pem")); err != nil {
		t.Fatalf("expected key.pem to exist: %v", err)
	}
}

func TestLoad_StableAcrossReloads(t *testing.T) {
	dir := t.TempDir()
	first, err := Load(dir)
	if err != nil {
		t.Fatalf("first Load: %v", err)
	}
	second, err := Load(dir)
	if err != nil {
		t.Fatalf("second Load: %v", err)
	}
	if first.Fingerprint != second.Fingerprint {
		t.Fatalf("fingerprint changed across reloads: %q vs %q", first.Fingerprint, second.Fingerprint)
	}
}

func TestRegression_Load_RecoversFromAPartialIdentity(t *testing.T) {
	for _, missing := range []string{certName, keyName} {
		t.Run("missing "+missing, func(t *testing.T) {
			assertRecoversWithout(t, missing)
		})
	}
}

func assertRecoversWithout(
	t *testing.T,
	missing string,
) {
	t.Helper()
	dir := t.TempDir()
	if _, err := Load(dir); err != nil {
		t.Fatalf("first Load: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, missing)); err != nil {
		t.Fatalf("remove %s: %v", missing, err)
	}

	id, err := Load(dir)
	if err != nil {
		t.Fatalf("Load after a partial write must regenerate, got: %v", err)
	}
	if _, err := tls.LoadX509KeyPair(filepath.Join(dir, certName), filepath.Join(dir, keyName)); err != nil {
		t.Fatalf("regenerated pair must load on the next boot: %v", err)
	}
	if id.Fingerprint != FingerprintOf(id.Certificate.Certificate[0]) {
		t.Fatalf("fingerprint does not describe the loaded certificate")
	}
}

func TestFingerprintOf_Format(t *testing.T) {
	fp := FingerprintOf([]byte("some bytes"))
	hexGroups, found := strings.CutPrefix(fp, "SHA256:")
	if !found {
		t.Fatalf("expected fingerprint to start with SHA256:, got %q", fp)
	}
	groups := strings.Split(hexGroups, " ")
	if len(groups) != fingerprintGroups {
		t.Fatalf("expected %d groups separated by spaces, got %d: %q", fingerprintGroups, len(groups), fp)
	}
	for i, group := range groups {
		if !isGroupOfHex(group) {
			t.Fatalf("group %d: expected 4 lowercase hex chars, got %q in %q", i, group, fp)
		}
	}
}

func isGroupOfHex(
	group string,
) bool {
	if len(group) != 4 {
		return false
	}
	return strings.Trim(group, "0123456789abcdef") == ""
}

func TestLoadGivesTheWholeDigestBesideTheFingerprint(t *testing.T) {
	id, err := Load(t.TempDir())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	sum := sha256.Sum256(id.Certificate.Certificate[0])
	if id.Digest != hex.EncodeToString(sum[:]) {
		t.Fatalf("digest is not the certificate's SHA-256: %q", id.Digest)
	}
	short := strings.ReplaceAll(strings.TrimPrefix(id.Fingerprint, "SHA256:"), " ", "")
	if !strings.HasPrefix(id.Digest, short) {
		t.Fatalf("fingerprint %q does not start the digest %q", id.Fingerprint, id.Digest)
	}
}

func TestLoad_FilePermissions(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	dir := t.TempDir()
	_, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	dirInfo, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat dir: %v", err)
	}
	if dirPerm := dirInfo.Mode().Perm(); dirPerm != 0o700 {
		t.Fatalf("expected dir perm 0o700, got %#o", dirPerm)
	}
	keyPath := filepath.Join(dir, "key.pem")
	keyInfo, err := os.Stat(keyPath)
	if err != nil {
		t.Fatalf("stat key.pem: %v", err)
	}
	if keyPerm := keyInfo.Mode().Perm(); keyPerm != 0o600 {
		t.Fatalf("expected key.pem perm 0o600, got %#o", keyPerm)
	}
}
