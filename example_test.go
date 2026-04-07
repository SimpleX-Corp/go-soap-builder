package soap_test

import (
	"fmt"

	soap "github.com/SimpleX-Corp/go-soap-builder"
)

func Example() {
	// Create a builder for the habilitacion environment
	builder := soap.NewBuilder(soap.Habilitacion)

	// Build the body for GetStatus
	body := soap.BodyGetStatus("track-id-123")

	// Build the complete SOAP envelope
	envelope, err := builder.Build(soap.GetStatus, body)
	if err != nil {
		panic(err)
	}

	// The envelope is now ready for WS-Security signing
	fmt.Printf("Endpoint: %s\n", envelope.EndpointURL)
	fmt.Printf("SOAPAction: %s\n", envelope.SOAPAction)
	fmt.Printf("Has BodyID: %v\n", len(envelope.BodyID) > 0)
	// Output:
	// Endpoint: https://vpfe-hab.dian.gov.co/WcfDianCustomerServices.svc
	// SOAPAction: http://wcf.dian.colombia/IWcfDianCustomerServices/GetStatus
	// Has BodyID: true
}

func ExampleBodySendBillSync() {
	// Prepare a ZIP file with the signed invoice
	zipContent := []byte("ZIP file content here")
	fileName := "900123456-01-SETP990000001.zip"

	// Build the body
	body := soap.BodySendBillSync(fileName, zipContent)

	// Build the envelope
	builder := soap.NewBuilder(soap.Produccion)
	envelope, _ := builder.Build(soap.SendBillSync, body)

	fmt.Println("Envelope built successfully")
	fmt.Printf("Has XML content: %v\n", len(envelope.XML) > 500)
	// Output:
	// Envelope built successfully
	// Has XML content: true
}

func ExampleBodyGetNumberingRange() {
	// Query numbering ranges
	body := soap.BodyGetNumberingRange(
		"900123456",                         // accountCode (NIT)
		"900123456",                         // accountCodeT (NIT technology provider)
		"a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4", // softwareCode (SHA256 hash)
	)

	builder := soap.NewBuilder(soap.Habilitacion)
	envelope, _ := builder.Build(soap.GetNumberingRange, body)

	fmt.Printf("SOAPAction: %s\n", envelope.SOAPAction)
	// Output:
	// SOAPAction: http://wcf.dian.colombia/IWcfDianCustomerServices/GetNumberingRange
}
