package soap

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"strings"
	"testing"
)

// TestSOAPEnvelopeIsValidXML verifies the envelope is valid parseable XML.
func TestSOAPEnvelopeIsValidXML(t *testing.T) {
	builder := NewBuilder(Habilitacion)
	body := BodyGetStatus("test-track-id")

	envelope, err := builder.Build(GetStatus, body)
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// Try to parse as XML
	decoder := xml.NewDecoder(bytes.NewReader(envelope.XML))
	for {
		_, err := decoder.Token()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			t.Fatalf("Invalid XML: %v", err)
		}
	}
}

// TestNamespacesAtRoot verifies all namespaces are declared at the root element.
// This is CRITICAL for WS-Security signing - namespaces in the digest must match.
func TestNamespacesAtRoot(t *testing.T) {
	builder := NewBuilder(Habilitacion)
	envelope, _ := builder.Build(GetStatus, BodyGetStatus("test"))

	xml := string(envelope.XML)

	// Find the soap:Envelope opening tag
	envelopeStart := strings.Index(xml, "<soap:Envelope")
	if envelopeStart < 0 {
		t.Fatal("soap:Envelope not found")
	}

	envelopeTagEnd := strings.Index(xml[envelopeStart:], ">")
	envelopeTag := xml[envelopeStart : envelopeStart+envelopeTagEnd+1]

	// All these namespaces MUST be in the root element
	requiredNamespaces := []struct {
		prefix string
		uri    string
	}{
		{"xmlns:soap", NSSoap},
		{"xmlns:wcf", NSWCF},
		{"xmlns:wsa", NSWSA},
		{"xmlns:wsu", NSWSU},
	}

	for _, ns := range requiredNamespaces {
		expected := ns.prefix + `="` + ns.uri + `"`
		if !strings.Contains(envelopeTag, expected) {
			t.Errorf("Namespace %s not found in root element.\nExpected: %s\nRoot tag: %s", ns.prefix, expected, envelopeTag)
		}
	}

	// Verify namespaces are NOT scattered in child elements
	// (they should only appear once, at the root)
	bodyStart := strings.Index(xml, "<soap:Body")
	afterRoot := xml[envelopeStart+envelopeTagEnd:]

	for _, ns := range requiredNamespaces {
		nsDecl := ns.prefix + `="`
		// Should not appear again after the root tag
		if strings.Contains(afterRoot[:strings.Index(afterRoot, "<soap:Body")], nsDecl) {
			t.Errorf("Namespace %s incorrectly declared in Header instead of root", ns.prefix)
		}
		_ = bodyStart // used for clarity
	}
}

// TestWSAddressingHeaders verifies all required WS-Addressing headers are present.
func TestWSAddressingHeaders(t *testing.T) {
	builder := NewBuilder(Habilitacion)
	envelope, _ := builder.Build(SendBillSync, BodySendBillSync("test.zip", []byte("content")))

	xml := string(envelope.XML)

	// Required WS-Addressing elements
	tests := []struct {
		name     string
		contains string
	}{
		{"wsa:Action", "<wsa:Action"},
		{"wsa:To", "<wsa:To"},
		{"wsa:MessageID", "<wsa:MessageID>"},
		{"wsa:ReplyTo", "<wsa:ReplyTo>"},
		{"wsa:Address (anonymous)", "http://www.w3.org/2005/08/addressing/anonymous"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(xml, tt.contains) {
				t.Errorf("Missing required WS-Addressing element: %s", tt.name)
			}
		})
	}
}

// TestMustUnderstandAttributes verifies soap:mustUnderstand="1" is set correctly.
// WCF requires this on Action and To headers.
func TestMustUnderstandAttributes(t *testing.T) {
	builder := NewBuilder(Habilitacion)
	envelope, _ := builder.Build(GetStatus, BodyGetStatus("test"))

	xml := string(envelope.XML)

	// wsa:Action MUST have mustUnderstand="1"
	if !strings.Contains(xml, `<wsa:Action soap:mustUnderstand="1">`) {
		t.Error("wsa:Action missing soap:mustUnderstand=\"1\"")
	}

	// wsa:To MUST have mustUnderstand="1"
	if !strings.Contains(xml, `<wsa:To soap:mustUnderstand="1"`) {
		t.Error("wsa:To missing soap:mustUnderstand=\"1\"")
	}
}

