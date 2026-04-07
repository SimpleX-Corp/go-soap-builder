package soap

import (
	"bytes"
	"encoding/base64"
	"sync"
)

// Method identifies a DIAN web service operation.
type Method string

// Available DIAN web service methods.
const (
	SendBillSync            Method = "SendBillSync"
	SendBillAsync           Method = "SendBillAsync"
	SendBillAttachmentAsync Method = "SendBillAttachmentAsync"
	SendTestSetAsync        Method = "SendTestSetAsync"
	GetStatus               Method = "GetStatus"
	GetStatusZip            Method = "GetStatusZip"
	GetStatusEvent          Method = "GetStatusEvent"
	GetNumberingRange       Method = "GetNumberingRange"
	GetXmlByDocumentKey     Method = "GetXmlByDocumentKey"
)

// Environment selects the DIAN endpoint.
type Environment string

// Available environments.
const (
	Habilitacion Environment = "habilitacion"
	Produccion   Environment = "produccion"
)

// Endpoint URLs for each environment.
const (
	EndpointHabilitacion = "https://vpfe-hab.dian.gov.co/WcfDianCustomerServices.svc"
	EndpointProduccion   = "https://vpfe.dian.gov.co/WcfDianCustomerServices.svc"
)

// XML Namespaces used in SOAP envelopes.
const (
	NSSoap = "http://www.w3.org/2003/05/soap-envelope"
	NSWCF  = "http://wcf.dian.colombia"
	NSWSA  = "http://www.w3.org/2005/08/addressing"
	NSWSU  = "http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd"
)

// Pre-computed SOAPAction strings (avoids runtime concatenation).
var soapActions = map[Method]string{
	SendBillSync:            "http://wcf.dian.colombia/IWcfDianCustomerServices/SendBillSync",
	SendBillAsync:           "http://wcf.dian.colombia/IWcfDianCustomerServices/SendBillAsync",
	SendBillAttachmentAsync: "http://wcf.dian.colombia/IWcfDianCustomerServices/SendBillAttachmentAsync",
	SendTestSetAsync:        "http://wcf.dian.colombia/IWcfDianCustomerServices/SendTestSetAsync",
	GetStatus:               "http://wcf.dian.colombia/IWcfDianCustomerServices/GetStatus",
	GetStatusZip:            "http://wcf.dian.colombia/IWcfDianCustomerServices/GetStatusZip",
	GetStatusEvent:          "http://wcf.dian.colombia/IWcfDianCustomerServices/GetStatusEvent",
	GetNumberingRange:       "http://wcf.dian.colombia/IWcfDianCustomerServices/GetNumberingRange",
	GetXmlByDocumentKey:     "http://wcf.dian.colombia/IWcfDianCustomerServices/GetXmlByDocumentKey",
}

// Precomputed envelope parts (constant strings as bytes).
var (
	envelopeStart = []byte(`<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="` + NSSoap + `" xmlns:wcf="` + NSWCF + `" xmlns:wsa="` + NSWSA + `" xmlns:wsu="` + NSWSU + `">
  <soap:Header>
    <wsa:Action soap:mustUnderstand="1">`)
	actionEnd = []byte(`</wsa:Action>
    <wsa:To soap:mustUnderstand="1" wsu:Id="`)
	toMiddle = []byte(`">`)
	toEnd    = []byte(`</wsa:To>
    <wsa:MessageID>`)
	messageEnd = []byte(`</wsa:MessageID>
    <wsa:ReplyTo>
      <wsa:Address>http://www.w3.org/2005/08/addressing/anonymous</wsa:Address>
    </wsa:ReplyTo>
  </soap:Header>
  <soap:Body wsu:Id="`)
	bodyStart = []byte(`">
`)
	bodyEnd = []byte(`
  </soap:Body>
</soap:Envelope>`)

	// ID prefixes as bytes
	prefixUrnUUID = []byte("urn:uuid:")
	prefixIDBody  = []byte("id-body-")
	prefixIDTo    = []byte("id-to-")
)

