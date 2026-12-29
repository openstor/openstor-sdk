/*
 * OpenStor SDK
 * Copyright 2026 soulteary.
 *
 * Licensed under the Apache License, Version 2.0.
 */

package iampolicy

import "unicode/utf8"

// ID is a policy identifier.
type ID string

// IsValid reports whether the identifier is valid UTF-8.
func (id ID) IsValid() bool { return utf8.ValidString(string(id)) }

// Effect is a policy statement effect.
type Effect string

// Policy effects.
const (
	Allow Effect = "Allow"
	Deny         = "Deny"
)

// IsAllowed applies the effect to a boolean check.
func (effect Effect) IsAllowed(b bool) bool {
	if effect == Allow {
		return b
	}
	return !b
}

// IsValid reports whether the effect is Allow or Deny.
func (effect Effect) IsValid() bool {
	return effect == Allow || effect == Deny
}
