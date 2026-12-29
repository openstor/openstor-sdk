/*
 * OpenStor SDK
 * Copyright 2026 soulteary.
 *
 * Licensed under the Apache License, Version 2.0.
 */

package iampolicy

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseConfigDocumentModel(t *testing.T) {
	doc := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:ListBucket","Resource":"arn:aws:s3:::bucket","Condition":{"StringEquals":{"s3:prefix":"a"}}},{"Effect":"Allow","Action":["s3:GetObject","s3:PutObject"],"Resource":"arn:aws:s3:::bucket/*"}]}`
	p, err := ParseConfig(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Statements) != 2 {
		t.Fatalf("unexpected statement count: %d", len(p.Statements))
	}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	if !p.Statements[1].Actions.Match("s3:GetObject") || p.Statements[1].Actions.Match("s3:DeleteObject") {
		t.Fatal("action set matching mismatch")
	}
	if !p.Statements[1].Resources.Match("bucket/file", nil) {
		t.Fatal("resource matching mismatch")
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Policy
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if !decoded.Equals(*p) {
		t.Fatalf("round trip mismatch: %s", raw)
	}
}

func TestParseConfigRejectsUnknownFieldsAndConditions(t *testing.T) {
	for _, doc := range []string{
		`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:GetObject","Resource":"arn:aws:s3:::b/*","Condition":{"NoSuchOp":{"s3:prefix":"a"}}}]}`,
		`{"Version":"2012-10-17","Statement":[{"Effect":"Maybe","Action":"s3:GetObject","Resource":"arn:aws:s3:::b/*"}]}`,
	} {
		if _, err := ParseConfig(strings.NewReader(doc)); err == nil {
			t.Fatalf("invalid document accepted: %s", doc)
		}
	}
}

func TestMergeAndClone(t *testing.T) {
	first, err := ParseConfig(strings.NewReader(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:GetObject","Resource":"arn:aws:s3:::a/*"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	second, err := ParseConfig(strings.NewReader(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":"s3:GetObject","Resource":"arn:aws:s3:::a/*"},{"Effect":"Deny","Action":"s3:DeleteObject","Resource":"arn:aws:s3:::a/*"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	merged := first.Merge(*second)
	if len(merged.Statements) != 2 {
		t.Fatalf("duplicate statements were not merged: %d", len(merged.Statements))
	}
	clone := merged.Clone()
	if !clone.Equals(merged) {
		t.Fatal("clone differs from source")
	}
	clone.Statements[0].Effect = Deny
	if clone.Equals(merged) {
		t.Fatal("mutating clone changed equality")
	}
}