// TestWsuIdAttributes verifies wsu:Id attributes are present for WS-Security signing.
func TestWsuIdAttributes(t *testing.T) {
	builder := NewBuilder(Habilitacion)
	envelope, _ := builder.Build(GetStatus, BodyGetStatus("test"))

	xml := string(envelope.XML)

	// soap:Body MUST have wsu:Id for signing
	if !strings.Contains(xml, `<soap:Body wsu:Id="`) {
		t.Error("soap:Body missing wsu:Id attribute")
	}

	// wsa:To MUST have wsu:Id for signing
	if !strings.Contains(xml, `wsu:Id="`) {
		t.Error("wsa:To missing wsu:Id attribute")
	}

	// Verify the returned IDs match what's in the XML
	if !strings.Contains(xml, envelope.BodyID) {
		t.Errorf("BodyID %s not found in XML", envelope.BodyID)
	}

	if !strings.Contains(xml, envelope.ToID) {
		t.Errorf("ToID %s not found in XML", envelope.ToID)
	}

	if !strings.Contains(xml, envelope.MessageID) {
		t.Errorf("MessageID %s not found in XML", envelope.MessageID)
	}
}

// TestSOAPActionCorrectness verifies SOAPAction values match DIAN specification.
func TestSOAPActionCorrectness(t *testing.T) {
	builder := NewBuilder(Habilitacion)

	tests := []struct {
		method         Method
		expectedAction string
	}{
		{SendBillSync, "http://wcf.dian.colombia/IWcfDianCustomerServices/SendBillSync"},
		{SendBillAsync, "http://wcf.dian.colombia/IWcfDianCustomerServices/SendBillAsync"},
		{GetStatus, "http://wcf.dian.colombia/IWcfDianCustomerServices/GetStatus"},
		{GetStatusZip, "http://wcf.dian.colombia/IWcfDianCustomerServices/GetStatusZip"},
		{GetNumberingRange, "http://wcf.dian.colombia/IWcfDianCustomerServices/GetNumberingRange"},
		{SendTestSetAsync, "http://wcf.dian.colombia/IWcfDianCustomerServices/SendTestSetAsync"},
	}

	for _, tt := range tests {
		t.Run(string(tt.method), func(t *testing.T) {
			envelope, _ := builder.Build(tt.method, []byte("<test/>"))

			// Check returned SOAPAction
			if envelope.SOAPAction != tt.expectedAction {
				t.Errorf("SOAPAction mismatch.\nExpected: %s\nGot: %s", tt.expectedAction, envelope.SOAPAction)
			}

			// Check SOAPAction in XML matches
			if !strings.Contains(string(envelope.XML), tt.expectedAction) {
				t.Error("SOAPAction not found in XML wsa:Action header")
			}
		})
	}
}

// TestEndpointURLCorrectness verifies endpoint URLs for each environment.
func TestEndpointURLCorrectness(t *testing.T) {
	tests := []struct {
		env         Environment
		expectedURL string
	}{
		{Habilitacion, "https://vpfe-hab.dian.gov.co/WcfDianCustomerServices.svc"},
		{Produccion, "https://vpfe.dian.gov.co/WcfDianCustomerServices.svc"},
	}

	for _, tt := range tests {
		t.Run(string(tt.env), func(t *testing.T) {
			builder := NewBuilder(tt.env)
			envelope, _ := builder.Build(GetStatus, BodyGetStatus("test"))

			// Check returned URL
			if envelope.EndpointURL != tt.expectedURL {
				t.Errorf("EndpointURL mismatch.\nExpected: %s\nGot: %s", tt.expectedURL, envelope.EndpointURL)
			}

			// Check URL in XML wsa:To
			if !strings.Contains(string(envelope.XML), tt.expectedURL) {
				t.Error("Endpoint URL not found in XML wsa:To header")
			}
		})
	}
}

// TestBase64EncodingCorrectness verifies content is correctly base64 encoded.
func TestBase64EncodingCorrectness(t *testing.T) {
	originalContent := []byte("This is test ZIP content with special chars: <>&\"'")
	fileName := "test-file.zip"

	body := BodySendBillSync(fileName, originalContent)
	bodyStr := string(body)

	// Extract base64 content from body
	startTag := "<wcf:contentFile>"
	endTag := "</wcf:contentFile>"

	startIdx := strings.Index(bodyStr, startTag)
	if startIdx < 0 {
		t.Fatal("contentFile start tag not found")
	}
	startIdx += len(startTag)

	endIdx := strings.Index(bodyStr, endTag)
	if endIdx < 0 {
		t.Fatal("contentFile end tag not found")
	}

	b64Content := bodyStr[startIdx:endIdx]

	// Decode and verify
	decoded, err := base64.StdEncoding.DecodeString(b64Content)
	if err != nil {
		t.Fatalf("Failed to decode base64: %v", err)
	}

	if !bytes.Equal(decoded, originalContent) {
		t.Errorf("Decoded content doesn't match original.\nOriginal: %s\nDecoded: %s", originalContent, decoded)
	}
}

