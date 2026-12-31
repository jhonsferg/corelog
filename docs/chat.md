# Chat

Direct messages, groups and channels inside an organization. The API lives under `/api/v1/chat`, and the workspace app shows it under `/workspace/chat`.

- Only members of the conversation who still belong to its organization can read or write.
- Messages are sent over REST. Live events arrive on `GET /api/v1/chat/stream` (Server-Sent Events) and carry identifiers only.
- The stream needs the bearer header, so browsers must read it with `fetch` rather than `EventSource`.
- Events are delivered from memory, which assumes a single API process. There is no replay: reload after reconnecting.

```mermaid
sequenceDiagram
  participant A as Author
  participant API
  participant DB
  participant B as Member
  B->>API: GET /chat/stream
  A->>API: POST /chat/conversations/{id}/messages
  API->>DB: store message
  API-->>B: chat.message.created (ids)
  B->>API: GET /chat/conversations/{id}/messages
```

Not available yet: presence, typing indicators and a send rate limit.
