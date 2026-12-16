# Arquitectura del backend (`api-aprop`)

> Estat: actualitzat a l'últim sprint. Si aquest document i el codi discrepen, mana el codi
> (`cmd/app/main.go` i `internal/`). Documents relacionats: [api.md](api.md), [data-model.md](data-model.md),
> [configuration.md](configuration.md), [assistant.md](assistant.md).

## Objectiu

`api-aprop` és l'API REST en **Go** que serveix l'app mòbil Flutter (`frontend-aprop`), la webapp
d'administració i les integracions amb altres equips de PES (Mobilicat consumeix l'API; Talaia ens proveeix
esdeveniments astronòmics). Hi ha **un sol binari**: `cmd/app`.

Arquitectura en capes inspirada en Ports i Adaptadors:

- `services/` i `models/` són el nucli: no depenen d'HTTP ni de la base de dades.
- `handlers/` són l'adaptador primari: `net/http` estàndard, sense framework (ADR-0001).
- `repositories/` i `clients/` són adaptadors secundaris darrere d'interfícies Go, per poder-los substituir per
  *fakes* a les proves.

## Diagrama

```mermaid
flowchart TD
  subgraph Clients
    APP[App Flutter]
    WEB[Webapp d'administració]
    MOB[Mobilicat - PES]
  end

  subgraph api [cmd/app]
    SEC[security_headers_middleware]
    CORS[cors_middleware]
    AUTH[auth_middleware Firebase]
    ADM[admin_middleware /admin/*]
    KEY[apikey_middleware]
    H[handlers]
    S[services]
    R[repositories/postgres + sqlc]
    C[clients]
    JOBS[tasques en segon pla]
  end

  subgraph Externs
    DB[(Supabase PostgreSQL + Storage)]
    FB[Firebase Auth + FCM]
    GEN[Dades Obertes Gencat]
    TAL[Talaia - PES]
    GROQ[Groq]
    GEM[Gemini - reserva]
    TR[Servei de traducció]
    GCAL[Google Calendar]
  end

  APP --> SEC --> CORS --> AUTH --> H
  WEB --> SEC --> CORS --> AUTH --> ADM --> H
  MOB --> SEC --> KEY --> H
  H --> S --> R --> DB
  S --> C
  C --> FB & GEN & TAL & GROQ & GEM & TR & GCAL & DB
  JOBS --> S
```

## Estructura de paquets