// TestBodyStructureCorrectness verifies body XML structure for each method.
func TestBodyStructureCorrectness(t *testing.T) {
	t.Run("SendBillSync", func(t *testing.T) {
		body := BodySendBillSync("invoice.zip", []byte("content"))
		bodyStr := string(body)

		required := []string{
			"<wcf:SendBillSync>",
			"<wcf:fileName>invoice.zip</wcf:fileName>",
			"<wcf:contentFile>",
			"</wcf:contentFile>",
			"</wcf:SendBillSync>",
		}

		for _, r := range required {
			if !strings.Contains(bodyStr, r) {
				t.Errorf("Missing required element: %s", r)
			}
		}
	})

	t.Run("GetStatus", func(t *testing.T) {
		body := BodyGetStatus("track-123")
		bodyStr := string(body)

		required := []string{
			"<wcf:GetStatus>",
			"<wcf:trackId>track-123</wcf:trackId>",
			"</wcf:GetStatus>",
		}

		for _, r := range required {
			if !strings.Contains(bodyStr, r) {
				t.Errorf("Missing required element: %s", r)
			}
		}
	})

	t.Run("GetNumberingRange", func(t *testing.T) {
		body := BodyGetNumberingRange("900123456", "900123456", "abc123")
		bodyStr := string(body)

		required := []string{
			"<wcf:GetNumberingRange>",
			"<wcf:accountCode>900123456</wcf:accountCode>",
			"<wcf:accountCodeT>900123456</wcf:accountCodeT>",
			"<wcf:softwareCode>abc123</wcf:softwareCode>",
			"</wcf:GetNumberingRange>",
		}

		for _, r := range required {
			if !strings.Contains(bodyStr, r) {
				t.Errorf("Missing required element: %s", r)
			}
		}
	})

	t.Run("SendTestSetAsync", func(t *testing.T) {
		body := BodySendTestSetAsync("test.zip", []byte("content"), "testset-456")
		bodyStr := string(body)

		required := []string{
			"<wcf:SendTestSetAsync>",
			"<wcf:fileName>test.zip</wcf:fileName>",
			"<wcf:contentFile>",
			"<wcf:testSetId>testset-456</wcf:testSetId>",
			"</wcf:SendTestSetAsync>",
		}

		for _, r := range required {
			if !strings.Contains(bodyStr, r) {
				t.Errorf("Missing required element: %s", r)
			}
		}
	})
}

// TestUUIDFormatCorrectness verifies UUID format in IDs.
func TestUUIDFormatCorrectness(t *testing.T) {
	builder := NewBuilder(Habilitacion)
	envelope, _ := builder.Build(GetStatus, BodyGetStatus("test"))

	// UUID format: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx (36 chars)
	uuidLen := 36

	// MessageID format: urn:uuid:xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	if !strings.HasPrefix(envelope.MessageID, "urn:uuid:") {
		t.Errorf("MessageID should start with 'urn:uuid:', got: %s", envelope.MessageID)
	}
	uuidPart := strings.TrimPrefix(envelope.MessageID, "urn:uuid:")
	if len(uuidPart) != uuidLen {
		t.Errorf("UUID in MessageID has wrong length: %d", len(uuidPart))
	}

	// BodyID format: id-body-xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	if !strings.HasPrefix(envelope.BodyID, "id-body-") {
		t.Errorf("BodyID should start with 'id-body-', got: %s", envelope.BodyID)
	}
	uuidPart = strings.TrimPrefix(envelope.BodyID, "id-body-")
	if len(uuidPart) != uuidLen {
		t.Errorf("UUID in BodyID has wrong length: %d", len(uuidPart))
	}

	// ToID format: id-to-xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	if !strings.HasPrefix(envelope.ToID, "id-to-") {
		t.Errorf("ToID should start with 'id-to-', got: %s", envelope.ToID)
	}
	uuidPart = strings.TrimPrefix(envelope.ToID, "id-to-")
	if len(uuidPart) != uuidLen {
		t.Errorf("UUID in ToID has wrong length: %d", len(uuidPart))
	}
}

