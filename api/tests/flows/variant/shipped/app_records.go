package shipped

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
)

const (
	appStateDir    = "shell"
	hostsFile      = "hosts.json"
	notesFile      = "host-notes.json"
	hostsVersion   = 1
	keychainSuffix = "-desktop"
	keychainName   = "crowbar"
	recordMode     = 0o600
)

var errNoCertificate = errors.New("shipped: the old host has no certificate")

type credential struct {
	Token    string `json:"token"`
	ClientID string `json:"clientId"`
}

func keep(
	app sandbox.Home,
	old Old,
	paired credential,
) error {
	pin, err := pinOf(old.Cert)
	if err != nil {
		return err
	}
	_, address, _ := strings.Cut(old.Address, "://")
	dir := filepath.Join(app.Crowbar, appStateDir)
	if err = os.MkdirAll(dir, sandbox.DirMode); err != nil {
		return err
	}
	hosts := map[string]any{"version": hostsVersion, "hosts": []map[string]string{{"id": old.Name, "endpoint": address}}}
	notes := map[string]any{old.Name: map[string]string{"name": old.Name, "clientId": paired.ClientID, "fingerprint": pin}}
	for file, content := range map[string]any{hostsFile: hosts, notesFile: notes} {
		if err = write(filepath.Join(dir, file), content); err != nil {
			return err
		}
	}
	secret, err := json.Marshal(map[string]string{"token": paired.Token, "pin": pin})
	if err != nil {
		return err
	}
	return desk.AddSecret(app, desk.Secret{Service: keychainName + keychainSuffix, Account: old.Name, Value: string(secret)})
}

func write(
	path string,
	content any,
) error {
	body, err := json.Marshal(content)
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err = os.WriteFile(path, body, recordMode); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func pinOf(
	certFile string,
) (
	pin string,
	err error,
) {
	raw, err := os.ReadFile(filepath.Clean(certFile))
	if err != nil {
		return "", fmt.Errorf("read certificate: %w", err)
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return "", fmt.Errorf("read certificate %s: %w", certFile, errNoCertificate)
	}
	digest := sha256.Sum256(block.Bytes)
	return hex.EncodeToString(digest[:]), nil
}
