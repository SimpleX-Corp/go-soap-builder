// Package soap provides a SOAP 1.2 envelope builder for DIAN Colombia web services.
//
// This package builds SOAP envelopes with WS-Addressing headers ready for
// WS-Security signing. It does NOT handle signing or HTTP transport - those
// are separate responsibilities handled by go-wssecurity and go-dian-client.
//
// # Architecture
//
// The DIAN integration stack is layered:
//
//	go-ubl21          -> UBL 2.1 invoice XML
//	go-xades-dian     -> XAdES-EPES signature on invoice
//	go-soap-builder   -> SOAP envelope with WS-Addressing (this package)
//	go-wssecurity     -> WS-Security header and signature
//	go-dian-client    -> HTTP transport and response handling
//
// # Usage
//
//	// 1. Build the method body
//	body := soap.BodySendBillSync("900123456-01-SETP990000001.zip", zipContent)
//
//	// 2. Build the SOAP envelope
//	builder := soap.NewBuilder(soap.Habilitacion)
//	envelope, err := builder.Build(soap.SendBillSync, body)
//
//	// 3. Pass to go-wssecurity for signing
//	// envelope.XML contains the unsigned SOAP message
//	// envelope.BodyID and envelope.ToID are needed for signing
//
// # DIAN Endpoints
//
// The package supports both environments:
//   - Habilitacion: https://vpfe-hab.dian.gov.co/WcfDianCustomerServices.svc
//   - Produccion: https://vpfe.dian.gov.co/WcfDianCustomerServices.svc
//
// # WS-Addressing
//
// All envelopes include the required WS-Addressing headers:
//   - wsa:Action (with soap:mustUnderstand="1")
//   - wsa:To (with soap:mustUnderstand="1" and wsu:Id for signing)
//   - wsa:MessageID (unique UUID)
//   - wsa:ReplyTo (anonymous address)
package soap
