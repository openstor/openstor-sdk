/*
 * MinIO Go Library for Amazon S3 Compatible Cloud Storage
 * Copyright 2026 MinIO, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package openstor

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

func TestEventHoldUploadHeaders(t *testing.T) {
	for _, tc := range []struct {
		name          string
		duration      *EventHoldDuration
		header, value string
		absent        string
	}{
		{name: "days", duration: &EventHoldDuration{Days: new(uint(7))}, header: "x-amz-object-lock-event-hold-duration-days", value: "7", absent: "x-amz-object-lock-event-hold-duration-years"},
		{name: "years", duration: &EventHoldDuration{Years: new(uint(2))}, header: "x-amz-object-lock-event-hold-duration-years", value: "2", absent: "x-amz-object-lock-event-hold-duration-days"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("x-amz-object-lock-event-hold"); got != "ON" {
					t.Errorf("event hold = %q, want ON", got)
				}
				if got := r.Header.Get(tc.header); got != tc.value {
					t.Errorf("%s = %q, want %s", tc.header, got, tc.value)
				}
				if got := r.Header.Get(tc.absent); got != "" {
					t.Errorf("unexpected duration header %s = %q", tc.absent, got)
				}
				io.WriteString(w, "<InitiateMultipartUploadResult><UploadId>upload-1</UploadId></InitiateMultipartUploadResult>")
			})
			core := Core{Client: client}
			_, err := core.NewMultipartUpload(t.Context(), settingsBucket, annotationObject, PutObjectOptions{
				Mode: Governance, EventHold: EventHoldEnabled, EventHoldDuration: tc.duration,
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestEventHoldObjectRetentionXML(t *testing.T) {
	const payload = "<Retention><Mode>GOVERNANCE</Mode><EventHold>ON</EventHold><EventHoldDuration><Days>7</Days></EventHoldDuration></Retention>"
	client := objectProtectionClient(t, protectionRequest{
		method: http.MethodPut, query: "retention", status: http.StatusNoContent, payload: payload,
	})
	mode, status := Governance, EventHoldEnabled
	err := client.PutObjectRetention(t.Context(), settingsBucket, annotationObject, PutObjectRetentionOptions{
		Mode: &mode, EventHold: &status, EventHoldDuration: &EventHoldDuration{Days: new(uint(7))}, VersionID: protectedVersion,
	})
	if err != nil {
		t.Fatal(err)
	}

	reader := objectProtectionClient(t, protectionRequest{
		method: http.MethodGet, query: "retention", status: http.StatusOK, body: payload,
	})
	gotMode, gotDate, gotStatus, gotDuration, err := reader.GetObjectRetentionWithEventHold(t.Context(), settingsBucket, annotationObject, protectedVersion)
	if err != nil {
		t.Fatal(err)
	}
	if gotMode == nil || *gotMode != Governance || gotDate != nil || gotStatus == nil || *gotStatus != EventHoldEnabled ||
		gotDuration == nil || gotDuration.Days == nil || *gotDuration.Days != 7 || gotDuration.Years != nil {
		t.Errorf("event retention = mode %v, date %v, status %v, duration %+v", gotMode, gotDate, gotStatus, gotDuration)
	}
}

func TestEventHoldDefaultRetentionXML(t *testing.T) {
	mode := Governance
	for _, tc := range []struct {
		name           string
		validity       *uint
		unit           *ValidityUnit
		eventHold      *EventHoldDuration
		defaultContent string
	}{
		{
			name: "event only", eventHold: &EventHoldDuration{Days: new(uint(7))},
			defaultContent: "<Mode>GOVERNANCE</Mode><DefaultEventHold><Days>7</Days></DefaultEventHold>",
		},
		{
			name: "fixed and event", validity: new(uint(30)), unit: new(Days), eventHold: &EventHoldDuration{Years: new(uint(2))},
			defaultContent: "<Mode>GOVERNANCE</Mode><Days>30</Days><DefaultEventHold><Years>2</Years></DefaultEventHold>",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload := "<ObjectLockConfiguration><ObjectLockEnabled>Enabled</ObjectLockEnabled><Rule><DefaultRetention>" +
				tc.defaultContent + "</DefaultRetention></Rule></ObjectLockConfiguration>"
			client := bucketSettingsClient(t, settingsRequest{
				method: http.MethodPut, query: "object-lock", status: http.StatusOK, want: payload,
			})
			if err := client.SetBucketObjectLockConfigWithEventHold(t.Context(), settingsBucket, &mode, tc.validity, tc.unit, tc.eventHold); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestEventHoldOnlyDefaultRoundTripDoesNotInventFixedRetention(t *testing.T) {
	const payload = "<ObjectLockConfiguration><ObjectLockEnabled>Enabled</ObjectLockEnabled><Rule><DefaultRetention><Mode>GOVERNANCE</Mode><DefaultEventHold><Days>7</Days></DefaultEventHold></DefaultRetention></Rule></ObjectLockConfiguration>"
	newClient := func() *Client {
		return bucketSettingsClient(t, settingsRequest{method: http.MethodGet, query: "object-lock", status: http.StatusOK, body: payload})
	}
	client := newClient()
	enabled, mode, validity, unit, eventHold, err := client.GetObjectLockConfigWithEventHold(t.Context(), settingsBucket)
	if err != nil || enabled != "Enabled" {
		t.Fatalf("object lock = %q, %v", enabled, err)
	}
	if mode == nil || *mode != Governance || validity != nil || unit != nil || eventHold == nil ||
		eventHold.Days == nil || *eventHold.Days != 7 || eventHold.Years != nil {
		t.Errorf("event-only default = mode %v, fixed (%v, %v), event %+v", mode, validity, unit, eventHold)
	}

	legacyClient := newClient()
	_, legacyMode, legacyValidity, legacyUnit, err := legacyClient.GetObjectLockConfig(t.Context(), settingsBucket)
	if err != nil || legacyMode == nil || *legacyMode != Governance || legacyValidity != nil || legacyUnit != nil {
		t.Errorf("legacy event-only view = mode %v, validity %v, unit %v, error %v", legacyMode, legacyValidity, legacyUnit, err)
	}
}

func TestEventHoldUploadOptionsValidation(t *testing.T) {
	invalid := []struct {
		name     string
		status   EventHoldStatus
		duration *EventHoldDuration
	}{
		{name: "invalid status", status: EventHoldStatus("BOGUS"), duration: &EventHoldDuration{Days: new(uint(1))}},
		{name: "on missing duration", status: EventHoldEnabled},
		{name: "off with duration", status: EventHoldDisabled, duration: &EventHoldDuration{Days: new(uint(1))}},
		{name: "duration without status", duration: &EventHoldDuration{Days: new(uint(1))}},
		{name: "both units", status: EventHoldEnabled, duration: &EventHoldDuration{Days: new(uint(1)), Years: new(uint(1))}},
		{name: "zero days", status: EventHoldEnabled, duration: &EventHoldDuration{Days: new(uint(0))}},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, "<Error><Code>InvalidRequest</Code></Error>")
			})
			core := Core{Client: client}
			opts := PutObjectOptions{EventHold: tc.status, EventHoldDuration: tc.duration}
			if _, err := core.NewMultipartUpload(t.Context(), settingsBucket, annotationObject, opts); err == nil {
				t.Error("NewMultipartUpload accepted invalid event-hold options")
			}
			if _, err := core.PutObject(t.Context(), settingsBucket, annotationObject, strings.NewReader("payload"), 7, "", "", opts); err == nil {
				t.Error("Core.PutObject accepted invalid event-hold options")
			}
			if _, err := client.PutObject(t.Context(), settingsBucket, annotationObject, strings.NewReader("payload"), 7, opts); err == nil {
				t.Error("PutObject accepted invalid event-hold options")
			}
			if got := requests.Load(); got != 0 {
				t.Errorf("invalid event-hold options sent %d requests", got)
			}
		})
	}
}
