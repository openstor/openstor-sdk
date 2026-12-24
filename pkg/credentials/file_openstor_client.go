// Copyright 2026 OpenStor contributors. Licensed under the Apache License, Version 2.0.

package credentials

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
)

// FileOpenStorClient reads credentials from an OpenStor CLI alias configuration.
type FileOpenStorClient struct {
	Filename  string
	Alias     string
	retrieved bool
}

// NewFileOpenStorClient returns credentials backed by an OpenStor CLI config file.
func NewFileOpenStorClient(filename, alias string) *Credentials {
	return New(&FileOpenStorClient{Filename: filename, Alias: alias})
}

func (p *FileOpenStorClient) retrieve() (Value, error) {
	if p.Filename == "" {
		if value := os.Getenv("OPENSTOR_SHARED_CREDENTIALS_FILE"); value != "" {
			p.Filename = value
		} else {
			homeDir, err := os.UserHomeDir()
			if err != nil {
				return Value{}, err
			}
			name := ".openstor-cli"
			if runtime.GOOS == "windows" {
				name = "openstor-cli"
			}
			p.Filename = filepath.Join(homeDir, name, "config.json")
		}
	}
	if p.Alias == "" {
		p.Alias = os.Getenv("OPENSTOR_ALIAS")
		if p.Alias == "" {
			p.Alias = "s3"
		}
	}
	p.retrieved = false
	hostCfg, err := loadAlias(p.Filename, p.Alias)
	if err != nil {
		return Value{}, err
	}
	signerType, err := parseSignatureType(hostCfg.API)
	if err != nil {
		return Value{}, err
	}
	p.retrieved = true
	return Value{
		AccessKeyID:     hostCfg.AccessKey,
		SecretAccessKey: hostCfg.SecretKey,
		SignerType:      signerType,
	}, nil
}

// Retrieve reads the OpenStor shared credentials.
func (p *FileOpenStorClient) Retrieve() (Value, error) { return p.retrieve() }

// RetrieveWithCredContext is like Retrieve.
func (p *FileOpenStorClient) RetrieveWithCredContext(_ *CredContext) (Value, error) {
	return p.retrieve()
}

// IsExpired reports whether the credentials have not yet been read.
func (p *FileOpenStorClient) IsExpired() bool { return !p.retrieved }

type hostConfig struct {
	URL       string `json:"url"`
	AccessKey string `json:"accessKey"`
	SecretKey string `json:"secretKey"`
	API       string `json:"api"`
}

type config struct {
	Version string                `json:"version"`
	Hosts   map[string]hostConfig `json:"hosts"`
	Aliases map[string]hostConfig `json:"aliases"`
}

func loadAlias(filename, alias string) (hostConfig, error) {
	cfg := &config{}
	configBytes, err := os.ReadFile(filename)
	if err != nil {
		return hostConfig{}, err
	}
	if err = json.Unmarshal(configBytes, cfg); err != nil {
		return hostConfig{}, err
	}
	if cfg.Version == "10" {
		return cfg.Aliases[alias], nil
	}
	return cfg.Hosts[alias], nil
}
