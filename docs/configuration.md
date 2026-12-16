# Configuració i desplegament

> Font: `.env.example` i `cmd/app/main.go`. Copia `.env.example` a `.env` per treballar en local.
> Les variables «obligatòries» fan que l'API no arrenqui si falten (`getEnv`); les opcionals desactiven la funcionalitat corresponent.

## Variables d'entorn

### Obligatòries

| Variable | Ús |
|---|---|
| `PORT` | Port del servidor. |
| `APP_TOKEN` | Token d'aplicació de l'API de Dades Obertes (Gencat). |
| `GENCAT_EVENTS_URL`, `GENCAT_PAGE_SIZE` | Endpoint del dataset `rhpv-yr4f` i mida de pàgina de la ingesta. |
| `FIREBASE_CREDENTIALS_FILE` | Ruta del JSON del compte de servei de Firebase. Si el fitxer no existeix, l'API arrenca **sense autenticació** (només per a local). |
| `DB_HOST`, `DB_PORT`, `DB_USERNAME`, `DB_PASSWORD`, `DB_DATABASE` | PostgreSQL (Supabase). |
| `GROQ_API_KEYS`, `GROQ_MODEL` | Assistent. Diverses claus separades per comes. |
| `TALAIA_API_KEY`, `TALAIA_EVENTS_URL` | Esdeveniments astronòmics de Talaia. |

### Opcionals

| Variable | Per defecte | Efecte si falta |
|---|---|---|
| `DB_SSLMODE` | `disable` | — (`require`, `verify-ca`, `verify-full`) |
| `DB_POOL_SIZE` | el de `pgxpool` | Ha de ser un enter positiu. |
| `CORS_ALLOWED_ORIGINS`, `CORS_ADMIN_ORIGINS` | buit | Cap navegador pot cridar l'API; el comodí `*` s'ignora. L'app mòbil no envia `Origin` i no es veu afectada. |
| `RATE_LIMIT`, `RATE_LIMIT_TRUST_PROXY` | actiu | `RATE_LIMIT=off` desactiva el límit de peticions (issue #290, DP-071). Darrere d'un proxy invers cal `RATE_LIMIT_TRUST_PROXY=true` (la IP és l'última entrada de `X-Forwarded-For`). Comptadors en memòria per instància. |
| `TEXT_MODERATION` | `ai` | `ai`, `lexical` o `off`; un altre valor atura l'arrencada. |
| `GEMINI_API_KEY`, `GEMINI_MODEL` | — | Sense clau no hi ha model de reserva (ADR-0007). El model per defecte del codi és `gemini-3.8-flash` (DP-027). |
| `FIREBASE_WEB_API_KEY` | — | `POST /auth/password-reset` respon `503`. |
| `PUSH_DISPATCH_INTERVAL` | `30s` | Durada de Go, mínim 1 s. Sense credencials de Firebase no s'envia cap push. |
| `TRANSLATOR_URL`, `TRANSLATOR_API_KEY` | — | Sense URL, els esdeveniments no es tradueixen (es retorna el català). |
| `SUPABASE_URL`, `SUPABASE_SECRET_KEY` | — | Pujada d'avatars i cartells respon `503`; els avatars desats no es mostren. La clau és secreta: mai al frontend. |
| `S3_AVATAR_BUCKET` | `avatars` | Bucket **privat**, amb URL signades. |
| `S3_EVENT_IMAGE_BUCKET` | `event-images` | Bucket **públic**; la migració 000044 el crea. |
| `MOBILICAT_API_KEY` | — | `POST /api/v1/congestion/estimate` respon `503`. |
| `MOBILICAT_CONGESTION_K` | `20` | Constant de la fórmula `0,1 + 0,9·(1 − e^(−score/K))`; un valor invàlid usa el per defecte. |

`S3_BUCKET`, `S3_REGION`, `S3_ENDPOINT` i `S3_PUBLIC_URL` ja no s'usen.

## Ordres habituals

```bash
go run ./cmd/app          # servidor API (port de PORT)
go run ./cmd/app migrate  # només migra i surt (CI, pre-deploy)
gofmt -s -w . && go vet ./...
go test ./...             # amb TEST_POSTGRES_URL s'executen les proves d'integració
sqlc generate             # obligatori en canviar queries/*.sql o migracions (sqlc v1.31.1)
docker build -t api-aprop . && docker run --env-file .env -p 8080:8080 api-aprop
```

## Migracions

Cada migració va a `migrations/` i a `supabase/migrations/` amb el mateix SQL i ha de ser idempotent
(vegeu [architecture.md](architecture.md)). En arrencar, l'API aplica primer les de Supabase i després les seves
(`golang-migrate`), i recupera sola l'estat `dirty` si una migració queda a mitges.

## Desplegament

- **CI** (`.github/workflows/go.yml`): proves amb PostgreSQL 17 i `-race`; migracions sobre un Supabase local (dues
  vegades i recuperació de `dirty`); `golangci-lint`; `govulncheck`.
- **CD**: en una etiqueta `v*`, si tot passa, es publica la imatge a GHCR i es crea la *release* de GitHub.
- **Producció:** Render. La imatge és `distroless` i s'executa com a usuari no root.
- **Zona horària:** `Europe/Madrid` (les dates relatives de l'assistent i les tasques diàries). La imatge inclou `tzdata`.
- **Mobilicat i Talaia:** integracions operatives (Mobilicat ens consumeix amb `X-API-Key`; Talaia ens proveeix esdeveniments).
