package credentials

import "testing"

func TestSignatureTypeRenderingAndParsing(t *testing.T) {
	for _, tc := range []struct {
		kind           SignatureType
		display, input string
		parsed         SignatureType
	}{
		{SignatureDefault, "S3v4", "s3V4", SignatureV4},
		{SignatureV4, "S3v4", "S3V4", SignatureV4},
		{SignatureV4Streaming, "S3v4Streaming", "s3v4STREAMING", SignatureV4Streaming},
		{SignatureV4, "S3v4", "", SignatureV4},
	} {
		t.Run(tc.input, func(t *testing.T) {
			if got := tc.kind.String(); got != tc.display {
				t.Errorf("signature kind = %q, want %q", got, tc.display)
			}
			got, err := parseSignatureType(tc.input)
			if err != nil || got != tc.parsed {
				t.Errorf("parsed signature kind = %d, %v, want %d", got, err, tc.parsed)
			}
		})
	}
	for _, bad := range []string{"S3v2", "anonymous", "unknown"} {
		if _, err := parseSignatureType(bad); err == nil {
			t.Errorf("invalid signature %q accepted", bad)
		}
	}
}
