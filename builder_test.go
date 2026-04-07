package soap

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func TestNewBuilder(t *testing.T) {
	b := NewBuilder(Habilitacion)
	if b.environment != Habilitacion {
		t.Errorf("expected Habilitacion, got %s", b.environment)
	}

	b = NewBuilder(Produccion)
	if b.environment != Produccion {
		t.Errorf("expected Produccion, got %s", b.environment)
	}
}

func TestBuildEnvelope(t *testing.T) {
	builder := NewBuilder(Habilitacion)
	body := BodyGetStatus("test-track-id")

	envelope, err := builder.Build(GetStatus, body)
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	// Check that envelope has all required fields
	if envelope.XML == nil || len(envelope.XML) == 0 {
		t.Error("envelope XML is empty")
	}

	if envelope.BodyID == "" {
		t.Error("envelope BodyID is empty")
	}

	if envelope.ToID == "" {
		t.Error("envelope ToID is empty")
	}

	if envelope.EndpointURL != EndpointHabilitacion {
		t.Errorf("expected endpoint %s, got %s", EndpointHabilitacion, envelope.EndpointURL)
	}

	expectedAction := "http://wcf.dian.colombia/IWcfDianCustomerServices/GetStatus"
	if envelope.SOAPAction != expectedAction {
		t.Errorf("expected SOAPAction %s, got %s", expectedAction, envelope.SOAPAction)
	}

	if !strings.HasPrefix(envelope.MessageID, "urn:uuid:") {
		t.Errorf("MessageID should start with urn:uuid:, got %s", envelope.MessageID)
	}
}

func TestBuildEnvelopeContainsRequiredElements(t *testing.T) {
	builder := NewBuilder(Habilitacion)
	body := BodyGetStatus("test-track-id")

	envelope, err := builder.Build(GetStatus, body)
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	xml := string(envelope.XML)

	// Check namespaces at root
	requiredNamespaces := []string{
		`xmlns:soap="http://www.w3.org/2003/05/soap-envelope"`,
		`xmlns:wcf="http://wcf.dian.colombia"`,
		`xmlns:wsa="http://www.w3.org/2005/08/addressing"`,
		`xmlns:wsu="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd"`,
	}

	for _, ns := range requiredNamespaces {
		if !strings.Contains(xml, ns) {
			t.Errorf("envelope missing namespace: %s", ns)
		}
	}

	// Check WS-Addressing headers
	wsaElements := []string{
		"<wsa:Action",
		"soap:mustUnderstand=\"1\"",
		"<wsa:To",
		"<wsa:MessageID>",
		"<wsa:ReplyTo>",
		"<wsa:Address>http://www.w3.org/2005/08/addressing/anonymous</wsa:Address>",
	}

	for _, elem := range wsaElements {
		if !strings.Contains(xml, elem) {
			t.Errorf("envelope missing WS-Addressing element: %s", elem)
		}
	}

	// Check Body with wsu:Id
	if !strings.Contains(xml, `<soap:Body wsu:Id="`) {
		t.Error("envelope Body missing wsu:Id attribute")
	}

	// Check To with wsu:Id
	if !strings.Contains(xml, `<wsa:To soap:mustUnderstand="1" wsu:Id="`) {
		t.Error("envelope To missing wsu:Id attribute")
	}

	// Check the body content is included
	if !strings.Contains(xml, "test-track-id") {
		t.Error("envelope missing body content")
	}
}

func TestBuildEnvelopeEndpoints(t *testing.T) {
	tests := []struct {
		env      Environment
		expected string
	}{
		{Habilitacion, EndpointHabilitacion},
		{Produccion, EndpointProduccion},
	}

	for _, tt := range tests {
		t.Run(string(tt.env), func(t *testing.T) {
			builder := NewBuilder(tt.env)
			envelope, err := builder.Build(GetStatus, BodyGetStatus("123"))
			if err != nil {
				t.Fatalf("Build failed: %v", err)
			}

			if envelope.EndpointURL != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, envelope.EndpointURL)
			}

			// Also check that the endpoint appears in the XML
			if !strings.Contains(string(envelope.XML), tt.expected) {
				t.Error("endpoint URL not found in envelope XML")
			}
		})
	}
}

func TestBuildEnvelopeSOAPActions(t *testing.T) {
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

	builder := NewBuilder(Habilitacion)

	for _, tt := range tests {
		t.Run(string(tt.method), func(t *testing.T) {
			envelope, err := builder.Build(tt.method, []byte("<test/>"))
			if err != nil {
				t.Fatalf("Build failed: %v", err)
			}

			if envelope.SOAPAction != tt.expectedAction {
				t.Errorf("expected %s, got %s", tt.expectedAction, envelope.SOAPAction)
			}

			// Check that action appears in the XML header
			if !strings.Contains(string(envelope.XML), tt.expectedAction) {
				t.Error("SOAPAction not found in envelope XML")
			}
		})
	}
}