// Buffer pool for envelope building.
var bufferPool = sync.Pool{
	New: func() any {
		return bytes.NewBuffer(make([]byte, 0, 4096))
	},
}

// ID buffer pool - for building ID strings without allocation.
var idBufferPool = sync.Pool{
	New: func() any {
		// 9 (urn:uuid:) + 36 (uuid) = 45 max
		b := make([]byte, 0, 48)
		return &b
	},
}

func getBuffer() *bytes.Buffer {
	buf := bufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	return buf
}

func putBuffer(buf *bytes.Buffer) {
	if buf.Cap() <= 1<<20 {
		bufferPool.Put(buf)
	}
}

// Envelope represents a built SOAP message ready for WS-Security signing.
type Envelope struct {
	// XML is the serialized SOAP envelope.
	XML []byte

	// BodyID is the wsu:Id of the soap:Body element (for signing).
	BodyID string

	// ToID is the wsu:Id of the wsa:To element (for signing).
	ToID string

	// EndpointURL is the target service URL for HTTP POST.
	EndpointURL string

	// SOAPAction is the HTTP header value for the request.
	SOAPAction string

	// MessageID is the unique message identifier.
	MessageID string
}

// Builder constructs SOAP envelopes for DIAN web services.
type Builder struct {
	environment Environment
	endpoint    string
}

// NewBuilder creates a new SOAP builder for the specified environment.
func NewBuilder(env Environment) *Builder {
	endpoint := EndpointHabilitacion
	if env == Produccion {
		endpoint = EndpointProduccion
	}
	return &Builder{
		environment: env,
		endpoint:    endpoint,
	}
}

// Build constructs a SOAP envelope for the given method and body content.
// Thread-safe and optimized for minimal allocations.
func (b *Builder) Build(method Method, body []byte) (*Envelope, error) {
	soapAction := soapActions[method]

	// Get pooled buffer for XML building
	buf := getBuffer()

	// Pre-grow buffer to estimated size
	estimatedSize := 850 + len(body)
	if buf.Cap() < estimatedSize {
		buf.Grow(estimatedSize - buf.Cap())
	}

	// Build envelope with embedded UUID generation (zero-copy)
	buf.Write(envelopeStart)
	buf.WriteString(soapAction)
	buf.Write(actionEnd)

	// Generate toID inline: "id-to-" + uuid
	toIDStart := buf.Len()
	buf.Write(prefixIDTo)
	var toUUIDBuf [36]byte
	FastUUID(toUUIDBuf[:])
	buf.Write(toUUIDBuf[:])
	toIDEnd := buf.Len()

	buf.Write(toMiddle)
	buf.WriteString(b.endpoint)
	buf.Write(toEnd)

	// Generate messageID inline: "urn:uuid:" + uuid
	msgIDStart := buf.Len()
	buf.Write(prefixUrnUUID)
	var msgUUIDBuf [36]byte
	FastUUID(msgUUIDBuf[:])
	buf.Write(msgUUIDBuf[:])
	msgIDEnd := buf.Len()

	buf.Write(messageEnd)

	// Generate bodyID inline: "id-body-" + uuid
	bodyIDStart := buf.Len()
	buf.Write(prefixIDBody)
	var bodyUUIDBuf [36]byte
	FastUUID(bodyUUIDBuf[:])
	buf.Write(bodyUUIDBuf[:])
	bodyIDEnd := buf.Len()

	buf.Write(bodyStart)
	buf.Write(body)
	buf.Write(bodyEnd)

	// Extract the IDs from buffer before copying (to avoid extra allocations)
	bufBytes := buf.Bytes()
	toID := string(bufBytes[toIDStart:toIDEnd])
	messageID := string(bufBytes[msgIDStart:msgIDEnd])
	bodyID := string(bufBytes[bodyIDStart:bodyIDEnd])

	// Copy result
	result := make([]byte, buf.Len())
	copy(result, bufBytes)
	putBuffer(buf)

	return &Envelope{
		XML:         result,
		BodyID:      bodyID,
		ToID:        toID,
		EndpointURL: b.endpoint,
		SOAPAction:  soapAction,
		MessageID:   messageID,
	}, nil
}

