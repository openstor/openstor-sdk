package openstor

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/openstor/openstor-sdk/v8/pkg/credentials"
)

func TestCompositeChecksumAcceptsOptionalPartCountSuffix(t *testing.T) {
	first := sha256.Sum256([]byte("first part"))
	second := sha256.Sum256([]byte("second part"))
	rawDigests := append(append([]byte(nil), first[:]...), second[:]...)
	want := sha256.Sum256(rawDigests)
	parts := []ObjectPart{
		{PartNumber: 1, ChecksumSHA256: base64.StdEncoding.EncodeToString(first[:]) + "-2"},
		{PartNumber: 2, ChecksumSHA256: base64.StdEncoding.EncodeToString(second[:])},
	}
	got, err := ChecksumSHA256.CompositeChecksum(parts)
	if err != nil || got == nil || got.Encoded() != base64.StdEncoding.EncodeToString(want[:]) {
		t.Fatalf("composite with optional suffix = %v, %v; want %x", got, err, want)
	}

	for _, suffix := range []string{"-1", "-3", "-+2", "- 2", "-not-a-count", "-2-extra"} {
		t.Run("rejects"+suffix, func(t *testing.T) {
			invalid := append([]ObjectPart(nil), parts...)
			invalid[0].ChecksumSHA256 = base64.StdEncoding.EncodeToString(first[:]) + suffix
			if got, err := ChecksumSHA256.CompositeChecksum(invalid); got != nil || err == nil {
				t.Fatalf("composite with suffix %q = %v, %v; want an error", suffix, got, err)
			}
		})
	}
}

func TestApplyAutoChecksumPreservesMetadataAndEmitsPartCount(t *testing.T) {
	content := []byte("first part")
	shaDigest := sha256.Sum256(content)
	compositeDigest := sha256.Sum256(shaDigest[:])
	crcDigest := make([]byte, 4)
	binary.BigEndian.PutUint32(crcDigest, crc32.Checksum(content, crc32.MakeTable(crc32.Castagnoli)))

	for _, tc := range []struct {
		name     string
		kind     ChecksumType
		part     ObjectPart
		want     string
		wantMode ChecksumMode
	}{
		{
			name: "composite SHA256",
			kind: ChecksumSHA256,
			part: ObjectPart{PartNumber: 1, Size: int64(len(content)), ChecksumSHA256: base64.StdEncoding.EncodeToString(shaDigest[:])},
			want: base64.StdEncoding.EncodeToString(compositeDigest[:]) + "-1", wantMode: ChecksumCompositeMode,
		},
		{
			name: "full object CRC32C",
			kind: ChecksumFullObjectCRC32C,
			part: ObjectPart{PartNumber: 1, Size: int64(len(content)), ChecksumCRC32C: base64.StdEncoding.EncodeToString(crcDigest)},
			want: base64.StdEncoding.EncodeToString(crcDigest), wantMode: ChecksumFullObjectMode,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := PutObjectOptions{AutoChecksum: tc.kind, UserMetadata: map[string]string{"existing": "preserved"}}
			applyAutoChecksum(&opts, []ObjectPart{tc.part})
			if got := opts.UserMetadata["existing"]; got != "preserved" {
				t.Errorf("existing metadata = %q, want preserved; all metadata: %#v", got, opts.UserMetadata)
			}
			if got := opts.UserMetadata[tc.kind.Key()]; got != tc.want {
				t.Errorf("automatic checksum = %q, want %q", got, tc.want)
			}
			if got := opts.UserMetadata[amzChecksumMode]; got != tc.wantMode.String() {
				t.Errorf("checksum mode = %q, want %q", got, tc.wantMode)
			}
		})
	}
}

