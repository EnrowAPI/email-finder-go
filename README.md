# Email Finder - Go Library

[![Go Reference](https://pkg.go.dev/badge/github.com/EnrowAPI/email-finder-go.svg)](https://pkg.go.dev/github.com/EnrowAPI/email-finder-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](https://opensource.org/licenses/MIT)
[![GitHub stars](https://img.shields.io/github/stars/EnrowAPI/email-finder-go)](https://github.com/EnrowAPI/email-finder-go)
[![Last commit](https://img.shields.io/github/last-commit/EnrowAPI/email-finder-go)](https://github.com/EnrowAPI/email-finder-go/commits)

Find verified professional email addresses from a name and company. Integrate email discovery into your sales pipeline, CRM sync, or lead generation workflow.

Powered by [Enrow](https://enrow.io) -- works on catch-all domains, only charged when an email is found.

## Installation

```bash
go get github.com/EnrowAPI/email-finder-go
```

Requires Go 1.21+. Zero dependencies.

## Simple Usage

```go
package main

import (
	"fmt"
	"log"

	emailfinder "github.com/EnrowAPI/email-finder-go"
)

func main() {
	search, err := emailfinder.FindEmail("your_api_key", emailfinder.FindEmailParams{
		FullName:      "Tim Cook",
		CompanyDomain: "apple.com",
	})
	if err != nil {
		log.Fatal(err)
	}

	result, err := emailfinder.GetEmailResult("your_api_key", search.ID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result.Email)         // tcook@apple.com
	fmt.Println(result.Qualification) // valid
}
```

`FindEmail` returns a search ID. The search runs asynchronously -- call `GetEmailResult` to retrieve the result once it is ready. You can also pass a `Webhook` URL to get notified automatically.

## Search by company name

If you don't have the domain, you can search by company name instead. The `CountryCode` parameter helps narrow down results when company names are ambiguous.

```go
search, err := emailfinder.FindEmail("your_api_key", emailfinder.FindEmailParams{
	FullName:    "Tim Cook",
	CompanyName: "Apple Inc.",
	CountryCode: "US",
})
```

## Bulk search

```go
batch, err := emailfinder.FindEmails("your_api_key", emailfinder.FindEmailsParams{
	Searches: []emailfinder.FindEmailsSearch{
		{FullName: "Tim Cook", CompanyDomain: "apple.com"},
		{FullName: "Satya Nadella", CompanyDomain: "microsoft.com"},
		{FullName: "Jensen Huang", CompanyName: "NVIDIA"},
	},
})
if err != nil {
	log.Fatal(err)
}

// batch.BatchID, batch.Total, batch.Status

results, err := emailfinder.GetEmailResults("your_api_key", batch.BatchID)
if err != nil {
	log.Fatal(err)
}
// results.Results -- slice of EmailResult
```

Up to 5,000 searches per batch. Pass a `Webhook` URL to get notified when the batch completes.

## Error handling

```go
_, err := emailfinder.FindEmail("bad_key", emailfinder.FindEmailParams{
	FullName:      "Test",
	CompanyDomain: "test.com",
})
if err != nil {
	fmt.Println(err)
	// Common errors:
	// - "Invalid or missing API key" (401)
	// - "Your credit balance is insufficient." (402)
	// - "Rate limit exceeded" (429)
}
```

## Getting an API key

Register at [app.enrow.io](https://app.enrow.io) to get your API key. You get **50 free credits** (= 50 emails) with no credit card required.

Paid plans start at **$17/mo** for 1,000 emails up to **$497/mo** for 100,000 emails. See [pricing](https://enrow.io/pricing).

## Documentation

- [Enrow API documentation](https://docs.enrow.io)
- [Full Enrow SDK](https://github.com/EnrowAPI/enrow-go) -- includes email verifier, phone finder, reverse email lookup, and more

## License

MIT -- see [LICENSE](LICENSE) for details.