// BuildTo builds an envelope and writes directly to the provided buffer.
// This is the zero-copy version for maximum performance when you control the buffer.
// Returns the IDs needed for WS-Security signing.
func (b *Builder) BuildTo(buf *bytes.Buffer, method Method, body []byte) (bodyID, toID, messageID, soapAction string) {
	soapAction = soapActions[method]

	buf.Write(envelopeStart)
	buf.WriteString(soapAction)
	buf.Write(actionEnd)

	// Generate toID inline
	toIDStart := buf.Len()
	buf.Write(prefixIDTo)
	var toUUIDBuf [36]byte
	FastUUID(toUUIDBuf[:])
	buf.Write(toUUIDBuf[:])
	toIDEnd := buf.Len()

	buf.Write(toMiddle)
	buf.WriteString(b.endpoint)
	buf.Write(toEnd)

	// Generate messageID inline
	msgIDStart := buf.Len()
	buf.Write(prefixUrnUUID)
	var msgUUIDBuf [36]byte
	FastUUID(msgUUIDBuf[:])
	buf.Write(msgUUIDBuf[:])
	msgIDEnd := buf.Len()

	buf.Write(messageEnd)

	// Generate bodyID inline
	bodyIDStart := buf.Len()
	buf.Write(prefixIDBody)
	var bodyUUIDBuf [36]byte
	FastUUID(bodyUUIDBuf[:])
	buf.Write(bodyUUIDBuf[:])
	bodyIDEnd := buf.Len()

	buf.Write(bodyStart)
	buf.Write(body)
	buf.Write(bodyEnd)

	// Extract IDs from buffer
	bufBytes := buf.Bytes()
	toID = string(bufBytes[toIDStart:toIDEnd])
	messageID = string(bufBytes[msgIDStart:msgIDEnd])
	bodyID = string(bufBytes[bodyIDStart:bodyIDEnd])

	return bodyID, toID, messageID, soapAction
}

// BodySendBillSync builds the body for SendBillSync method.
func BodySendBillSync(fileName string, content []byte) []byte {
	return buildFileBody("SendBillSync", fileName, content)
}

// BodySendBillAsync builds the body for SendBillAsync method.
func BodySendBillAsync(fileName string, content []byte) []byte {
	return buildFileBody("SendBillAsync", fileName, content)
}

// BodySendBillAttachmentAsync builds the body for SendBillAttachmentAsync method.
func BodySendBillAttachmentAsync(fileName string, content []byte) []byte {
	return buildFileBody("SendBillAttachmentAsync", fileName, content)
}

// BodySendTestSetAsync builds the body for SendTestSetAsync method.
func BodySendTestSetAsync(fileName string, content []byte, testSetID string) []byte {
	b64Len := base64.StdEncoding.EncodedLen(len(content))
	size := 120 + len(fileName) + b64Len + len(testSetID)

	buf := make([]byte, 0, size)
	buf = append(buf, "    <wcf:SendTestSetAsync>\n      <wcf:fileName>"...)
	buf = append(buf, fileName...)
	buf = append(buf, "</wcf:fileName>\n      <wcf:contentFile>"...)

	b64Start := len(buf)
	buf = buf[:b64Start+b64Len]
	base64.StdEncoding.Encode(buf[b64Start:], content)

	buf = append(buf, "</wcf:contentFile>\n      <wcf:testSetId>"...)
	buf = append(buf, testSetID...)
	buf = append(buf, "</wcf:testSetId>\n    </wcf:SendTestSetAsync>"...)

	return buf
}

