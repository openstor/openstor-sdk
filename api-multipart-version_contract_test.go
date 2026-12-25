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
	"testing"
	"time"
)

func TestMultipartVersionCreateResultAndLegacyCreate(t *testing.T) {
	initiated := time.Date(2026, time.December, 25, 12, 34, 56, 0, time.FixedZone("west", -7*60*60))
	for _, withResult := range []bool{true, false} {
		client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || !r.URL.Query().Has("uploads") {
				t.Errorf("create request = %s %s", r.Method, r.URL)
			}
			w.Header().Set("x-amz-version-id", "upload-version")
			w.Header().Set("Date", initiated.UTC().Format(http.TimeFormat))
			io.WriteString(w, "<InitiateMultipartUploadResult><Bucket>"+settingsBucket+"</Bucket><Key>"+annotationObject+"</Key><UploadId>upload-1</UploadId></InitiateMultipartUploadResult>")
		})
		core := Core{Client: client}
		if withResult {
			result, err := core.NewMultipartUploadWithResult(t.Context(), settingsBucket, annotationObject, PutObjectOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if result.UploadID != "upload-1" || result.VersionID != "upload-version" || result.Key != annotationObject ||
				!result.Initiated.Equal(initiated) {
				t.Errorf("create result = %+v", result)
			}
			continue
		}
		uploadID, err := core.NewMultipartUpload(t.Context(), settingsBucket, annotationObject, PutObjectOptions{})
		if err != nil || uploadID != "upload-1" {
			t.Errorf("legacy create = %q, %v", uploadID, err)
		}
	}
}

func TestMultipartVersionAbortResultAndLegacyAbort(t *testing.T) {
	for _, withResult := range []bool{true, false} {
		client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodDelete || r.URL.Query().Get("uploadId") != "upload-1" {
				t.Errorf("abort request = %s %s", r.Method, r.URL)
			}
			w.Header().Set("x-amz-version-id", "upload-version")
			w.WriteHeader(http.StatusNoContent)
		})
		core := Core{Client: client}
		if withResult {
			result, err := core.AbortMultipartUploadWithResult(t.Context(), settingsBucket, annotationObject, "upload-1")
			if err != nil {
				t.Fatal(err)
			}
			if result.UploadID != "upload-1" || result.VersionID != "upload-version" || result.Key != annotationObject {
				t.Errorf("abort result = %+v", result)
			}
			continue
		}
		if err := core.AbortMultipartUpload(t.Context(), settingsBucket, annotationObject, "upload-1"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMultipartVersionUploadPartResponseHeader(t *testing.T) {
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Query().Get("partNumber") != "2" || r.URL.Query().Get("uploadId") != "upload-1" {
			t.Errorf("upload part request = %s %s", r.Method, r.URL)
		}
		w.Header().Set("ETag", `"part-two"`)
		w.Header().Set("x-amz-version-id", "upload-version")
	})
	core := Core{Client: client}
	part, err := core.PutObjectPart(t.Context(), settingsBucket, annotationObject, "upload-1", 2, strings.NewReader("part"), 4, PutObjectPartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if part.PartNumber != 2 || part.ETag != "part-two" || part.VersionID != "upload-version" {
		t.Errorf("uploaded part = %+v", part)
	}
}

func TestMultipartVersionUploadPartCopyResponseHeader(t *testing.T) {
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.Header.Get("x-amz-copy-source") != "source-bucket/source-object" ||
			r.URL.Query().Get("partNumber") != "3" || r.URL.Query().Get("uploadId") != "upload-1" {
			t.Errorf("copy part request = %s %s, headers = %v", r.Method, r.URL, r.Header)
		}
		w.Header().Set("x-amz-version-id", "upload-version")
		io.WriteString(w, "<CopyPartResult><ETag>copied-part</ETag><LastModified>2026-12-25T12:00:00Z</LastModified></CopyPartResult>")
	})
	core := Core{Client: client}
	part, err := core.CopyObjectPart(t.Context(), "source-bucket", "source-object", settingsBucket, annotationObject, "upload-1", 3, 0, 4, nil)
	if err != nil {
		t.Fatal(err)
	}
	if part.PartNumber != 3 || part.ETag != "copied-part" || part.VersionID != "upload-version" {
		t.Errorf("copied part = %+v", part)
	}
}

func TestMultipartVersionListPartsResponseHeader(t *testing.T) {
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Query().Get("uploadId") != "upload-1" {
			t.Errorf("list parts request = %s %s", r.Method, r.URL)
		}
		w.Header().Set("x-amz-version-id", "upload-version")
		io.WriteString(w, "<ListPartsResult><Bucket>"+settingsBucket+"</Bucket><Key>"+annotationObject+"</Key><UploadId>upload-1</UploadId><Part><PartNumber>1</PartNumber><ETag>\"part-one\"</ETag><Size>4</Size></Part></ListPartsResult>")
	})
	core := Core{Client: client}
	result, err := core.ListObjectParts(t.Context(), settingsBucket, annotationObject, "upload-1", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.VersionID != "upload-version" || len(result.ObjectParts) != 1 || result.ObjectParts[0].ETag != `"part-one"` {
		t.Errorf("list parts result = %+v", result)
	}
}

func TestMultipartVersionListUploadsResponseBody(t *testing.T) {
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !r.URL.Query().Has("uploads") {
			t.Errorf("list uploads request = %s %s", r.Method, r.URL)
		}
		io.WriteString(w, "<ListMultipartUploadsResult><Bucket>"+settingsBucket+"</Bucket><Upload><Key>"+annotationObject+"</Key><UploadId>upload-1</UploadId><VersionId>upload-version</VersionId><Initiated>2026-12-25T12:34:56.123456789Z</Initiated></Upload></ListMultipartUploadsResult>")
	})
	core := Core{Client: client}
	result, err := core.ListMultipartUploads(t.Context(), settingsBucket, "", "", "", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Uploads) != 1 {
		t.Fatalf("uploads = %+v", result.Uploads)
	}
	upload := result.Uploads[0]
	wantTime := time.Date(2026, time.December, 25, 12, 34, 56, 123456789, time.UTC)
	if upload.UploadID != "upload-1" || upload.VersionID != "upload-version" || !upload.Initiated.Equal(wantTime) {
		t.Errorf("listed upload = %+v", upload)
	}
}
