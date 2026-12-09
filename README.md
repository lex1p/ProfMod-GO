# ProfMod-GO

ProfMod-GO is a small Go profanity detection and sanitization library with an HTTP API. It checks text against a bundled word and phrase dictionary and replaces matches with `*****`.

## Features

- Detect whether text contains a profane word or phrase
- Return the profane terms found in text
- Replace profane terms with `*****`
- Expose sanitization through a lightweight HTTP server

## Requirements

- Go 1.27.4 or later
- Network access on port `5050` for the HTTP server

## Installation

Clone the repository and move into the project directory:

```powershell
git clone https://github.com/lex1p/profmod-go.git
cd profmod-go
```

Download and verify the module dependencies:

```powershell
go mod download
```

## Run the HTTP API

Start the server:

```powershell
go run .
```

The server listens on `http://localhost:5050`.

## API

### Sanitize text

```text
GET /sanitize/{badword}
```

The path parameter is URL-encoded. For example:

```powershell
curl.exe --path-as-is "http://localhost:5050/sanitize/fuck%20this%20shit"
```

Response:

```json
{"Content":"***** this *****","Status":200}
```

The successful response is a JSON object containing the sanitized text and HTTP status code. The server does not currently set a JSON content type header explicitly.

Example using PowerShell:

```powershell
$response = Invoke-RestMethod "http://localhost:5050/sanitize/fuck%20this%20shit"
$response.Content
```

Output:

```text
***** this *****
```

Only `GET` requests are accepted. For unsupported methods, the server currently returns a plain-text message without setting a `405 Method Not Allowed` status code:

```text
Method not allowed: POST
```

## Use as a Go library

Import the `app` package and create a `ProfMod` value:

```go
package main

import (
	"fmt"

	"github.com/lex1p/profmod-go/app"
)

func main() {
	mod := &app.ProfMod{}
	text := "This is a shitty situation."

	fmt.Println(mod.Test(text))   // true
	fmt.Println(mod.Show(text))   // [shitty]
	fmt.Println(mod.Sanitize(text))
}
```

### Available methods

| Method | Return type | Description |
| --- | --- | --- |
| `Test(text string) bool` | `bool` | Reports whether any profane dictionary entry was found. |
| `Show(text string) []string` | `[]string` | Returns the profane entries found in the text. |
| `Sanitize(text string) string` | `string` | Replaces matched entries with `*****`. |

## Dictionary

The built-in dictionary is declared in `src/dictionary.go` as `src.ProfaneBucket`. Matching is currently a case-sensitive substring match implemented with Go's `strings.Contains`.

To add or remove terms, update `ProfaneBucket`. This change applies to `Test`, `Show`, and `Sanitize`.

## Build

Build the executable:

```powershell
go build -o profmod-go.exe .
```

Run the executable:

```powershell
.\profmod-go.exe
```

## Project structure

```text
.
├── api/
│   └── routes.go       # HTTP routes and server setup
├── app/
│   └── app.go          # Detection and sanitization methods
├── src/
│   └── dictionary.go   # Profanity dictionary
├── main.go             # Application entry point
└── go.mod              # Go module definition
```

## Known behavior and limitations

- Detection is case-sensitive and therefore does not match differently capitalized terms.
- Matching is based on substrings, so it may also match text inside larger words.
- `Show` and `Test` rely on package-level detection state.
- The dictionary and sanitization behavior are in-memory and require no database or external API.
- The service currently starts on `:5050` and has no configuration for host or port.