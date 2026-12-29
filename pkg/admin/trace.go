/*
 * OpenStor SDK
 * Copyright 2026 soulteary.
 *
 * Licensed under the Apache License, Version 2.0.
 */

package admin

import (
	"net/http"
	"time"
)

// TraceType indicates the kind of trace record.
type TraceType int

const (
	// TraceHTTP traces OpenStor S3 and internode HTTP requests.
	TraceHTTP TraceType = iota
	// TraceOS traces Go os package calls.
	TraceOS
	// TraceStorage traces OpenStor storage layer calls.
	TraceStorage
)

// TraceInfo represents one trace record.
type TraceInfo struct {
	TraceType TraceType `json:"type"`

	NodeName string    `json:"nodename"`
	FuncName string    `json:"funcname"`
	Time     time.Time `json:"time"`

	ReqInfo   TraceRequestInfo  `json:"request"`
	RespInfo  TraceResponseInfo `json:"response"`
	CallStats TraceCallStats    `json:"stats"`

	StorageStats TraceStorageStats `json:"storageStats"`
	OSStats      TraceOSStats      `json:"osStats"`
}

// TraceStorageStats records OpenStor storage layer call statistics.
type TraceStorageStats struct {
	Path     string        `json:"path"`
	Duration time.Duration `json:"duration"`
}

// TraceOSStats records operating-system call statistics.
type TraceOSStats struct {
	Path     string        `json:"path"`
	Duration time.Duration `json:"duration"`
}

// TraceCallStats records request statistics.
type TraceCallStats struct {
	InputBytes      int           `json:"inputbytes"`
	OutputBytes     int           `json:"outputbytes"`
	Latency         time.Duration `json:"latency"`
	TimeToFirstByte time.Duration `json:"timetofirstbyte"`
}

// TraceRequestInfo represents an HTTP request trace.
type TraceRequestInfo struct {
	Time     time.Time   `json:"time"`
	Proto    string      `json:"proto"`
	Method   string      `json:"method"`
	Path     string      `json:"path,omitempty"`
	RawQuery string      `json:"rawquery,omitempty"`
	Headers  http.Header `json:"headers,omitempty"`
	Body     []byte      `json:"body,omitempty"`
	Client   string      `json:"client"`
}

// TraceResponseInfo represents an HTTP response trace.
type TraceResponseInfo struct {
	Time       time.Time   `json:"time"`
	Headers    http.Header `json:"headers,omitempty"`
	Body       []byte      `json:"body,omitempty"`
	StatusCode int         `json:"statuscode,omitempty"`
}