func TestBodySendBillSync(t *testing.T) {
	fileName := "900123456-01-SETP990000001.zip"
	content := []byte("fake zip content")

	body := BodySendBillSync(fileName, content)

	bodyStr := string(body)

	// Check method name
	if !strings.Contains(bodyStr, "<wcf:SendBillSync>") {
		t.Error("body missing SendBillSync element")
	}

	// Check file name
	if !strings.Contains(bodyStr, "<wcf:fileName>"+fileName+"</wcf:fileName>") {
		t.Error("body missing fileName element")
	}

	// Check content is base64 encoded
	expectedB64 := base64.StdEncoding.EncodeToString(content)
	if !strings.Contains(bodyStr, "<wcf:contentFile>"+expectedB64+"</wcf:contentFile>") {
		t.Error("body missing or incorrect contentFile element")
	}
}

func TestBodySendTestSetAsync(t *testing.T) {
	fileName := "test.zip"
	content := []byte("test content")
	testSetID := "test-set-123"

	body := BodySendTestSetAsync(fileName, content, testSetID)
	bodyStr := string(body)

	if !strings.Contains(bodyStr, "<wcf:SendTestSetAsync>") {
		t.Error("body missing SendTestSetAsync element")
	}

	if !strings.Contains(bodyStr, "<wcf:testSetId>"+testSetID+"</wcf:testSetId>") {
		t.Error("body missing testSetId element")
	}
}

func TestBodyGetStatus(t *testing.T) {
	trackID := "abc123def456"
	body := BodyGetStatus(trackID)

	if !bytes.Contains(body, []byte("<wcf:GetStatus>")) {
		t.Error("body missing GetStatus element")
	}

	if !bytes.Contains(body, []byte("<wcf:trackId>"+trackID+"</wcf:trackId>")) {
		t.Error("body missing trackId element")
	}
}

func TestBodyGetNumberingRange(t *testing.T) {
	accountCode := "900123456"
	accountCodeT := "900123456"
	softwareCode := "abc123def456"

	body := BodyGetNumberingRange(accountCode, accountCodeT, softwareCode)
	bodyStr := string(body)

	if !strings.Contains(bodyStr, "<wcf:GetNumberingRange>") {
		t.Error("body missing GetNumberingRange element")
	}

	if !strings.Contains(bodyStr, "<wcf:accountCode>"+accountCode+"</wcf:accountCode>") {
		t.Error("body missing accountCode element")
	}

	if !strings.Contains(bodyStr, "<wcf:accountCodeT>"+accountCodeT+"</wcf:accountCodeT>") {
		t.Error("body missing accountCodeT element")
	}

	if !strings.Contains(bodyStr, "<wcf:softwareCode>"+softwareCode+"</wcf:softwareCode>") {
		t.Error("body missing softwareCode element")
	}
}

func TestUniqueIDs(t *testing.T) {
	builder := NewBuilder(Habilitacion)

	// Build multiple envelopes and ensure IDs are unique
	ids := make(map[string]bool)

	for i := 0; i < 100; i++ {
		envelope, _ := builder.Build(GetStatus, BodyGetStatus("test"))

		// Check BodyID uniqueness
		if ids[envelope.BodyID] {
			t.Errorf("duplicate BodyID: %s", envelope.BodyID)
		}
		ids[envelope.BodyID] = true

		// Check ToID uniqueness
		if ids[envelope.ToID] {
			t.Errorf("duplicate ToID: %s", envelope.ToID)
		}
		ids[envelope.ToID] = true

		// Check MessageID uniqueness
		if ids[envelope.MessageID] {
			t.Errorf("duplicate MessageID: %s", envelope.MessageID)
		}
		ids[envelope.MessageID] = true
	}
}

func TestEnvelopeXMLIsValidStructure(t *testing.T) {
	builder := NewBuilder(Habilitacion)
	envelope, _ := builder.Build(SendBillSync, BodySendBillSync("test.zip", []byte("content")))

	xml := string(envelope.XML)

	// Check basic structure
	if !strings.HasPrefix(xml, `<?xml version="1.0" encoding="UTF-8"?>`) {
		t.Error("envelope missing XML declaration")
	}

	if !strings.Contains(xml, "<soap:Envelope") {
		t.Error("envelope missing soap:Envelope")
	}

	if !strings.Contains(xml, "<soap:Header>") {
		t.Error("envelope missing soap:Header")
	}

	if !strings.Contains(xml, "</soap:Header>") {
		t.Error("envelope missing closing soap:Header")
	}

	if !strings.Contains(xml, "<soap:Body") {
		t.Error("envelope missing soap:Body")
	}

	if !strings.Contains(xml, "</soap:Body>") {
		t.Error("envelope missing closing soap:Body")
	}

	if !strings.HasSuffix(strings.TrimSpace(xml), "</soap:Envelope>") {
		t.Error("envelope missing closing soap:Envelope")
	}
}

func TestConstants(t *testing.T) {
	// Verify endpoint URLs
	if EndpointHabilitacion != "https://vpfe-hab.dian.gov.co/WcfDianCustomerServices.svc" {
		t.Error("EndpointHabilitacion has wrong value")
	}

	if EndpointProduccion != "https://vpfe.dian.gov.co/WcfDianCustomerServices.svc" {
		t.Error("EndpointProduccion has wrong value")
	}

	// Verify namespaces
	if NSSoap != "http://www.w3.org/2003/05/soap-envelope" {
		t.Error("NSSoap has wrong value")
	}

	if NSWCF != "http://wcf.dian.colombia" {
		t.Error("NSWCF has wrong value")
	}

	if NSWSA != "http://www.w3.org/2005/08/addressing" {
		t.Error("NSWSA has wrong value")
	}
}
