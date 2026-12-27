package openstor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/openstor/openstor-sdk/v8/pkg/credentials"
)

func TestReplicationIntegrityHeadersContract(t *testing.T) {
	modified := time.Date(2026, 12, 25, 1, 2, 3, 4, time.UTC)
	internal := AdvancedPutOptions{
		SourceVersionID:         "11111111-1111-1111-1111-111111111111",
		SourceETag:              "source-etag",
		SourceMTime:             modified,
		ReplicationStatus:       ReplicationStatusReplica,
		ReplicationRequest:      true,
		SourceChecksumAlgorithm: "SHA256",
		SourceChecksumType:      "COMPOSITE",
		SourceEventHold:         `{"Mode":"GOVERNANCE","State":"ON"}`,
		SourceUploadIdentity:    `{"version":1}`,
	}
	opts := PutObjectOptions{
		UserMetadata: map[string]string{"meta": "value"},
		Internal:     internal,
	}
	header := opts.Header()
	want := map[string]string{
		"X-OpenStor-Source-Version-Id":         internal.SourceVersionID,
		"X-OpenStor-Source-Etag":               internal.SourceETag,
		"X-OpenStor-Source-Checksum-Algorithm": internal.SourceChecksumAlgorithm,
		"X-OpenStor-Source-Checksum-Type":      internal.SourceChecksumType,
		"X-OpenStor-Source-Event-Hold":         internal.SourceEventHold,
		"X-OpenStor-Source-Upload-Identity":    internal.SourceUploadIdentity,
	}
	for key, value := range want {
		if got := header.Get(key); got != value {
			t.Fatalf("%s = %q, want %q", key, got, value)
		}
	}
	for key := range header {
		lower := strings.ToLower(key)
		if strings.HasPrefix(lower, "x-openstor-internal-") || strings.HasPrefix(lower, "x-minio-") {
			t.Fatalf("forbidden serialized header %q", key)
		}
	}
}

