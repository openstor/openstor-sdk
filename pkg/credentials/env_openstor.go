// Copyright 2026 OpenStor contributors. Licensed under the Apache License, Version 2.0.

package credentials

import (
	"fmt"
	"os"
)

// EnvOpenStor retrieves credentials from the environment of the running
// process. It recognizes the OpenStor root credential pair and the
// access-key pair. A partially populated pair is an explicit error.
type EnvOpenStor struct {
	retrieved bool
}

// NewEnvOpenStor returns credentials backed by OpenStor environment variables.
func NewEnvOpenStor() *Credentials {
	return New(&EnvOpenStor{})
}

func (e *EnvOpenStor) retrieve() (Value, error) {
	e.retrieved = false

	rootID, rootSecret := os.Getenv("OPENSTOR_ROOT_USER"), os.Getenv("OPENSTOR_ROOT_PASSWORD")
	accessID, accessSecret := os.Getenv("OPENSTOR_ACCESS_KEY"), os.Getenv("OPENSTOR_SECRET_KEY")

	if (rootID == "") != (rootSecret == "") {
		return Value{}, fmt.Errorf("credentials: OPENSTOR_ROOT_USER and OPENSTOR_ROOT_PASSWORD must be set together")
	}
	if rootID != "" {
		e.retrieved = true
		return Value{AccessKeyID: rootID, SecretAccessKey: rootSecret, SignerType: SignatureV4}, nil
	}
	if (accessID == "") != (accessSecret == "") {
		return Value{}, fmt.Errorf("credentials: OPENSTOR_ACCESS_KEY and OPENSTOR_SECRET_KEY must be set together")
	}
	if accessID != "" {
		e.retrieved = true
		return Value{AccessKeyID: accessID, SecretAccessKey: accessSecret, SignerType: SignatureV4}, nil
	}
	e.retrieved = true
	return Value{SignerType: SignatureAnonymous}, nil
}

// Retrieve reads the OpenStor environment credentials.
func (e *EnvOpenStor) Retrieve() (Value, error) { return e.retrieve() }

// RetrieveWithCredContext is like Retrieve.
func (e *EnvOpenStor) RetrieveWithCredContext(_ *CredContext) (Value, error) { return e.retrieve() }

// IsExpired reports whether the credentials have not yet been read.
func (e *EnvOpenStor) IsExpired() bool { return !e.retrieved }
