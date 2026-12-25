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
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/openstor/openstor-sdk/v8/pkg/encrypt"
)

func TestGetPartStreamsRangeAndResponseMetadata(t *testing.T) {
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.Method != http.MethodGet || r.URL.Path != "/"+settingsBucket+"/"+annotationObject ||
			!query.Has("part") || query.Get("part") != "" || query.Get("partNumber") != "7" ||
			query.Get("uploadId") != contractUploadID || query.Get("versionId") != protectedVersion || len(query) != 4 {
			t.Errorf("GetPart request = %s %s", r.Method, r.URL)
		}
		if got := r.Header.Get("Range"); got != "bytes=2-4" {
			t.Errorf("Range = %q, want bytes=2-4", got)
		}
		if got := r.Header.Get("x-amz-checksum-mode"); got != "ENABLED" {
			t.Errorf("checksum mode = %q, want ENABLED", got)
		}
		w.Header().Set("ETag", `"part-seven"`)
		w.Header().Set("x-amz-version-id", protectedVersion)
		w.Header().Set("x-amz-checksum-algorithm", "CRC32C")
		w.Header().Set("x-amz-checksum-type", "COMPOSITE")
		w.Header().Set("x-amz-multipart-upload-status", "IN_PROGRESS")
		w.Header().Set("Content-Range", "bytes 2-4/10")
		w.Header().Set("Content-Length", "3")
		w.WriteHeader(http.StatusPartialContent)
		io.WriteString(w, "cde")
	})

	opts := GetPartOptions{PartNumber: 7, VersionID: protectedVersion, Checksum: true}
	if err := opts.SetRange(2, 4); err != nil {
		t.Fatal(err)
	}
	result, err := client.GetPart(t.Context(), settingsBucket, annotationObject, contractUploadID, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer result.Body.Close()
	body, err := io.ReadAll(result.Body)
	if err != nil || string(body) != "cde" {
		t.Fatalf("part body = %q, %v; want cde", body, err)
	}
	if result.ETag != "part-seven" || result.VersionID != protectedVersion ||
		result.ChecksumAlgorithm != "CRC32C" || result.ChecksumType != "COMPOSITE" ||
		result.MultipartUploadStatus != "IN_PROGRESS" || result.Size != 3 {
		t.Errorf("part result = %+v", result)
	}
}

func TestGetPartRejectsSSECBeforeSending(t *testing.T) {
	var requests atomic.Int32
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	})
	sse, err := encrypt.NewSSEC(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.GetPart(t.Context(), settingsBucket, annotationObject, contractUploadID, GetPartOptions{
		PartNumber: 1, ServerSideEncryption: sse,
	})
	if err == nil || result != nil {
		t.Fatalf("SSE-C GetPart = %+v, %v; want local rejection", result, err)
	}
	if got := requests.Load(); got != 0 {
		t.Errorf("SSE-C rejection sent %d requests", got)
	}
}

func TestGetPartValidatesUploadAndPartNumber(t *testing.T) {
	var requests atomic.Int32
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	})
	for _, tc := range []struct {
		name     string
		uploadID string
		part     int
	}{
		{name: "empty upload", uploadID: "", part: 1},
		{name: "zero part", uploadID: contractUploadID, part: 0},
		{name: "negative part", uploadID: contractUploadID, part: -1},
		{name: "part above maximum", uploadID: contractUploadID, part: 10001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := client.GetPart(t.Context(), settingsBucket, annotationObject, tc.uploadID, GetPartOptions{PartNumber: tc.part})
			if err == nil || result != nil {
				t.Errorf("GetPart = %+v, %v; want validation error", result, err)
			}
		})
	}
	if got := requests.Load(); got != 0 {
		t.Errorf("validation failures sent %d requests", got)
	}
}

func TestGetPartReturnsTypedMultipartErrors(t *testing.T) {
	for _, code := range []string{"NoSuchPart", "NoSuchUpload"} {
		t.Run(code, func(t *testing.T) {
			client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprintf(w, "<Error><Code>%s</Code><Message>multipart read failed</Message><BucketName>%s</BucketName><Key>%s</Key></Error>",
					code, settingsBucket, annotationObject)
			})
			result, err := client.GetPart(t.Context(), settingsBucket, annotationObject, contractUploadID, GetPartOptions{PartNumber: 3})
			if result != nil {
				result.Body.Close()
				t.Fatal("error response returned a part body")
			}
			response := ToErrorResponse(err)
			if response.Code != code || response.StatusCode != http.StatusNotFound || response.Message != "multipart read failed" {
				t.Errorf("error = %#v, want typed %s", response, code)
			}
		})
	}
}