// BodyGetStatus builds the body for GetStatus method.
func BodyGetStatus(trackID string) []byte {
	const prefix = "    <wcf:GetStatus>\n      <wcf:trackId>"
	const suffix = "</wcf:trackId>\n    </wcf:GetStatus>"

	buf := make([]byte, 0, len(prefix)+len(trackID)+len(suffix))
	buf = append(buf, prefix...)
	buf = append(buf, trackID...)
	buf = append(buf, suffix...)
	return buf
}

// BodyGetStatusZip builds the body for GetStatusZip method.
func BodyGetStatusZip(trackID string) []byte {
	const prefix = "    <wcf:GetStatusZip>\n      <wcf:trackId>"
	const suffix = "</wcf:trackId>\n    </wcf:GetStatusZip>"

	buf := make([]byte, 0, len(prefix)+len(trackID)+len(suffix))
	buf = append(buf, prefix...)
	buf = append(buf, trackID...)
	buf = append(buf, suffix...)
	return buf
}

// BodyGetStatusEvent builds the body for GetStatusEvent method.
func BodyGetStatusEvent(trackID string) []byte {
	const prefix = "    <wcf:GetStatusEvent>\n      <wcf:trackId>"
	const suffix = "</wcf:trackId>\n    </wcf:GetStatusEvent>"

	buf := make([]byte, 0, len(prefix)+len(trackID)+len(suffix))
	buf = append(buf, prefix...)
	buf = append(buf, trackID...)
	buf = append(buf, suffix...)
	return buf
}

// BodyGetNumberingRange builds the body for GetNumberingRange method.
func BodyGetNumberingRange(accountCode, accountCodeT, softwareCode string) []byte {
	const (
		p1 = "    <wcf:GetNumberingRange>\n      <wcf:accountCode>"
		p2 = "</wcf:accountCode>\n      <wcf:accountCodeT>"
		p3 = "</wcf:accountCodeT>\n      <wcf:softwareCode>"
		p4 = "</wcf:softwareCode>\n    </wcf:GetNumberingRange>"
	)

	size := len(p1) + len(p2) + len(p3) + len(p4) + len(accountCode) + len(accountCodeT) + len(softwareCode)
	buf := make([]byte, 0, size)
	buf = append(buf, p1...)
	buf = append(buf, accountCode...)
	buf = append(buf, p2...)
	buf = append(buf, accountCodeT...)
	buf = append(buf, p3...)
	buf = append(buf, softwareCode...)
	buf = append(buf, p4...)
	return buf
}

// BodyGetXmlByDocumentKey builds the body for GetXmlByDocumentKey method.
func BodyGetXmlByDocumentKey(trackID string) []byte {
	const prefix = "    <wcf:GetXmlByDocumentKey>\n      <wcf:trackId>"
	const suffix = "</wcf:trackId>\n    </wcf:GetXmlByDocumentKey>"

	buf := make([]byte, 0, len(prefix)+len(trackID)+len(suffix))
	buf = append(buf, prefix...)
	buf = append(buf, trackID...)
	buf = append(buf, suffix...)
	return buf
}

// buildFileBody builds body for methods that send files.
func buildFileBody(method, fileName string, content []byte) []byte {
	b64Len := base64.StdEncoding.EncodedLen(len(content))
	size := 9 + len(method) + 26 + len(fileName) + 40 + b64Len + 25 + len(method) + 1

	buf := make([]byte, 0, size)
	buf = append(buf, "    <wcf:"...)
	buf = append(buf, method...)
	buf = append(buf, ">\n      <wcf:fileName>"...)
	buf = append(buf, fileName...)
	buf = append(buf, "</wcf:fileName>\n      <wcf:contentFile>"...)

	b64Start := len(buf)
	buf = buf[:b64Start+b64Len]
	base64.StdEncoding.Encode(buf[b64Start:], content)

	buf = append(buf, "</wcf:contentFile>\n    </wcf:"...)
	buf = append(buf, method...)
	buf = append(buf, ">"...)

	return buf
}

