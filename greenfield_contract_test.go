// Copyright 2026 OpenStor contributors. Licensed under the Apache License, Version 2.0.

package openstor

import (
	"encoding/xml"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalRestoreXMLHasDaysAndNoSelectFields(t *testing.T) {
	req := RestoreRequest{}
	req.SetDays(3)
	req.SetGlacierJobParameters(GlacierJobParameters{Tier: TierStandard})
	req.SetTier(TierBulk)
	req.SetDescription("archive recovery")
	doc, err := xml.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(doc), "<Days>3</Days>") || strings.Contains(string(doc), "SelectParameters") || strings.Contains(string(doc), "OutputLocation") {
		t.Fatalf("unexpected restore XML: %s", doc)
	}
}

func TestRemovedLegacyIdentifiersAbsentFromProductionSources(t *testing.T) {
	removed := []string{
		"SelectObjectContent", "SelectParameters", "NewEnvOtterIO", "NewEnvMinio", "FileMinioClient",
		"NewLDAPIdentity", "NewSSEKMS", "NewConfigurationSSEKMS", "UpdateObjectEncryption",
		"SignatureV2", "NewStaticV2", "SignV2", "PreSignV2", "rdmaClientHandle",
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"pkg/credentials", "pkg/encrypt", "pkg/sse", "pkg/signer"} {
		more, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, more...)
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}
		_ = parsed
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, symbol := range removed {
			if strings.Contains(string(content), symbol) {
				t.Errorf("%s still contains removed symbol %q", file, symbol)
			}
		}
	}
}
