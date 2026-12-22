# stdnum-gulf-go

Go port of [stdnum-gulf](https://github.com/AbdAlrahmanAlQaroot/stdnum-gulf) (Kotlin/JVM). Validates and formats Gulf identifiers: Saudi VAT numbers, Saudi national IDs and iqamas, UAE TRNs, Emirates IDs, and IBANs for SA, AE, KW, BH, QA, OM and JO. In the spirit of python-stdnum. No dependencies, Go 1.22+. Same rules and test vectors as the Kotlin library.

Status: early (v0.1.0), the API may change.

## Installation

Requires Go 1.22 or later.

```
go get github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go@v0.1.0
```

## Usage

Packages: `saudivat`, `saudiid`, `uaetrn`, `emiratesid`, `gulfiban`. Each has the same four functions:

- `IsValid(string) bool`
- `Validate(string) (string, error)` returns the compact form or an error
- `Compact(string) string` strips spaces, dashes and bidi marks and converts Arabic-Indic (٠-٩) and Persian (۰-۹) digits; it does not validate
- `Format(string) string` returns the display form; for `emiratesid` and `gulfiban` an invalid number comes back compacted, not formatted

Extras: `saudiid.IsIqama`, `gulfiban.Countries`.

```go
import (
	"errors"
	"fmt"

	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go"
	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go/emiratesid"
	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go/gulfiban"
	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go/saudiid"
	"github.com/AbdAlrahmanAlQaroot/stdnum-gulf-go/saudivat"
)

emiratesid.Format("784199012345676")        // 784-1990-1234567-6
saudiid.Validate("١٠٠٠٠٠٠٠٠٨")              // 1000000008, nil
gulfiban.Format("sa0380000000608010167519") // SA03 8000 0000 6080 1016 7519
saudivat.IsValid("300000000000001")         // false

if _, err := saudiid.Validate("1000000009"); errors.Is(err, stdnum.ErrInvalidChecksum) {
	fmt.Println(err)
}
```

Errors wrap one of three sentinels in the root `stdnum` package, so use `errors.Is`:

- `ErrInvalidLength`: wrong number of characters
- `ErrInvalidFormat`: wrong characters, prefix or country
- `ErrInvalidChecksum`: well formed, check digit or check value does not match

## Identifiers


- Saudi VAT: 15 digits, starts and ends with 3. Checksum: no. Source: ZATCA Electronic Invoice XML Implementation Standard v1.2, BR-KSA-40 / BR-KSA-44, https://zatca.gov.sa/ar/E-Invoicing/SystemsDevelopers/Documents/20220624_ZATCA_Electronic_Invoice_XML_Implementation_Standard_vF.pdf
- Saudi national ID / iqama: 10 digits, first digit 1 (citizen) or 2 (resident). Checksum: yes, Luhn (ISO/IEC 7812-1). Source for the shape: NPHIES patient profile rules BV-00797 / BV-00798, https://portal.nphies.sa/ig. Luhn is a community convention (for example https://github.com/dralshehri/saudi-id-validator); no official source documents it, and Microsoft Purview lists no checksum for this ID.
- UAE TRN: 15 digits. Checksum: no. Source: FTA e-invoicing page (15-digit TRN, TIN = first 10 digits), https://tax.gov.ae/en/content/uae.einvoicing.aspx. The common "100" prefix is not in any FTA document and is not enforced. For numbers going on a UAE e-invoice use `uaetrn.ValidateForEInvoice`, which also requires the number to start with 1 and end with 03. Source: PINT-AE rule ibr-132-ae, https://docs.peppol.eu/poac/ae/pint-ae/.
- UAE Emirates ID: 784-YYYY-NNNNNNN-C, 15 digits. Checksum: yes, Luhn. No official source: ICP publishes neither the layout nor the algorithm. Both follow community validators, for example https://docs.rs/al-imarat-raqm-al-huwiyah/latest/al_imarat_raqm_al_huwiyah/ ; 784 is the ISO 3166-1 numeric code for the UAE.
- IBAN for SA (24), AE (23), KW (30), BH (22), QA (29), OM (23), JO (30): country length, BBAN character classes, ISO 13616 mod-97-10. Checksum: yes. Source: SWIFT IBAN Registry release 101, https://www.swift.com/sites/default/files/files/iban-registry-v101.pdf (cross-checked with https://github.com/arthurdejong/python-stdnum/blob/master/stdnum/iban.dat)

## Limits

- Saudi VAT and UAE TRN are format and length only. No public check-digit algorithm exists for either, so none is implemented. A number that passes is well formed, not necessarily registered.
- The Luhn checks for Saudi ID and Emirates ID follow widely published implementations, not an official specification. They catch typos; they do not prove the number was issued.
- The Emirates ID year and the IBAN bank code are not checked against any list.
- `Format` for Saudi VAT, Saudi ID and UAE TRN returns the compact form because no official grouping exists.
- Validation says nothing about whether a number belongs to a person or company.

## Test data

No real personal data. Tests use the example IBANs from the SWIFT registry, and Saudi ID, Emirates ID, VAT and TRN numbers generated to pass the stated rules (or to fail them, for the negative cases). Each package also has a fuzz test for `Compact` and `IsValid`.

## FAQ

### How do I validate a Saudi VAT number in Go?

Call saudivat.IsValid("...") or saudivat.Validate("...") from stdnum-gulf-go. A Saudi VAT number is 15 digits, starts and ends with 3. There is no public check-digit algorithm, so the check is format and length only: a number that passes is well formed, not necessarily registered.

### How do I validate a Saudi national ID or iqama in Go?

Use saudiid.Validate("..."). It expects 10 digits, the first digit 1 (citizen) or 2 (resident), and a Luhn check digit; saudiid.IsIqama is also available. The Luhn rule is a community convention, not an official specification, so it catches typos but does not prove the number was issued.

### Which Gulf IBANs does the gulfiban package validate?

gulfiban checks IBANs for SA (24 characters), AE (23), KW (30), BH (22), QA (29), OM (23) and JO (30): country length, BBAN character classes and the ISO 13616 mod-97-10 checksum. gulfiban.Countries lists the supported countries. The bank code is not checked against any list.

### How do I tell why validation failed in Go?

Errors wrap one of three sentinels in the root stdnum package, so use errors.Is: stdnum.ErrInvalidLength (wrong number of characters), stdnum.ErrInvalidFormat (wrong characters, prefix or country) and stdnum.ErrInvalidChecksum (well formed, but the check digit or check value does not match).

### Is there a Kotlin or Java version?

Yes. stdnum-gulf-go is a port of stdnum-gulf, a Kotlin/JVM library with the same rules and test vectors. This Go module has no dependencies and needs Go 1.22 or newer. It is an early release (v0.1.0), so the API may change.

## License

Apache-2.0