// TestFullEnvelopeIntegration tests a complete realistic envelope.
func TestFullEnvelopeIntegration(t *testing.T) {
	builder := NewBuilder(Habilitacion)

	// Simulate a real DIAN invoice ZIP
	invoiceXML := []byte(`<?xml version="1.0"?><Invoice><ID>SETP990000001</ID></Invoice>`)
	zipContent := invoiceXML // In reality this would be actual ZIP bytes

	body := BodySendBillSync("900123456-01-SETP990000001.zip", zipContent)
	envelope, err := builder.Build(SendBillSync, body)

	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// Comprehensive validation
	xml := string(envelope.XML)

	// 1. Valid XML structure
	if !strings.HasPrefix(xml, `<?xml version="1.0" encoding="UTF-8"?>`) {
		t.Error("Missing or incorrect XML declaration")
	}

	// 2. SOAP 1.2 envelope
	if !strings.Contains(xml, `xmlns:soap="http://www.w3.org/2003/05/soap-envelope"`) {
		t.Error("Not using SOAP 1.2 namespace")
	}

	// 3. Complete structure
	structure := []string{
		"<soap:Envelope",
		"<soap:Header>",
		"<wsa:Action",
		"<wsa:To",
		"<wsa:MessageID>",
		"<wsa:ReplyTo>",
		"</soap:Header>",
		"<soap:Body",
		"<wcf:SendBillSync>",
		"<wcf:fileName>",
		"<wcf:contentFile>",
		"</wcf:SendBillSync>",
		"</soap:Body>",
		"</soap:Envelope>",
	}

	for _, s := range structure {
		if !strings.Contains(xml, s) {
			t.Errorf("Missing structure element: %s", s)
		}
	}

	// 4. Correct order (Header before Body)
	headerIdx := strings.Index(xml, "<soap:Header>")
	bodyIdx := strings.Index(xml, "<soap:Body")
	if headerIdx > bodyIdx {
		t.Error("soap:Header should come before soap:Body")
	}

	// 5. File name preserved
	if !strings.Contains(xml, "900123456-01-SETP990000001.zip") {
		t.Error("File name not preserved in envelope")
	}

	// 6. Endpoint URL correct
	if envelope.EndpointURL != EndpointHabilitacion {
		t.Errorf("Wrong endpoint URL: %s", envelope.EndpointURL)
	}

	// 7. SOAPAction correct
	expectedAction := "http://wcf.dian.colombia/IWcfDianCustomerServices/SendBillSync"
	if envelope.SOAPAction != expectedAction {
		t.Errorf("Wrong SOAPAction: %s", envelope.SOAPAction)
	}

	t.Logf("Full envelope size: %d bytes", len(envelope.XML))
	t.Logf("MessageID: %s", envelope.MessageID)
	t.Logf("BodyID: %s", envelope.BodyID)
	t.Logf("ToID: %s", envelope.ToID)
}

// TestBuildToProducesSameResult verifies BuildTo produces same XML as Build.
func TestBuildToProducesSameResult(t *testing.T) {
	builder := NewBuilder(Habilitacion)
	body := BodyGetStatus("test-track")

	// Build with regular method
	envelope1, _ := builder.Build(GetStatus, body)

	// Build with BuildTo
	buf := &bytes.Buffer{}
	bodyID, toID, msgID, action := builder.BuildTo(buf, GetStatus, body)

	// Same structure (can't compare exact bytes due to different UUIDs)
	xml1 := string(envelope1.XML)
	xml2 := buf.String()

	// Both should have same structure
	if !strings.Contains(xml2, "<soap:Envelope") {
		t.Error("BuildTo missing soap:Envelope")
	}
	if !strings.Contains(xml2, "<wsa:Action") {
		t.Error("BuildTo missing wsa:Action")
	}
	if !strings.Contains(xml2, bodyID) {
		t.Error("BuildTo bodyID not in XML")
	}
	if !strings.Contains(xml2, toID) {
		t.Error("BuildTo toID not in XML")
	}
	if !strings.Contains(xml2, msgID) {
		t.Error("BuildTo msgID not in XML")
	}

	// Same action
	if action != envelope1.SOAPAction {
		t.Errorf("Different SOAPAction: %s vs %s", action, envelope1.SOAPAction)
	}

	// Similar length (within 10 bytes due to UUID variations)
	lenDiff := len(xml1) - len(xml2)
	if lenDiff < -10 || lenDiff > 10 {
		t.Errorf("Significant length difference: %d vs %d", len(xml1), len(xml2))
	}
}

// TestConcurrentBuildSafety verifies thread safety with concurrent builds.
func TestConcurrentBuildSafety(t *testing.T) {
	builder := NewBuilder(Habilitacion)
	body := BodyGetStatus("concurrent-test")

	const goroutines = 100
	const iterations = 100

	errors := make(chan error, goroutines*iterations)
	done := make(chan bool, goroutines)

	for g := 0; g < goroutines; g++ {
		go func() {
			for i := 0; i < iterations; i++ {
				envelope, err := builder.Build(GetStatus, body)
				if err != nil {
					errors <- err
					continue
				}

				// Validate each envelope
				xml := string(envelope.XML)
				if !strings.Contains(xml, "<soap:Envelope") {
					errors <- err
				}
				if !strings.Contains(xml, envelope.BodyID) {
					errors <- err
				}
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for g := 0; g < goroutines; g++ {
		<-done
	}

	close(errors)
	errCount := 0
	for err := range errors {
		if err != nil {
			errCount++
		}
	}

	if errCount > 0 {
		t.Errorf("Concurrent build had %d errors", errCount)
	}
}
