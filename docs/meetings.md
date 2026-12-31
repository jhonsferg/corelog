# Meetings

Video rooms of an organization, with invited roles, a lobby for guests and host moderation. The API lives under `/api/v1/meetings`; the web screens are not built yet.

Media is served by [LiveKit](https://livekit.io). Set `LIVEKIT_URL`, `LIVEKIT_API_KEY` and `LIVEKIT_API_SECRET` together, and point the LiveKit webhook at `/api/v1/meetings/livekit/webhook`. Without them the module starts and answers 503 where media is needed.

```mermaid
sequenceDiagram
  participant G as Guest
  participant API
  participant H as Host
  participant LK as LiveKit
  G->>API: POST /meetings/{slug}/knock
  H->>API: POST /meetings/{slug}/lobby/{id}/admit
  G->>API: POST /meetings/{slug}/lobby/join
  API-->>G: room token
  G->>LK: connect with the token
```
