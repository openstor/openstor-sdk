/*
 * OpenStor SDK
 * Copyright 2026 soulteary.
 *
 * Licensed under the Apache License, Version 2.0.
 */

package admin

import (
	"encoding/json"
	"testing"
)

func TestAdminWireJSONFieldNamesUnchanged(t *testing.T) {
	report, err := json.Marshal(BandwidthReport{BucketStats: map[string]BandwidthDetails{"b": {LimitInBytesPerSecond: 1, CurrentBandwidthInBytesPerSecond: 2}}})
	if err != nil || string(report) != `{"bucketStats":{"b":{"limitInBits":1,"currentBandwidth":2}}}` {
		t.Fatalf("bandwidth wire changed: %s %v", report, err)
	}
	info, err := json.Marshal(TraceInfo{TraceType: TraceStorage, NodeName: "n"})
	if err != nil || !json.Valid(info) {
		t.Fatalf("trace wire invalid: %v", err)
	}
	var decoded TraceInfo
	if err := json.Unmarshal(info, &decoded); err != nil || decoded.TraceType != TraceStorage || decoded.NodeName != "n" {
		t.Fatalf("trace round trip mismatch: %+v %v", decoded, err)
	}
}