func TestApplyAutoChecksumAddsUploadPartAlgorithmAndType(t *testing.T) {
	const contents = "abcdefghi"
	first := sha256.Sum256([]byte(contents[:5]))
	second := sha256.Sum256([]byte(contents[5:]))
	composite := sha256.Sum256(append(append([]byte(nil), first[:]...), second[:]...))
	wantComposite := base64.StdEncoding.EncodeToString(composite[:]) + "-2"

	for _, readerAt := range []bool{false, true} {
		t.Run(fmt.Sprintf("readerAt=%t", readerAt), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				switch {
				case r.Method == http.MethodPost && query.Has("uploads"):
					writeContractUploadID(w)
				case r.Method == http.MethodPut && query.Get("uploadId") == contractUploadID:
					if _, err := io.Copy(io.Discard, r.Body); err != nil {
						t.Errorf("read part: %v", err)
					}
					if got := r.Header.Get(amzChecksumAlgo); got != ChecksumSHA256.String() {
						t.Errorf("UploadPart checksum algorithm = %q, want SHA256", got)
					}
					if got := r.Header.Get(amzChecksumMode); got != ChecksumCompositeMode.String() {
						t.Errorf("UploadPart checksum type = %q, want COMPOSITE", got)
					}
					var digest [sha256.Size]byte
					switch query.Get("partNumber") {
					case "1":
						digest = first
					case "2":
						digest = second
					default:
						t.Errorf("unexpected part number %q", query.Get("partNumber"))
					}
					w.Header().Set(ChecksumSHA256.Key(), base64.StdEncoding.EncodeToString(digest[:]))
					w.Header().Set("ETag", fmt.Sprintf("%q", "part-"+query.Get("partNumber")))
				case r.Method == http.MethodPost && query.Get("uploadId") == contractUploadID:
					if got := r.Header.Get(ChecksumSHA256.Key()); got != wantComposite {
						t.Errorf("completion checksum = %q, want %q", got, wantComposite)
					}
					if got := r.Header.Get(amzChecksumMode); got != ChecksumCompositeMode.String() {
						t.Errorf("completion checksum type = %q, want COMPOSITE", got)
					}
					fmt.Fprintf(w, "<CompleteMultipartUploadResult><Bucket>%s</Bucket><Key>%s</Key><ETag>\"final\"</ETag></CompleteMultipartUploadResult>", settingsBucket, annotationObject)
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()

			limits := UploadLimits{MinPartSize: 1, MaxPartSize: 10, MaxPartsCount: 3}
			client, err := New(server.Listener.Addr().String(), &Options{
				Creds: credentials.NewStaticV4("test-access", "test-secret", ""), Region: "us-east-1",
				TrailingHeaders: true, UploadLimits: &limits,
			})
			if err != nil {
				t.Fatal(err)
			}
			var reader io.Reader = strings.NewReader(contents)
			if !readerAt {
				reader = io.LimitReader(reader, int64(len(contents)))
			}
			_, err = client.PutObject(t.Context(), settingsBucket, annotationObject, reader, int64(len(contents)), PutObjectOptions{
				PartSize: 5, DisableContentSha256: true, AutoChecksum: ChecksumSHA256,
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestObjectAttributesRejectsPlatformIntOverflow(t *testing.T) {
	maxInt := uint64(^uint(0) >> 1)
	overflow := strconv.FormatUint(maxInt+1, 10)
	for _, document := range []string{
		`<GetObjectAttributesOutput><ObjectSize>` + overflow + `</ObjectSize></GetObjectAttributesOutput>`,
		`<GetObjectAttributesOutput><ObjectParts><Part><Size>` + overflow + `</Size></Part></ObjectParts></GetObjectAttributesOutput>`,
	} {
		var response ObjectAttributesResponse
		if err := xml.Unmarshal([]byte(document), &response); err == nil {
			t.Errorf("attributes accepted platform-int overflow in %s", document)
		}
	}

	valid := strconv.FormatUint(maxInt, 10)
	document := `<GetObjectAttributesOutput><ObjectSize>` + valid + `</ObjectSize><ObjectParts><Part><Size>` + valid + `</Size></Part></ObjectParts></GetObjectAttributesOutput>`
	var response ObjectAttributesResponse
	if err := xml.Unmarshal([]byte(document), &response); err != nil {
		t.Fatalf("attributes rejected platform int maximum: %v", err)
	}
	if uint64(response.ObjectSize) != maxInt || len(response.ObjectParts.Parts) != 1 || uint64(response.ObjectParts.Parts[0].Size) != maxInt {
		t.Fatalf("attributes at platform int maximum decoded incorrectly: %+v", response)
	}
}
