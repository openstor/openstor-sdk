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
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
)

func TestConditionalRemoveObjectsSerializesETags(t *testing.T) {
	objects := []ObjectInfo{{Key: "first", ETag: "etag-one"}, {Key: "second", ETag: "etag-two"}}
	for _, useETag := range []bool{true, false} {
		for _, useIter := range []bool{false, true} {
			name := "channel"
			if useIter {
				name = "iterator"
			}
			if useETag {
				name += "/conditional"
			} else {
				name += "/unconditional"
			}
			t.Run(name, func(t *testing.T) {
				client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost || !r.URL.Query().Has("delete") {
						t.Errorf("remove request = %s %s", r.Method, r.URL)
					}
					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Fatal(err)
					}
					want := "<Delete><Quiet>false</Quiet><Object><Key>first</Key></Object><Object><Key>second</Key></Object></Delete>"
					if useETag {
						want = "<Delete><Quiet>false</Quiet><Object><Key>first</Key><ETag>etag-one</ETag></Object><Object><Key>second</Key><ETag>etag-two</ETag></Object></Delete>"
					}
					if string(body) != want {
						t.Errorf("delete XML = %s, want %s", body, want)
					}
					io.WriteString(w, "<DeleteResult></DeleteResult>")
				})
				opts := RemoveObjectsOptions{UseETag: useETag}
				if useIter {
					results, err := client.RemoveObjectsWithIter(t.Context(), settingsBucket, slices.Values(objects), opts)
					if err != nil {
						t.Fatal(err)
					}
					for result := range results {
						if result.Err != nil {
							t.Fatal(result.Err)
						}
					}
					return
				}
				objectsCh := make(chan ObjectInfo, len(objects))
				for _, object := range objects {
					objectsCh <- object
				}
				close(objectsCh)
				for result := range client.RemoveObjects(t.Context(), settingsBucket, objectsCh, opts) {
					t.Errorf("remove error = %+v", result)
				}
			})
		}
	}
}

func TestConditionalRemoveObjectsPreservesEmptyETag(t *testing.T) {
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		want := "<Delete><Quiet>false</Quiet><Object><Key>empty</Key><ETag></ETag></Object></Delete>"
		if string(body) != want {
			t.Errorf("delete XML = %s, want %s", body, want)
		}
		io.WriteString(w, "<DeleteResult></DeleteResult>")
	})
	objectsCh := make(chan ObjectInfo, 1)
	objectsCh <- ObjectInfo{Key: "empty"}
	close(objectsCh)
	for result := range client.RemoveObjects(t.Context(), settingsBucket, objectsCh, RemoveObjectsOptions{UseETag: true}) {
		t.Errorf("remove error = %+v", result)
	}
}

func TestConditionalRemoveObjectsRejectsXMLUnsafeKeys(t *testing.T) {
	for _, useIter := range []bool{false, true} {
		t.Run(map[bool]string{false: "channel", true: "iterator"}[useIter], func(t *testing.T) {
			var requests atomic.Int32
			client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.WriteHeader(http.StatusNoContent)
			})
			objects := []ObjectInfo{{Key: "bad\x00key", ETag: "required-etag"}}
			opts := RemoveObjectsOptions{UseETag: true}
			var gotErr error
			if useIter {
				results, err := client.RemoveObjectsWithIter(t.Context(), settingsBucket, slices.Values(objects), opts)
				if err != nil {
					t.Fatal(err)
				}
				for result := range results {
					gotErr = result.Err
				}
			} else {
				objectsCh := make(chan ObjectInfo, 1)
				objectsCh <- objects[0]
				close(objectsCh)
				for result := range client.RemoveObjects(t.Context(), settingsBucket, objectsCh, opts) {
					gotErr = result.Err
				}
			}
			if gotErr == nil {
				t.Error("XML-unsafe conditional delete did not return an error")
			}
			if got := requests.Load(); got != 0 {
				t.Errorf("conditional delete fell back to %d unconditional requests", got)
			}
		})
	}
}

func TestConditionalRemoveObjectsRejectsSingleDeleteOnlyEndpoints(t *testing.T) {
	for _, useIter := range []bool{false, true} {
		t.Run(map[bool]string{false: "channel", true: "iterator"}[useIter], func(t *testing.T) {
			var calls []string
			client := newGCSBulkRemoveClient(t, &calls)
			objects := []ObjectInfo{{Key: "present", VersionID: "present-version", ETag: "required-etag"}}
			opts := RemoveObjectsOptions{UseETag: true, GovernanceBypass: true}
			var gotErr error
			if useIter {
				results, err := client.RemoveObjectsWithIter(t.Context(), settingsBucket, slices.Values(objects), opts)
				if err != nil {
					t.Fatal(err)
				}
				for result := range results {
					gotErr = result.Err
				}
			} else {
				objectsCh := make(chan ObjectInfo, 1)
				objectsCh <- objects[0]
				close(objectsCh)
				for result := range client.RemoveObjects(t.Context(), settingsBucket, objectsCh, opts) {
					gotErr = result.Err
				}
			}
			if gotErr == nil {
				t.Error("single-delete-only endpoint did not reject conditional bulk delete")
			}
			if len(calls) != 0 {
				t.Errorf("conditional bulk delete sent unconditional requests: %v", calls)
			}
		})
	}
}

func TestAbortFailedUploadIgnoresCanceledContext(t *testing.T) {
	var aborts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete && r.URL.Query().Get("uploadId") == "upload-1" {
			aborts.Add(1)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	clnt, err := New(srv.Listener.Addr().String(), &Options{Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	clnt.abortFailedUpload(ctx, "bucket", "object", "upload-1")

	if n := aborts.Load(); n != 1 {
		t.Fatalf("expected 1 abort request, got %d", n)
	}
}

func TestConditionalRemoveObjectsRejectsXMLUnsafeETag(t *testing.T) {
	for _, useIter := range []bool{false, true} {
		t.Run(map[bool]string{false: "channel", true: "iterator"}[useIter], func(t *testing.T) {
			var requests atomic.Int32
			client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.WriteHeader(http.StatusNoContent)
			})
			objects := []ObjectInfo{{Key: "safe-key", ETag: "bad\x00etag"}}
			opts := RemoveObjectsOptions{UseETag: true}
			var gotErr error
			if useIter {
				results, err := client.RemoveObjectsWithIter(t.Context(), settingsBucket, slices.Values(objects), opts)
				if err != nil {
					t.Fatal(err)
				}
				for result := range results {
					gotErr = result.Err
				}
			} else {
				objectsCh := make(chan ObjectInfo, 1)
				objectsCh <- objects[0]
				close(objectsCh)
				for result := range client.RemoveObjects(t.Context(), settingsBucket, objectsCh, opts) {
					gotErr = result.Err
				}
			}
			if gotErr == nil {
				t.Error("XML-unsafe conditional ETag did not return an error")
			}
			if got := requests.Load(); got != 0 {
				t.Errorf("XML-unsafe conditional ETag sent %d requests", got)
			}
		})
	}
}
