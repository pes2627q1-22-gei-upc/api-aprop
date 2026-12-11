# api-aprop

Backend d'AProp! en Go. Compila un únic binari (`cmd/app`) que exposa l'API HTTP (`PORT`, per defecte 8080), aplica les migracions en arrencar i importa periòdicament els esdeveniments oficials.

## Arrencar en local

Cal un Postgres accessible. L'aplicació llegeix les variables de l'entorn o de `.env` (vegeu la llista a `.env.example`).

```bash
go run ./cmd/app   # API; aplica les migracions
```

Amb Docker:

```bash
docker build -t api-aprop .
docker run --env-file .env -p 8080:8080 api-aprop
```

Codi generat: les queries són a `internal/repositories/postgres/queries` i es generen amb `sqlc generate` (`sqlc` v1.31.1).

## Xatbot (Assistent)

```mermaid
sequenceDiagram
  participant App as App
  participant API as api-aprop
  participant LLM as Groq AI / Gemini
  participant DB as Postgres
  App->>API: POST /assistant/messages
  API->>LLM: chat completion amb eines directes (function calling)
  LLM-->>API: tool_calls search_events / get_event / get_app_help
  API->>DB: cerca al catàleg
  API->>LLM: tool message amb el resultat
  LLM-->>API: resposta en català
  API->>DB: desa els dos missatges i les recomanacions
  API-->>App: resposta, criteris interpretats i esdeveniments
```

- Groq AI (Chat Completions API amb function calling, amb rotació de claus i Gemini com a còpia de seguretat) decideix quines eines internes crida el servei (`search_events`, `get_event` i `get_app_help`) directament sobre el catàleg i la guia d'ajuda.
- Els criteris interpretats són els arguments de la darrera cerca i els esdeveniments recomanats són els que ha retornat el catàleg real: el model no pot inventar-ne cap.
- Temps màxim de resposta: 8 s (NFR < 10 s). Si els proveïdors d'IA fallen, només falla aquesta petició (502/504) i no es desa res, així que l'app pot reintentar el mateix missatge.
- R12 es comprova al servei i a la BD (`CHECK` i clau forana): només els missatges del xatbot interpreten i recomanen; només els de l'usuari poden ser per veu.

### Endpoints

L'usuari s'identifica amb el token de Firebase: el backend tradueix l'UID de Firebase a l'UUID de l'usuari (cal haver fet `POST /auth/sync`). Sense el middleware d'autenticació (desenvolupament local), es fa servir la capçalera `X-User-ID` (UUID).

`POST /assistant/messages` amb `{"text": "concerts a Girona aquest cap de setmana", "by-voice": false}` respon `201`:

```json
{
  "conversation-started-at": "2026-10-19T14:30:00.123456Z",
  "user-message": { "sent-at": "…", "sender": "user", "text": "…", "by-voice": false },
  "assistant-message": {
    "sent-at": "…",
    "sender": "assistant",
    "text": "He entès: concerts a Girona aquest cap de setmana…",
    "by-voice": false,
    "interpretation": {
      "category": "concert",
      "municipality": "Girona",
      "date-from": "2026-10-24",
      "date-to": "2026-10-25",
      "date-range": "del 24/10/2026 al 25/10/2026"
    },
    "recommended-events": [ { "id": 7, "title": "…" } ]
  }
}
```

Els esdeveniments tenen el mateix format que `GET /events/{id}`. `interpretation` i `recommended-events` no hi són si no n'hi ha.

- `GET /assistant/conversation` respon `200` amb `{"started-at": "…", "messages": [ … ]}` (la conversa més recent, per recuperar-la en tornar de la fitxa) o `404` si l'usuari encara no en té.
- `GET /assistant/suggestions` respon `200` amb suggeriments de consultes per a l'usuari.
- `POST /assistant/feedback` desa si una resposta de l'assistent ha estat útil (`204 No Content`).

| Codi | Quan |
|---|---|
| 400 | Sense autenticació, falta `X-User-ID` o no és un UUID; cos invàlid o text buit o de més de 1000 caràcters |
| 401 | L'usuari de Firebase no està registrat a la BD (no ha fet `POST /auth/sync`) |
| 429 | Massa missatges en un minut (límit per usuari) |
| 502 | El proveïdor d'IA no respon correctament |
| 504 | El xatbot no ha respost en 8 s |
