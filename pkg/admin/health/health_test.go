/*
 * OpenStor SDK
 * Copyright 2026 soulteary.
 *
 * Licensed under the Apache License, Version 2.0.
 */

package health

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"testing"
)

func TestHealthWireJSONAndGobRoundTrip(t *testing.T) {
	info := SysHealthInfo{
		CPUInfo: []ServerCPUInfo{{Addr: "node1", CPUStat: []CPUInfoStat{{CPU: 1, VendorID: "v", ModelName: "m"}}, TimeStat: []CPUTimesStat{{CPU: "cpu1", User: 1.5}}}},
		DiskHwInfo: []ServerDiskHwInfo{{
			Addr:     "node1",
			Usage:    []*DiskUsageStat{{Path: "/data", Total: 100, Free: 40, Used: 60}},
			Counters: map[string]DiskIOCountersStat{"sda": {ReadBytes: 7, WriteBytes: 8}},
		}},
		ProcInfo: []ServerProcInfo{{Addr: "node1", Processes: []SysProcess{{Pid: 1, IOCounters: &ProcessIOCountersStat{ReadCount: 2}}}}},
	}
	health := HealthInfo{Sys: info}
	raw, err := json.Marshal(health)
	if err != nil {
		t.Fatal(err)
	}
	var decoded HealthInfo
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Sys.CPUInfo[0].Addr != "node1" || decoded.Sys.DiskHwInfo[0].Counters["sda"].ReadBytes != 7 || decoded.Sys.ProcInfo[0].Processes[0].IOCounters.ReadCount != 2 {
		t.Fatalf("json round trip mismatch: %s", raw)
	}
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(decoded); err != nil {
		t.Fatal(err)
	}
	var gobDecoded HealthInfo
	if err := gob.NewDecoder(&buf).Decode(&gobDecoded); err != nil {
		t.Fatal(err)
	}
	if gobDecoded.Sys.DiskHwInfo[0].Usage[0].Total != 100 || gobDecoded.Sys.ProcInfo[0].Processes[0].Pid != 1 {
		t.Fatalf("gob round trip mismatch")
	}
	if got := decoded.Sys.DiskHwInfo[0].GetTotalCapacity(); got != 100 {
		t.Fatalf("capacity helper mismatch: %d", got)
	}
}
