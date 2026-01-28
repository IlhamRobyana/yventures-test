# ONIX XML Parser

A Go REST API that parses ONIX 3.0 XML files and converts book metadata to JSON format.

## How to Run

### Prerequisites
- Go 1.21 or higher

### Start the Server

```bash
# Run with default port (8080)
go run main.go

# Run with custom port
go run main.go -port 3000

# Build and run
go build -o onix-server
./onix-server
./onix-server -port 3000
```

### API Endpoint

**POST /v1/books/parse**

Upload an ONIX XML file and receive parsed book data as JSON.

**Request:**
- Method: `POST`
- Content-Type: `multipart/form-data`
- Form field: `file` (the ONIX XML file)

**Example using curl:**
```bash
curl -X POST http://localhost:8080/v1/books/parse \
  -F "file=@sample_input.xml"
```

**Success Response (200 OK):**
```json
[
  {
    "isbn13": "9781234567890",
    "title": "The Art of Programming",
    "subtitle": "A Comprehensive Guide",
    "contributors": [
      {"name": "John Smith", "role": "Author"}
    ],
    "publisher": "Tech Books Inc",
    "published_date": "2024-03-01",
    "language": "eng",
    "page_count": 450,
    "subjects": ["COMPUTERS / Programming / General"],
    "prices": [
      {"amount": 29.99, "currency": "USD", "type": "RRP excluding tax"}
    ]
  }
]
```

**Error Response (400 Bad Request):**
```json
{
  "error": "Failed to parse ONIX XML: ..."
}
```

## Mapping Decisions

### ONIX Code Mappings

The application maps ONIX codes to human-readable values for better readability:

| Field | Decision | Example |
|-------|----------|---------|
| **Contributor Roles** | Mapped to human-readable text | `A01` → `"Author"`, `B01` → `"Edited by"` |
| **Price Types** | Mapped to human-readable text | `01` → `"RRP excluding tax"`, `02` → `"RRP including tax"` |
| **Language Codes** | Preserved as ISO 639-2 codes | `eng`, `fra`, `deu` |
| **Subject Codes** | Uses `SubjectHeadingText` if available, falls back to `SubjectCode` | `"COMPUTERS / Programming / General"` |

**Rationale:** Human-readable mappings improve output usability. Unknown codes are preserved as-is to prevent data loss.

### Field Extraction Priority

| Field | Extraction Logic |
|-------|------------------|
| **ISBN-13** | First checks `ProductIDType=15` (ISBN-13), then `ProductIDType=03` (GTIN-13) with 13-digit validation |
| **Contributor Name** | Priority: `PersonName` → `PersonNameInverted` → `NamesBeforeKey + KeyNames` → `KeyNames` |
| **Language** | First language with `LanguageRole=01` (language of text), or first available |
| **Page Count** | First extent with `ExtentType=00` and `ExtentUnit=03`, or any extent with `ExtentUnit=03` |
| **Publisher** | First publisher with `PublishingRole=01`, or first available, or `ImprintName` as fallback |
| **Published Date** | First date with `PublishingDateRole=01`, or first available |

### Date Formatting

ONIX dates are converted to ISO 8601 format:
- `YYYYMMDD` → `YYYY-MM-DD` (e.g., `20240301` → `2024-03-01`)
- `YYYYMM` → `YYYY-MM` (e.g., `202403` → `2024-03`)
- `YYYY` → `YYYY` (preserved as-is)

## Assumptions and Tradeoffs

### Assumptions

1. **ONIX 3.0 Format**: The parser is designed for ONIX 3.0 XML structure. ONIX 2.1 files may not parse correctly.

2. **Single Title Detail**: Only the first `TitleDetail` element is processed per product.

3. **UTF-8 Encoding**: Input XML files are assumed to be UTF-8 encoded.

4. **Valid XML**: The input file must be well-formed XML. Malformed XML will cause parsing to fail.

### Tradeoffs

| Tradeoff | Decision | Rationale |
|----------|----------|-----------|
| **Partial ONIX Coverage** | Only essential fields are extracted | Focuses on the required output schema; full ONIX coverage would significantly increase complexity |
| **Missing Fields** | Return empty/zero values instead of errors | Graceful degradation allows processing of incomplete records |
| **Invalid Prices** | Skipped silently | Prevents one bad price from failing the entire product |
| **Code Mapping Completeness** | Common codes mapped, unknown preserved | Balances readability with data integrity |
| **Memory Usage** | Entire XML loaded into memory | Simpler implementation; may not scale for very large files (>100MB) |

### Error Handling

- **File not found**: Returns error with message
- **Invalid XML**: Returns error with parsing details
- **Missing required fields**: Returns empty string or zero value
- **Invalid price amounts**: Price entry is skipped
- **Unknown ONIX codes**: Original code is preserved in output

## Project Structure

```
yventures-test/
├── go.mod
├── main.go                              # Entry point
├── README.md
├── sample_input.xml
└── internal/
    ├── dto/
    │   └── book.go                      # Response DTOs
    ├── entity/
    │   ├── book.go                      # ONIX XML entities
    │   └── const.go                     # ONIX code mappings
    ├── handler/
    │   └── rest/
    │       └── book.go                  # REST API handler
    └── usecase/
        └── book/
            └── book.go                  # Business logic
```
