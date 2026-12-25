package openstor

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestListBucketsAggregatesContinuationPages(t *testing.T) {
	var requests atomic.Int32
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		request := requests.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/" {
			t.Errorf("request = %s %s", r.Method, r.URL)
		}
		switch request {
		case 1:
			if r.URL.Query().Has("continuation-token") {
				t.Errorf("initial request unexpectedly has a continuation token: %s", r.URL)
			}
			_, _ = io.WriteString(w, `<ListAllMyBucketsResult><Buckets><Bucket><Name>alpha</Name></Bucket></Buckets><ContinuationToken>opaque+cursor/=</ContinuationToken></ListAllMyBucketsResult>`)
		case 2:
			if got := r.URL.Query().Get("continuation-token"); got != "opaque+cursor/=" {
				t.Errorf("second continuation token = %q", got)
			}
			_, _ = io.WriteString(w, `<ListAllMyBucketsResult><Buckets><Bucket><Name>beta</Name></Bucket></Buckets><ContinuationToken>next?&amp;=</ContinuationToken></ListAllMyBucketsResult>`)
		case 3:
			if got := r.URL.Query().Get("continuation-token"); got != "next?&=" {
				t.Errorf("third continuation token = %q", got)
			}
			_, _ = io.WriteString(w, `<ListAllMyBucketsResult><Buckets><Bucket><Name>gamma</Name></Bucket></Buckets></ListAllMyBucketsResult>`)
		default:
			t.Errorf("unexpected terminal request %d", request)
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	buckets, err := client.ListBuckets(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, bucket := range buckets {
		names = append(names, bucket.Name)
	}
	if want := []string{"alpha", "beta", "gamma"}; !slices.Equal(names, want) || requests.Load() != 3 {
		t.Fatalf("bucket names = %v, requests = %d; want %v over three requests", names, requests.Load(), want)
	}
}

func TestListBucketsStopsOnExactFullTerminalPage(t *testing.T) {
	var requests atomic.Int32
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		request := requests.Add(1)
		switch request {
		case 1:
			_, _ = io.WriteString(w, `<ListAllMyBucketsResult><MaxBuckets>2</MaxBuckets><Buckets><Bucket><Name>alpha</Name></Bucket><Bucket><Name>beta</Name></Bucket></Buckets><ContinuationToken>last-page</ContinuationToken></ListAllMyBucketsResult>`)
		case 2:
			if got := r.URL.Query().Get("continuation-token"); got != "last-page" {
				t.Errorf("continuation token = %q", got)
			}
			// The final page is exactly full but has no continuation token.
			_, _ = io.WriteString(w, `<ListAllMyBucketsResult><MaxBuckets>2</MaxBuckets><Buckets><Bucket><Name>gamma</Name></Bucket><Bucket><Name>delta</Name></Bucket></Buckets></ListAllMyBucketsResult>`)
		default:
			t.Errorf("exact-full terminal page caused request %d", request)
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	buckets, err := client.ListBuckets(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(buckets) != 4 || requests.Load() != 2 {
		t.Fatalf("buckets = %+v, requests = %d; want four buckets and two requests", buckets, requests.Load())
	}
}

func TestListBucketsRejectsRepeatedContinuationToken(t *testing.T) {
	var requests atomic.Int32
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		request := requests.Add(1)
		switch request {
		case 1:
			_, _ = io.WriteString(w, `<ListAllMyBucketsResult><Buckets><Bucket><Name>alpha</Name></Bucket></Buckets><ContinuationToken>repeated</ContinuationToken></ListAllMyBucketsResult>`)
		case 2:
			if got := r.URL.Query().Get("continuation-token"); got != "repeated" {
				t.Errorf("continuation token = %q", got)
			}
			_, _ = io.WriteString(w, `<ListAllMyBucketsResult><Buckets><Bucket><Name>beta</Name></Bucket></Buckets><ContinuationToken>repeated</ContinuationToken></ListAllMyBucketsResult>`)
		default:
			t.Errorf("repeated continuation token caused request %d", request)
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	_, err := client.ListBuckets(t.Context())
	if err == nil || !strings.Contains(err.Error(), "repeated without progress") {
		t.Fatalf("ListBuckets error = %v, want explicit repeated-token failure", err)
	}
	if requests.Load() != 2 {
		t.Fatalf("requests = %d, want termination after the repeated token on request two", requests.Load())
	}
}

func TestListBucketsSinglePageKeepsSingleGET(t *testing.T) {
	var requests atomic.Int32
	client := newTestStatClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/" || r.URL.RawQuery != "" {
			t.Errorf("one-page request = %s %s", r.Method, r.URL)
		}
		_, _ = io.WriteString(w, `<ListAllMyBucketsResult><Buckets><Bucket><Name>alpha</Name></Bucket></Buckets></ListAllMyBucketsResult>`)
	})

	buckets, err := client.ListBuckets(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(buckets) != 1 || buckets[0].Name != "alpha" || requests.Load() != 1 {
		t.Fatalf("buckets = %+v, requests = %d; want one bucket from one GET", buckets, requests.Load())
	}
}