| Ubicació | Responsabilitat |
|---|---|
| `cmd/app/main.go` | Punt d'entrada: carrega `.env`, connecta amb PostgreSQL, aplica migracions, crea clients, repositoris, serveis i handlers, llança les tasques periòdiques i arrenca el servidor (HTTP/1.1 i h2c). `api migrate` només migra i surt. |
| `internal/router/` | `NewRouter` registra els handlers; `NewAdminGroup` els de `/admin/*` darrere de `RequireAdmin`. |
| `internal/middleware/auth_middleware/` | Valida el JWT de Firebase i posa la identitat al context. Sense credencials de Firebase (només en local) no s'aplica. |
| `internal/middleware/admin_middleware/` | `RequireAdmin`: només deixa passar usuaris amb `Users.IsAdmin` i compte `Active` (`401`/`403`, també a rutes `/admin/*` inexistents). |
| `internal/middleware/cors_middleware/` | CORS: només els orígens de `CORS_ALLOWED_ORIGINS` i `CORS_ADMIN_ORIGINS`; el comodí `*` s'ignora (DP-063). Embolcalla l'autenticació perquè el *preflight* no porta token. |
| `internal/middleware/security_headers_middleware/` | Capçaleres de seguretat a **totes** les respostes (`nosniff`, `Cache-Control: no-store`, CSP restrictiva, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`; DP-062). |
| `internal/middleware/rate_limit_middleware/` | Límit de peticions (issue #290, DP-071): *token bucket* en memòria; `429` + `Retry-After` sense arribar al handler. Per IP a tot el servidor (abans del token) i a `POST /auth/password-reset`; per usuari dins el router, amb límits propis per a `POST /assistant/messages`, `POST /auth/sync` i `POST`/`PUT /events`. Límits i `RATE_LIMIT*` a [configuration.md](configuration.md) i `api/openapi.yaml`. |
| `internal/middleware/apikey_middleware/` | Autenticació per `X-API-Key` per a l'endpoint de Mobilicat (fora del router i de Firebase). |
| `internal/handlers/requester/` | `requester.ID` tradueix el UID de Firebase a l'UUID de la BD (`401` si no hi ha identitat o l'usuari no ha fet `POST /auth/sync`). Els serveis reben sempre l'UUID. |
| `internal/handlers/<x>_handler/` | Parsegen i validen la petició, criden el servei i responen amb `handlers/response`. |
| `internal/services/<x>_service/` | Lògica de negoci darrere d'`interface.go`. |
| `internal/repositories/<x>_repository/` | Interfícies de persistència. |
| `internal/repositories/postgres/` | Implementació amb consultes tipades `sqlc` (`queries/*.sql` → `sqlc/`) sobre `pgxpool`. |
| `internal/clients/<x>_client/` | `firebase_client`, `gencat_client`, `talaia_client`, `groq_client` (Groq + reserva Gemini), `s3_client` (Supabase Storage), `translate_client`, `google_calendar_client`. |
| `internal/models/<x>_model/` | Estructs de domini, JSON en **kebab-case**. `user_model.NormalizeID`/`ParseID` són l'única validació d'IDs d'usuari. |
| `internal/drivers/postgres_driver/` | Pool `pgxpool`, migracions i recuperació de l'estat `dirty`. |
| `migrations/` i `supabase/migrations/` | Mateix SQL en dos llocs: el primer s'incrusta al binari (`embed.FS`); el segon el consumeix la CLI de Supabase. |

### Serveis

`admin`, `assistant`, `auth`, `calendar_export`, `congestion`, `event`, `message`, `moderation`, `notification`,
`password_reset`, `preference`, `push`, `rating`, `report`, `signup`, `text_moderation`, `translation`, `user`, `xp`.

## Tasques en segon pla

Es llancen des de `main.go` (vegeu [configuration.md](configuration.md) per als paràmetres):

| Tasca | Freqüència | Què fa |
|---|---|---|
| `load` | Al arrencar i cada dia a mitjanit (zona `Europe/Madrid`) | Carrega els esdeveniments oficials de Gencat i els astronòmics de Talaia, comprova el text dels no oficials pendents (`Backfill`), crea els recordatoris de valoració i les notificacions de recomanació. |
| Recordatoris | Cada 5 minuts | `CreateReminders`: recordatoris d'esdeveniments propers. |
| Enviament push | Cada `PUSH_DISPATCH_INTERVAL` (30 s) | Envia per FCM les notificacions pendents. Només si hi ha credencials de Firebase. |

## Flux d'una petició

```text
HTTP → security_headers → límit per IP → cors → auth (Firebase) → límit per usuari → http.ServeMux → handler
     → requester.ID (UUID) → service → repository (sqlc/pgx) → PostgreSQL
```

Els endpoints de Mobilicat (`/api/v1/congestion/estimate`) i el de restabliment de contrasenya
(`/auth/password-reset`) es registren fora del router principal perquè no porten token de Firebase.

## Principis i regles

1. **Sense framework web:** només `net/http` (ADR-0001), amb el *routing* de Go 1.22+.
2. **JSON en kebab-case** a totes les respostes i cossos (excepció: l'endpoint de Mobilicat és *snake_case*, DP-032).
3. **Respostes i errors uniformes** amb `internal/handlers/response`.
4. **Fallada aïllada:** si cau un servei extern (Groq/Gemini, traductor, Google Calendar, Storage, FCM) només
   falla la funcionalitat que en depèn; el catàleg i el mapa segueixen. La traducció mai fa fallar la petició.
5. **Transaccions** (`pgx.Tx`) quan una operació toca diverses taules o files correlacionades.
6. **Secrets només al backend**, per variables d'entorn.
7. **SQL només amb `sqlc`:** consultes a `internal/repositories/postgres/queries/*.sql` i `sqlc generate`.
   Mai SQL inline als repositoris ni edicions a mà de `sqlc/*.go`. Si una migració crea un `TYPE` dins un bloc
   `DO $$`, declara'l també a `internal/repositories/postgres/sqlc_schema_compat.sql`.
8. **Migracions idempotents** (poden quedar aplicades sense registrar-se):
   - `IF NOT EXISTS` / `IF EXISTS` a tot `CREATE`, `ADD COLUMN` i `DROP` (ho força `TestNewMigrationsAreIdempotent`).
   - Una sola cosa per fitxer i sense `BEGIN`/`COMMIT`, `CONCURRENTLY` ni `VACUUM`.
   - Cada migració va a `migrations/` **i** a `supabase/migrations/` amb el mateix SQL (ho comprova la CI).
   - Cap canvi d'esquema a mà fora de `migrations/`.
9. **Seguretat:** RLS activat a les taules públiques de Supabase (ADR-0004); només el backend accedeix a Storage.

## Integració i desplegament

La CI (`.github/workflows/go.yml`) executa: proves amb PostgreSQL 17 i `-race`, migracions sobre un Supabase
local (dues vegades, més recuperació de l'estat `dirty`), `golangci-lint` i `govulncheck`. En una etiqueta
`v*` publica la imatge Docker a GHCR i crea la *release*. El desplegament de producció és a Render.
La imatge és `distroless` i s'executa com a usuari no root.
