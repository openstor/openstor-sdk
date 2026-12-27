package openstor

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestAdvancedReplicationHeaders(t *testing.T) {
	modified := time.Date(2025, time.July, 18, 8, 9, 10, 11, time.UTC)

	t.Run("put", func(t *testing.T) {
		var got http.Header
		client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
			got = r.Header.Clone()
			w.Header().Set("ETag", `"uploaded-etag"`)
			w.WriteHeader(http.StatusOK)
		})

		_, err := client.PutObject(t.Context(), "bucket", "object", strings.NewReader("data"), 4, PutObjectOptions{
			DisableMultipart: true,
			Internal: AdvancedPutOptions{
				SourceETag: "source-etag", SourceMTime: modified,
				ReplicationStatus: ReplicationStatusReplica, ReplicationRequest: true, ReplicationValidityCheck: true,
				LegalholdTimestamp: modified, RetentionTimestamp: modified, TaggingTimestamp: modified,
			},
		})
		if err != nil {
			t.Fatalf("PutObject: %v", err)
		}
		assertOpenStorReplicationHeaders(t, got, map[string]string{
			"X-Amz-Replication-Status":                          "REPLICA",
			"X-OpenStor-Source-Mtime":                           modified.Format(time.RFC3339Nano),
			"X-OpenStor-Source-Etag":                            "source-etag",
			"X-OpenStor-Source-Replication-Request":             "true",
			"X-OpenStor-Source-Replication-Check":               "true",
			"X-OpenStor-Source-Replication-LegalHold-Timestamp": modified.Format(time.RFC3339Nano),
			"X-OpenStor-Source-Replication-Retention-Timestamp": modified.Format(time.RFC3339Nano),
			"X-OpenStor-Source-Replication-Tagging-Timestamp":   modified.Format(time.RFC3339Nano),
		})
	})

	t.Run("copy", func(t *testing.T) {
		var got http.Header
		client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
			got = r.Header.Clone()
			fmt.Fprintf(w, "<CopyObjectResult><LastModified>%s</LastModified><ETag>\"copied-etag\"</ETag></CopyObjectResult>", modified.Format(time.RFC3339Nano))
		})

		core := Core{Client: client}
		_, err := core.CopyObject(t.Context(), "source-bucket", "source-object", "bucket", "object", nil,
			CopySrcOptions{}, PutObjectOptions{Internal: AdvancedPutOptions{
				SourceETag: "source-etag", SourceMTime: modified,
				ReplicationStatus: ReplicationStatusReplica, ReplicationRequest: true, ReplicationValidityCheck: true,
				LegalholdTimestamp: modified, RetentionTimestamp: modified, TaggingTimestamp: modified,
			}})
		if err != nil {
			t.Fatalf("CopyObject: %v", err)
		}
		assertOpenStorReplicationHeaders(t, got, map[string]string{
			"X-Amz-Replication-Status":                          "REPLICA",
			"X-OpenStor-Source-Mtime":                           modified.Format(time.RFC3339Nano),
			"X-OpenStor-Source-Etag":                            "source-etag",
			"X-OpenStor-Source-Replication-Request":             "true",
			"X-OpenStor-Source-Replication-Check":               "true",
			"X-OpenStor-Source-Replication-LegalHold-Timestamp": modified.Format(time.RFC3339Nano),
			"X-OpenStor-Source-Replication-Retention-Timestamp": modified.Format(time.RFC3339Nano),
			"X-OpenStor-Source-Replication-Tagging-Timestamp":   modified.Format(time.RFC3339Nano),
		})
	})

	t.Run("get", func(t *testing.T) {
		var got http.Header
		client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
			got = r.Header.Clone()
			w.Header().Set("Content-Length", "4")
			w.Header().Set("Last-Modified", modified.Format(http.TimeFormat))
			w.Header().Set("ETag", `"object-etag"`)
			_, _ = io.WriteString(w, "data")
		})

		object, err := client.GetObject(t.Context(), "bucket", "object", GetObjectOptions{
			Internal: AdvancedGetOptions{ReplicationProxyRequest: "replica-b"},
		})
		if err != nil {
			t.Fatalf("GetObject: %v", err)
		}
		defer object.Close()
		if _, err = io.ReadAll(object); err != nil {
			t.Fatalf("read object: %v", err)
		}
		assertOpenStorReplicationHeaders(t, got, map[string]string{
			"X-OpenStor-Source-Proxy-Request": "replica-b",
		})
	})

	t.Run("stat readiness", func(t *testing.T) {
		var got http.Header
		client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
			got = r.Header.Clone()
			w.Header().Set("X-Amz-Delete-Marker", "true")
			w.Header().Set("X-Amz-Version-Id", "version-1")
			w.Header().Set("X-OpenStor-Replication-Ready", "true")
			w.WriteHeader(http.StatusNotFound)
		})

		info, err := client.StatObject(t.Context(), "bucket", "object", StatObjectOptions{
			Internal: AdvancedGetOptions{
				ReplicationDeleteMarker: true, IsReplicationReadyForDeleteMarker: true, ReplicationProxyRequest: "replica-b",
			},
		})
		if err == nil {
			t.Fatal("StatObject: expected a delete-marker error")
		}
		if !info.ReplicationReady {
			t.Error("StatObject: OpenStor replication readiness response was not recognized")
		}
		assertOpenStorReplicationHeaders(t, got, map[string]string{
			"X-OpenStor-Source-DeleteMarker":     "true",
			"X-OpenStor-Check-Replication-Ready": "true",
			"X-OpenStor-Source-Proxy-Request":    "replica-b",
		})
	})

	t.Run("bucket delete", func(t *testing.T) {
		var got http.Header
		client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
			got = r.Header.Clone()
			w.WriteHeader(http.StatusNoContent)
		})

		err := client.RemoveBucketWithOptions(t.Context(), "bucket", RemoveBucketOptions{ForceDelete: true})
		if err != nil {
			t.Fatalf("RemoveBucketWithOptions: %v", err)
		}
		assertOpenStorReplicationHeaders(t, got, map[string]string{
			"x-openstor-force-delete": "true",
		})
	})

	t.Run("delete", func(t *testing.T) {
		var got http.Header
		client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
			got = r.Header.Clone()
			w.WriteHeader(http.StatusNoContent)
		})

		err := client.RemoveObject(t.Context(), "bucket", "object", RemoveObjectOptions{
			ForceDelete: true,
			Internal: AdvancedRemoveOptions{
				ReplicationDeleteMarker: true, ReplicationMTime: modified,
				ReplicationStatus: ReplicationStatusReplica, ReplicationRequest: true, ReplicationValidityCheck: true,
			},
		})
		if err != nil {
			t.Fatalf("RemoveObject: %v", err)
		}
		assertOpenStorReplicationHeaders(t, got, map[string]string{
			"X-Amz-Replication-Status":              "REPLICA",
			"X-OpenStor-Source-DeleteMarker":        "true",
			"X-OpenStor-Source-Mtime":               modified.Format(time.RFC3339Nano),
			"X-OpenStor-Source-Replication-Request": "true",
			"X-OpenStor-Source-Replication-Check":   "true",
			"x-openstor-force-delete":               "true",
		})
	})
}

func assertOpenStorReplicationHeaders(t *testing.T, got http.Header, want map[string]string) {
	t.Helper()
	if got == nil {
		t.Fatal("no HTTP request recorded")
	}
	for key := range got {
		if strings.Contains(strings.ToLower(key), "minio") {
			t.Errorf("legacy MinIO header %q emitted with values %q", key, got.Values(key))
		}
	}
	for key, value := range want {
		if actual := got.Get(key); actual != value {
			t.Errorf("header %s = %q, want %q", key, actual, value)
		}
	}
}
