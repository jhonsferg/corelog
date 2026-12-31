# Documents

Turns rows sent by the caller into a PDF report or an XLSX workbook. Nothing is stored: the file is returned in the response.

- `GET /api/v1/documents/templates` lists `table-report` (PDF) and `table-workbook` (XLSX).
- `POST /api/v1/documents` takes `template_id`, `title`, `columns` and `rows`.
- Limits: 1 MiB per request (the API limit for JSON bodies), 5000 rows, 20 columns and 500 characters per cell. Cells are written as text, never as formulas.

```mermaid
flowchart LR
  Request --> Validate --> Template{template}
  Template -->|table-report| PDF
  Template -->|table-workbook| XLSX
  PDF --> Download
  XLSX --> Download
```

The Kanban board uses it to download itself as PDF or Excel.
