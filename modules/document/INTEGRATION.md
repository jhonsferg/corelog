# Document module - integration

Module `github.com/jhonsferg/corelog/modules/document`. It generates PDF and XLSX files from a table that
the caller sends. It is stateless: no database, no migration, no object store. The file is built in memory
within the limits below and streamed back in the response. Nothing is kept after the response.

## Wiring

```go
import document "github.com/jhonsferg/corelog/modules/document"

m := document.NewModule(jwtSecret)   // jwtSecret: the HMAC secret used to verify access tokens
m.Handler.RegisterRoutes(r)          // r is a chi.Router; mounts /documents
```

`NewModule(jwtSecret string) *Module` uses `domain.DefaultLimits()`. `Module.Handler` is
`*adapter/in/http.Handler`, whose `RegisterRoutes(chi.Router)` mounts the routes.

## Routes

Every route requires `Authorization: Bearer <access token>`. A missing or invalid token gets `401`.

| Method | Path | Purpose | Success |
| --- | --- | --- | --- |
| GET | `/documents/templates` | Catalogue of templates | `200` JSON envelope `{"data": [...]}` |
| POST | `/documents` | Generate one file and stream it | `200` with the file |

## Templates

| `id` | Name | Format | `content_type` |
| --- | --- | --- | --- |
| `table-report` | Reporte de tabla | `pdf` | `application/pdf` |
| `table-workbook` | Libro de tabla | `xlsx` | `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet` |

The template fixes the format. Both templates take the same table: the caller sends the columns and the rows.

## POST /documents

Request body (`application/json`; unknown fields are rejected):

```json
{
  "template_id": "table-report",
  "title": "Ventas de noviembre",
  "columns": ["Código", "Descripción", "Monto"],
  "rows": [
    ["A-1", "Silla de oficina", "120.50"],
    ["B-2", "Mesa", "99.00"]
  ]
}
```

- `template_id`: required; `table-report` or `table-workbook`.
- `title`: optional. The PDF prints it above the table. The XLSX uses it as the sheet name. The file name is
  built from it.
- `columns`: required, at least one. Header texts.
- `rows`: optional. Each row is an array with exactly one text cell per column. Every cell is text: the
  caller formats numbers and dates. Cells that start with `=`, `+`, `-` or `@` are kept as plain text in the
  XLSX; no formula is written.

Success: `200 OK` with the file as the body and these headers:

- `Content-Type`: the template's media type.
- `Content-Disposition: attachment; filename="..."`: the file name is `<title sanitized>.<pdf|xlsx>`, or
  `documento.<ext>` when the title gives no usable characters. Sanitizing keeps letters and digits, turns
  spaces and hyphens into single hyphens and drops everything else (path separators, quotes, control
  characters). Non-ASCII letters are encoded per RFC 2231.
- `Content-Length`, `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`.

PDF layout: A4, portrait for up to five columns and landscape from six. The column headers repeat on each
page. Long cells are cut with an ellipsis. The footer prints "Página n de m". The font is DejaVu Sans, embedded.

## Errors

Errors use the platform envelope: `{"error": {"message": "...", "code": "document.validation", "details": [{"field": "...", "message": "..."}]}}`.
The `message` is in Spanish. Validation errors answer `422`.

| Case | Status | `details[].field` |
| --- | --- | --- |
| Missing token | 401 | - |
| Body is not JSON, unknown field, or body above `MaxBodyBytes` | 422 | `body` |
| Unknown or missing template | 422 | `template_id` |
| No columns, too many columns, blank or too long header | 422 | `columns`, `columns[i]` |
| Too many rows | 422 | `rows` |
| Row with the wrong number of cells, or a cell too long | 422 | `rows[i]`, `rows[i][j]` |
| Title too long | 422 | `title` |
| Renderer failure | 500 | - |

## Limits

| Limit | Default | Where |
| --- | --- | --- |
| Request body | 5 MiB | `domain.Limits.MaxBodyBytes` |
| Rows | 5000 | `domain.Limits.MaxRows` |
| Columns | 20 | `domain.Limits.MaxColumns` |
| Length of a title, header or cell | 500 characters | `domain.Limits.MaxCellRunes` |

The limits are fixed at `NewModule` time. To change them, build the service with
`usecase.NewService(domain.Limits{...}, pdf.NewReport(), xlsx.NewWorkbook())` and `adapter/in/http.NewHandler`
instead of `NewModule`.

## Not included

- No storage, no download references and no history: the response is the only copy.
- No role or ownership rules: any valid token may generate documents.
- No dependency on other modules, the database or `orgscope`.