func TestReplicationIntegrityWireRequestsContract(t *testing.T) {
	modified := time.Date(2026, 12, 25, 1, 2, 3, 4, time.UTC)
	internal := AdvancedPutOptions{
		SourceVersionID:         "11111111-1111-1111-1111-111111111111",
		SourceETag:              "source-etag",
		SourceMTime:             modified,
		ReplicationStatus:       ReplicationStatusReplica,
		ReplicationRequest:      true,
		SourceChecksumAlgorithm: "SHA256",
		SourceChecksumType:      "FULL_OBJECT",
		SourceEventHold:         `{"Mode":"GOVERNANCE","State":"ON"}`,
		SourceUploadIdentity:    `{"version":1}`,
	}
	var mu sync.Mutex
	var requests []*http.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.Clone(context.Background()))
		mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Query().Has("uploads"):
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte(`<InitiateMultipartUploadResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Bucket>b</Bucket><Key>k</Key><UploadId>u</UploadId></InitiateMultipartUploadResult>`))
		case r.Method == http.MethodPost && r.URL.Query().Get("uploadId") != "":
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte(`<CompleteMultipartUploadResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Bucket>b</Bucket><Key>k</Key><ETag>"etag"</ETag></CompleteMultipartUploadResult>`))
		case r.Method == http.MethodPut && r.URL.Query().Get("uploadId") != "":
			w.Header().Set("ETag", `"part-etag"`)
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer server.Close()
	client, err := New(server.URL, &Options{Creds: credentials.NewStaticV4("ak", "sk", ""), Region: "us-east-1", BucketLookup: BucketLookupPath, MaxRetries: 1})
	if err != nil {
		t.Fatal(err)
	}
	core := Core{Client: client}
	nextReq := func(index int) *http.Request {
		mu.Lock()
		defer mu.Unlock()
		if index >= len(requests) {
			t.Fatalf("missing captured request %d (have %d)", index, len(requests))
		}
		return requests[index]
	}
	if err := core.UpdateReplicationRetention(context.Background(), "dest", "key", PutObjectOptions{Internal: internal}); err != nil {
		t.Fatal(err)
	}
	retReq := nextReq(0)
	if !retReq.URL.Query().Has("replication-retention") {
		t.Fatalf("retention request query = %q", retReq.URL.RawQuery)
	}
	if got := retReq.URL.Query().Get("versionId"); got != internal.SourceVersionID {
		t.Fatalf("retention request versionId = %q", got)
	}
	for key, value := range map[string]string{
		"X-OpenStor-Source-Version-Id":          internal.SourceVersionID,
		"X-OpenStor-Source-Etag":                internal.SourceETag,
		"X-OpenStor-Source-Checksum-Algorithm":  internal.SourceChecksumAlgorithm,
		"X-OpenStor-Source-Checksum-Type":       internal.SourceChecksumType,
		"X-OpenStor-Source-Event-Hold":          internal.SourceEventHold,
		"X-OpenStor-Source-Upload-Identity":     internal.SourceUploadIdentity,
		"X-OpenStor-Source-Replication-Request": "true",
	} {
		if got := retReq.Header.Get(key); got != value {
			t.Fatalf("retention request %s = %q, want %q", key, got, value)
		}
	}

	_, err = core.NewMultipartUploadWithResult(context.Background(), "dest", "key", PutObjectOptions{Internal: internal})
	if err != nil {
		t.Fatal(err)
	}
	createReq := nextReq(1)
	if got := createReq.URL.Query().Get("versionId"); got != internal.SourceVersionID {
		t.Fatalf("initiate versionId = %q", got)
	}
	if got := createReq.Header.Get("X-OpenStor-Source-Checksum-Algorithm"); got != internal.SourceChecksumAlgorithm {
		t.Fatalf("initiate source checksum algorithm = %q", got)
	}
	if got := createReq.Header.Get("X-OpenStor-Source-Event-Hold"); got != internal.SourceEventHold {
		t.Fatalf("initiate source event hold = %q", got)
	}

	if _, err := core.PutObjectPart(context.Background(), "dest", "key", "u", 1, strings.NewReader("x"), 1, PutObjectPartOptions{Internal: internal}); err != nil {
		t.Fatal(err)
	}
	partReq := nextReq(2)
	if got := partReq.Header.Get("X-OpenStor-Source-Upload-Identity"); got != internal.SourceUploadIdentity {
		t.Fatalf("part source upload identity = %q", got)
	}
	if got := partReq.Header.Get("X-OpenStor-Source-Replication-Request"); got != "true" {
		t.Fatalf("part replication marker = %q", got)
	}

	completeOpts := PutObjectOptions{Internal: internal}
	if _, err := core.CompleteMultipartUpload(context.Background(), "dest", "key", "u", []CompletePart{{PartNumber: 1, ETag: "part-etag"}}, completeOpts); err != nil {
		t.Fatal(err)
	}
	completeReq := nextReq(3)
	if got := completeReq.URL.Query().Get("versionId"); got != internal.SourceVersionID {
		t.Fatalf("complete versionId = %q", got)
	}
	if got := completeReq.Header.Get("X-OpenStor-Source-Etag"); got != internal.SourceETag {
		t.Fatalf("complete source etag = %q", got)
	}
	if got := completeReq.Header.Get("X-OpenStor-Source-Upload-Identity"); got != internal.SourceUploadIdentity {
		t.Fatalf("complete source upload identity = %q", got)
	}
}

func TestReplicationMetadataRequestStatHeaderContract(t *testing.T) {
	opts := StatObjectOptions{
		Checksum: true,
		Internal: AdvancedGetOptions{ReplicationMetadataRequest: true},
	}
	header := opts.Header()
	if got := header.Get("x-amz-checksum-mode"); got != "ENABLED" {
		t.Fatalf("checksum mode header = %q, want ENABLED", got)
	}
	if got := header.Get("X-OpenStor-Source-Replication-Request"); got != "true" {
		t.Fatalf("replication metadata request header = %q, want true", got)
	}
	for key := range header {
		lower := strings.ToLower(key)
		if strings.HasPrefix(lower, "x-openstor-internal-") || strings.HasPrefix(lower, "x-minio-") {
			t.Fatalf("forbidden stat request header %q", key)
		}
	}
}
