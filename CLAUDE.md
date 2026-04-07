# CLAUDE.md - Development Guidelines for go-soap-builder

## Project Overview

**go-soap-builder** is a Go library for building SOAP 1.2 envelopes with WS-Addressing headers for DIAN Colombia web services.

### Key Requirements

| Requirement | Value |
|-------------|-------|
| SOAP Version | 1.2 |
| WS-Addressing | 1.0 |
| Target Service | WcfDianCustomerServices |
| Environments | habilitacion, produccion |

### Project Structure

```
go-soap-builder/
├── doc.go              # Package documentation
├── builder.go          # Main builder and body helpers
├── builder_test.go     # Tests
├── example_test.go     # Usage examples
└── benchmark_test.go   # Performance benchmarks
```

## Architecture

### Stack Position

```
go-ubl21          -> UBL 2.1 invoice XML
go-xades-dian     -> XAdES-EPES signature on invoice
go-soap-builder   -> SOAP envelope with WS-Addressing (THIS)
go-wssecurity     -> WS-Security header and signature
go-dian-client    -> HTTP transport
```

### Responsibilities

This package ONLY:
- Builds SOAP 1.2 envelopes
- Adds WS-Addressing headers
- Generates unique IDs for signing
- Provides body builders for each DIAN method

This package does NOT:
- Sign messages (go-wssecurity)
- Handle HTTP transport (go-dian-client)
- Parse responses
- Handle certificates

## DIAN Web Service Details

### Endpoints

| Environment | URL |
|-------------|-----|
| Habilitacion | https://vpfe-hab.dian.gov.co/WcfDianCustomerServices.svc |
| Produccion | https://vpfe.dian.gov.co/WcfDianCustomerServices.svc |

### Methods

| Method | Description |
|--------|-------------|
| SendBillSync | Synchronous invoice submission |
| SendBillAsync | Asynchronous invoice submission |
| SendTestSetAsync | Test set submission for habilitacion |
| GetStatus | Check submission status |
| GetStatusZip | Get response as ZIP |
| GetNumberingRange | Query authorized numbering ranges |

### Required WS-Addressing Headers

All envelopes must include:
- `wsa:Action` with `soap:mustUnderstand="1"`
- `wsa:To` with `soap:mustUnderstand="1"` and `wsu:Id`
- `wsa:MessageID` with unique UUID
- `wsa:ReplyTo` with anonymous address

## Coding Standards

### Namespace Declaration

All namespaces MUST be declared at the root `<soap:Envelope>` element:

```xml
<soap:Envelope 
  xmlns:soap="http://www.w3.org/2003/05/soap-envelope"
  xmlns:wcf="http://wcf.dian.colombia"
  xmlns:wsa="http://www.w3.org/2005/08/addressing"
  xmlns:wsu="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd">
```

This is critical because WS-Security signing includes namespace declarations in the digest.

### ID Generation

- Use `github.com/google/uuid` for unique IDs
- Prefix Body ID with `id-body-`
- Prefix To ID with `id-to-`
- MessageID format: `urn:uuid:{uuid}`

### Base64 Encoding

- Use `base64.StdEncoding` (NOT URL encoding)
- No line breaks in encoded content

## Testing Requirements

- Test all methods produce valid envelope structure
- Test unique ID generation
- Test both environments
- Test SOAPAction header values
- Benchmark envelope building performance
