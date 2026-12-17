package exposure

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strconv"
)

const (
	choiceFile      = "network.json"
	privateFileMode = 0o600
	minPort         = 1
	maxPort         = 65535
)

type choice struct {
	Enabled bool   `json:"enabled"`
	Address string `json:"address"`
}

func load(
	root string,
) (
	c choice,
	err error,
) {
	raw, err := readChoice(root)
	if errors.Is(err, fs.ErrNotExist) {
		return choice{Address: DefaultAddress}, nil
	}
	if err != nil {
		return choice{}, fmt.Errorf("exposure: read %s: %w", choiceFile, err)
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return choice{}, fmt.Errorf("exposure: %s is not valid: %w", choiceFile, err)
	}
	if c.Address == "" {
		c.Address = DefaultAddress
	}
	return c, nil
}

func readChoice(
	root string,
) (
	raw []byte,
	err error,
) {
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", root, err)
	}
	defer func() { err = errors.Join(err, dir.Close()) }()
	raw, err = dir.ReadFile(choiceFile)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", choiceFile, err)
	}
	return raw, nil
}

func save(
	root string,
	c choice,
) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("exposure: encode: %w", err)
	}
	path := filepath.Join(root, choiceFile)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, privateFileMode); err != nil {
		return fmt.Errorf("exposure: write %s: %w", choiceFile, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("exposure: replace %s: %w", choiceFile, err)
	}
	return nil
}

func validate(
	address string,
) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("exposure: %q is not a host:port address: %w", address, err)
	}
	if !validPort(port) {
		return fmt.Errorf("exposure: the port in %q must be a number from 1 to %d", address, maxPort)
	}
	if !isExposed(host) {
		return fmt.Errorf("exposure: %q binds loopback only; choose an address other devices can reach", address)
	}
	return nil
}

func validPort(
	port string,
) bool {
	n, err := strconv.Atoi(port)
	return err == nil && n >= minPort && n <= maxPort
}
