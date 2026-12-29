/*
 * OpenStor SDK
 * Copyright 2026 soulteary.
 *
 * Licensed under the Apache License, Version 2.0.
 */

package auth

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCredentialsWireShapeAndValidity(t *testing.T) {
	cred := Credentials{AccessKey: "openstor", SecretKey: "openstorsecret", Status: AccountOn}
	raw, err := json.Marshal(cred)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Credentials
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.AccessKey != cred.AccessKey || decoded.SecretKey != cred.SecretKey || !decoded.IsValid() {
		t.Fatalf("round trip mismatch: %+v", decoded)
	}
	if (Credentials{AccessKey: "openstor", SecretKey: "short", Status: AccountOn}).IsValid() {
		t.Fatal("short secret accepted")
	}
	expired := Credentials{AccessKey: "openstor", SecretKey: "openstorsecret", Status: AccountOn, Expiration: time.Now().Add(-time.Hour).UTC()}
	if expired.IsValid() {
		t.Fatal("expired credential accepted")
	}
}
