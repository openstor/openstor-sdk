package sse

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestDefaultEncryptionConfigurationUsesSSES3(t *testing.T) {
	document, err := xml.Marshal(NewConfigurationSSES3())
	if err != nil {
		t.Fatal(err)
	}
	var restored Configuration
	if err := xml.Unmarshal(document, &restored); err != nil {
		t.Fatal(err)
	}
	if len(restored.Rules) != 1 || restored.Rules[0].Apply.SSEAlgorithm != "AES256" {
		t.Errorf("restored configuration = %+v", restored)
	}
	if strings.Contains(string(document), "KMSMasterKeyID") {
		t.Errorf("unexpected key ID serialization: %s", document)
	}
}
