// Copyright 2026 OpenStor contributors. Licensed under the Apache License, Version 2.0.

package credentials

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func clearOpenStorEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"OPENSTOR_ROOT_USER", "OPENSTOR_ROOT_PASSWORD", "OPENSTOR_ACCESS_KEY", "OPENSTOR_SECRET_KEY",
		"OTTERIO_ROOT_USER", "OTTERIO_ROOT_PASSWORD", "MINIO_ROOT_USER", "MINIO_ROOT_PASSWORD",
	} {
		t.Setenv(key, "")
	}
}

func TestEnvOpenStorPrecedenceAndPartialPairFailure(t *testing.T) {
	clearOpenStorEnv(t)
	t.Setenv("OPENSTOR_ROOT_USER", "root-id")
	t.Setenv("OPENSTOR_ROOT_PASSWORD", "root-secret")
	t.Setenv("OPENSTOR_ACCESS_KEY", "access-id")
	t.Setenv("OPENSTOR_SECRET_KEY", "access-secret")
	got, err := NewEnvOpenStor().GetWithContext(defaultCredContext)
	if err != nil || got.AccessKeyID != "root-id" || got.SecretAccessKey != "root-secret" || got.SignerType != SignatureV4 {
		t.Fatalf("root pair result = %+v, %v", got, err)
	}

	clearOpenStorEnv(t)
	t.Setenv("OPENSTOR_ACCESS_KEY", "access-id")
	t.Setenv("OPENSTOR_SECRET_KEY", "access-secret")
	got, err = NewEnvOpenStor().GetWithContext(defaultCredContext)
	if err != nil || got.AccessKeyID != "access-id" || got.SignerType != SignatureV4 {
		t.Fatalf("access pair result = %+v, %v", got, err)
	}

	for _, tc := range []struct{ id, secret string }{
		{"OPENSTOR_ROOT_USER", "OPENSTOR_ROOT_PASSWORD"},
		{"OPENSTOR_ACCESS_KEY", "OPENSTOR_SECRET_KEY"},
	} {
		clearOpenStorEnv(t)
		t.Setenv(tc.id, "only-one")
		if _, err := NewEnvOpenStor().GetWithContext(defaultCredContext); err == nil {
			t.Errorf("partial pair %s accepted", tc.id)
		}
	}

	clearOpenStorEnv(t)
	got, err = NewEnvOpenStor().GetWithContext(defaultCredContext)
	if err != nil || got.SignerType != SignatureAnonymous {
		t.Fatalf("all-empty env result = %+v, %v", got, err)
	}

	clearOpenStorEnv(t)
	t.Setenv("OTTERIO_ROOT_USER", "legacy-id")
	t.Setenv("OTTERIO_ROOT_PASSWORD", "legacy-secret")
	t.Setenv("MINIO_ROOT_USER", "minio-id")
	t.Setenv("MINIO_ROOT_PASSWORD", "minio-secret")
	got, err = NewEnvOpenStor().GetWithContext(defaultCredContext)
	if err != nil || got.SignerType != SignatureAnonymous {
		t.Fatalf("legacy env provided credentials: %+v, %v", got, err)
	}
}

func TestFileOpenStorClientUsesOpenStorPathsAndRejectsSigV2(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX home path assertion")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	clearOpenStorEnv(t)
	configDir := filepath.Join(home, ".openstor-cli")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(configDir, "config.json")
	if err := os.WriteFile(configPath, []byte(`{"version":"10","aliases":{"local":{"accessKey":"file-id","secretKey":"file-secret","api":"S3v4"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := NewFileOpenStorClient("", "local").GetWithContext(defaultCredContext)
	if err != nil || got.AccessKeyID != "file-id" || got.SignerType != SignatureV4 {
		t.Fatalf("default OpenStor config result = %+v, %v", got, err)
	}
	if err := os.WriteFile(configPath, []byte(`{"version":"10","aliases":{"local":{"accessKey":"file-id","secretKey":"file-secret","api":"S3v2"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFileOpenStorClient("", "local").GetWithContext(defaultCredContext); err == nil || !strings.Contains(err.Error(), "unsupported signature") {
		t.Fatalf("SigV2 config error = %v", err)
	}
	t.Setenv("OPENSTOR_SHARED_CREDENTIALS_FILE", configPath)
	if _, err := NewFileOpenStorClient("", "local").GetWithContext(defaultCredContext); err == nil {
		t.Fatal("explicit shared file with SigV2 was accepted")
	}
}
