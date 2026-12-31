# Meetings

Video rooms of an organization, with invited roles, a lobby for guests and host moderation. The API lives under `/api/v1/meetings`; the screens are under `/workspace/meetings`, and an invitation link (`/m/{slug}`) opens the room there. Joining needs an account for now.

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

## Self-hosted LiveKit

`deploy/compose/livekit.yml` runs LiveKit on the server:

1. Point a host name at the server and serve it over TLS, proxying to `127.0.0.1:7880` (see `deploy/vps/nginx/sites-enabled/40-corelog-livekit.conf`).
2. Open `7881/tcp` and `7882/udp`. Keep `7880` closed.
3. Set `LIVEKIT_URL`, `LIVEKIT_API_KEY` and `LIVEKIT_API_SECRET` in `.env`, and add the file to `COMPOSE_FILE`.

There is no TURN server, so networks that block both media ports cannot join.

The page that shows the room needs `Permissions-Policy: camera=(self), microphone=(self)` in every proxy that sets that header.
