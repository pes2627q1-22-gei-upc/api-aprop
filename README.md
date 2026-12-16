<div align="center">

# AProp! — Backend API (`api-aprop`)

**API REST en Go per descobrir, planificar i compartir activitats culturals a Catalunya.**

Impulsa l'app mòbil d'AProp! (`frontend-aprop`), la webapp d'administració i les integracions amb altres serveis de PES (Mobilicat i Talaia) a partir de les Dades Obertes de la Generalitat de Catalunya.

<p>
  <img src="https://img.shields.io/badge/Go-1.26.10-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.26.10" />
  <img src="https://img.shields.io/badge/PostgreSQL-15%2B%20%2F%20Supabase-3ECF8E?style=for-the-badge&logo=supabase&logoColor=white" alt="Supabase PostgreSQL" />
  <img src="https://img.shields.io/badge/Firebase-Auth%20%26%20FCM-FFCA28?style=for-the-badge&logo=firebase&logoColor=black" alt="Firebase Auth & FCM" />
  <img src="https://img.shields.io/badge/Groq%20%2B%20Gemini-Tool%20Calling-F55036?style=for-the-badge" alt="Groq + Gemini AI" />
  <img src="https://img.shields.io/badge/OpenAPI-3.0.3-6BA539?style=for-the-badge&logo=openapiinitiative&logoColor=white" alt="OpenAPI 3.0.3" />
  <img src="https://img.shields.io/badge/Docker-Distroless-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker Distroless" />
  <img src="https://img.shields.io/badge/Release-v2.0.0-111827?style=for-the-badge" alt="Release v2.0.0" />
</p>

[Descripció](#-descripció) ·
[Funcionalitats](#-funcionalitats-principals) ·
[Arquitectura](#-arquitectura) ·
[Instal·lació](#-installació-i-posada-en-marxa) ·
[Configuració](#-configuració) ·
[API](#-resum-dendpoints) ·
[Assistent IA](#-assistent-cultural-xatbot) ·
[Desenvolupament](#-desenvolupament-i-qualitat)

</div>

---

## 📖 Descripció

**AProp!** és una plataforma cultural desenvolupada per l'equip **FiveGuys** (PES, FIB–UPC) que centralitza l'agenda cultural oficial de Catalunya i hi suma activitats comunitàries, funcions socials i un assistent conversacional amb IA.

Aquest repositori conté el **backend en Go** (`cmd/app`), dissenyat sense framework web extern sobre `net/http` i estructurat amb **Arquitectura Hexagonal (Ports i Adaptadors)** per mantenir el domini desacoblat del transport HTTP, de PostgreSQL/Supabase i dels proveïdors externs.

### Què resol

- 🔄 **Unifica fonts heterogènies:** combina la ingesta diària de l'Agenda Cultural de la Generalitat (Dades Obertes) i d'esdeveniments astronòmics (Talaia) amb activitats creades pels propis usuaris.
- 🎯 **Personalitza el descobriment:** recomana activitats a partir del test d'interessos, l'afinitat per categories i la popularitat, i permet explorar-les al mapa o per cerca tolerants a accents.
- 💬 **Acompanya tot el cicle social:** inscripcions, confirmació d'assistència, valoracions, xat d'esdeveniment, amistats, gamificació (XP i insígnies), exportació a Google Calendar i notificacions push.
- 🛡️ **Protegeix el catàleg i les dades:** autenticació Firebase, RLS a Supabase, moderació automàtica i manual (`/admin/*`), capçaleres de seguretat HTTP, CORS restringit i esborrat RGPD.

---

## ✨ Funcionalitats principals

| Àmbit | Capacitats implementades |
|---|---|
| 🎭 **Catàleg i descobriment** | Ingesta automàtica diària de Gencat i Talaia, creació/edició/cancel·lació d'esdeveniments no oficials, pujada de cartells a Supabase Storage, llistat filtrat, cerca amb `unaccent`, mapa per *bounding box* (`GET /events/map`), populars i recomanacions personalitzades. |
| 🤖 **Assistent cultural (IA)** | Xatbot en català amb *function calling* directe (Groq AI amb rotació de claus i Gemini com a còpia de seguretat), eines internes sobre el catàleg i la guia de l'app, suggeriments, feedback, límit de freqüència (`429`) i suport per veu (`by-voice`, R12). |
| 📅 **Inscripcions i agenda** | Inscripció i baixa a esdeveniments, llistat d'inscripcions i d'activitats assistides, confirmació d'assistència, valoracions d'esdeveniments i de creadors, xat exclusiu per a inscrits (R11) i exportació a Google Calendar. |
| 👥 **Social, perfil i XP** | Sincronització Firebase Auth ↔ PostgreSQL, perfil propi i públic, cerca d'usuaris, sol·licituds d'amistat, bloquejos, historial i càlcul d'XP/nivells/insígnies, avatars privats amb URLs signades i baixa transaccional RGPD (`DELETE /users/me`). |
| 🔔 **Notificacions i i18n** | Bústia de notificacions, recordatoris automàtics (cada 5 min), recordatoris de valoració, recomanacions proactives, enviament push via FCM (*outbox* periòdic) i traducció d'esdeveniments/avisos (`ca`/`es`/`en`) amb cau a BD. |
| 🛡️ **Moderació i integracions** | Panell `/admin/*` protegit per `RequireAdmin` (revisió d'esdeveniments no oficials, detecció de text il·lícit amb diccionari i IA, escaneig d'imatges, resolució de denúncies i gestió d'usuaris) i estimació de congestió per a Mobilicat (`POST /api/v1/congestion/estimate`). |

---

## 🧰 Stack tecnològic

| Capa | Tecnologia | Ús al projecte |
|---|---|---|
| **Llenguatge i HTTP** | Go `1.26.10` · `net/http` (`http.ServeMux`) · `rs/cors` | Servidor HTTP/1.1 + h2c sense framework web extern (ADR-0001). |
| **Base de dades** | PostgreSQL 15+ (Supabase) · `pgx/v5` (`pgxpool`) | Persistència amb Row Level Security (RLS) i transaccions explícites. |
| **SQL i migracions** | `sqlc` `v1.31.1` · `golang-migrate/v4` · Supabase CLI | Consultes SQL tipades generades i 45 migracions SQL sincronitzades amb Supabase. |
| **Autenticació i Push** | Firebase Admin SDK `v4` · Firebase Auth REST API | Validació de JWT, gestió de comptes, FCM push i recuperació de contrasenya. |
| **Emmagatzematge** | Supabase Storage | Bucket privat (`avatars`, URLs signades) i bucket públic (`event-images`). |
| **IA i APIs externes** | Groq AI · Google Gemini · Gencat · Talaia · Google Calendar | Assistent conversacional, ingesta cultural/astronòmica, traducció i calendari. |
| **Empaquetatge i CI/CD** | Docker multi-stage (`distroless`) · GitHub Actions | Tests amb Postgres 17, migracions sobre Supabase local, `golangci-lint`, `govulncheck` i GHCR. |

---

## 🏗️ Arquitectura

El backend segueix una arquitectura en capes inspirada en **Ports i Adaptadors** (vegeu el detall complet a [`docs/architecture.md`](docs/architecture.md)). Totes les respostes passen per `security_headers_middleware`; els endpoints de l'app passen per `cors_middleware` i `auth_middleware`, mentre que `/admin/*` afegeix `RequireAdmin` i Mobilicat fa servir `apikey_middleware`.

```mermaid
flowchart LR
  subgraph Clients
    APP["App mòbil Flutter (frontend-aprop)"]
    ADMIN["Webapp d'administració (/admin/*)"]
    EXT["Mobilicat (X-API-Key)"]
  end

  subgraph API["api-aprop (cmd/app)"]
    MW["Middlewares: Security Headers, CORS, Auth / Admin / API Key"]
    H["Handlers HTTP (internal/handlers/*)"]
    S["Serveis de domini (internal/services/*)"]
    R["Repositoris Postgres (sqlc + pgxpool)"]
    C["Clients externs (internal/clients/*)"]
  end

  subgraph Infra["Persistència i serveis externs"]
    DB[("Supabase PostgreSQL (RLS + Migracions)")]
    STORAGE[("Supabase Storage (avatars, event-images)")]
    FB["Firebase Auth & FCM"]
    AI["Groq AI / Gemini"]
    DATA["Gencat, Talaia, Google Calendar, Translator"]
  end

  APP -->|HTTPS / JSON kebab-case| MW
  ADMIN -->|HTTPS / JSON| MW
  EXT -->|HTTPS / JSON| MW

  MW --> H --> S
  S --> R --> DB
  S --> C
  C --> STORAGE
  C --> FB
  C --> AI
  C --> DATA
```

### Tasques en segon pla (`cmd/app`)

En arrencar el servidor, el binari executa automàticament:
1. **Migracions d'esquema:** aplica les migracions incrustades (`migrations/`) sincronitzades amb `supabase/migrations/`.
2. **Càrrega diària (i a l'arrencada):** ingesta d'esdeveniments oficials (Gencat) i astronòmics (Talaia), *backfill* de moderació de text, recordatoris de valoració i notificacions de recomanació.
3. **Recordatoris d'esdeveniments:** comprova i genera avisos cada **5 minuts**.
4. **Enviament push (FCM):** despaxa les notificacions pendents segons `PUSH_DISPATCH_INTERVAL` (per defecte `30s`) quan hi ha credencials de Firebase configurades.

---

## 📁 Estructura del projecte

```text
api-aprop/
├── cmd/
│   └── app/                        # Punt d'entrada únic (servidor HTTP, workers i subcomanda `migrate`)
├── api/
│   └── openapi.yaml                # Especificació OpenAPI 3.0.3 de l'API
├── internal/
│   ├── router/                     # Registre de rutes (`http.ServeMux`) i grup protegit `/admin/*`
│   ├── middleware/                 # Auth (Firebase), Admin, API Key, CORS i capçaleres de seguretat
│   ├── handlers/                   # 15 handlers HTTP + helpers (`requester`, `response`, `language`)
│   ├── services/                   # 19 serveis amb la lògica de negoci (desacoblats d'HTTP)
│   ├── repositories/
│   │   ├── <domini>_repository/    # Interfícies de persistència (ports)
│   │   └── postgres/               # Adaptadors `pgx/v5`, `queries/*.sql` i codi generat a `sqlc/`
│   ├── clients/                    # Clients externs (gencat, talaia, groq, firebase, s3, translate, google_calendar)
│   ├── models/                     # Models de domini purs amb tags JSON en kebab-case
│   └── drivers/postgres_driver/    # Pool `pgxpool` i executor de migracions
├── migrations/                     # Migracions SQL incrustades (`embed.FS`) per a `golang-migrate`
├── supabase/migrations/            # Mirall exacte de les migracions per a Supabase CLI
├── docs/                           # Documentació: arquitectura, API, model de dades, assistent, moderació, configuració, ADR i DP
├── .github/workflows/go.yml        # Pipeline CI/CD (tests, Supabase migrations, lint, vulncheck, GHCR)
├── Dockerfile                      # Build multi-stage estàtic sobre distroless nonroot
├── sqlc.yaml                       # Configuració de generació SQL tipada (`sqlc` v1.31.1)
└── .env.example                    # Plantilla completa de variables d'entorn
```

---

## 🚀 Instal·lació i posada en marxa

### Prerequisits

- **Go `1.26+`** (el `go.mod` utilitza `go 1.26.10`)
- **PostgreSQL 15+** (local o instància de Supabase)
- *(Opcional)* **Docker** per executar el contenidor de producció
- *(Opcional)* **`sqlc` `v1.31.1`** només si modifiques consultes SQL o migracions

### 1. Clona el repositori i configura l'entorn

```bash
git clone https://github.com/pes2627q1-22-gei-upc/api-aprop.git
cd api-aprop
cp .env.example .env
```

Edita `.env` amb les credencials de la teva base de dades i dels serveis externs (vegeu la secció [Configuració](#-configuració)).

> 💡 **Mode desenvolupament local sense Firebase:** si el fitxer definit a `FIREBASE_CREDENTIALS_FILE` no existeix, el servidor arrenca igualment sense middleware de validació JWT i identifica l'usuari mitjançant la capçalera HTTP `X-User-ID` (UUID). Les notificacions push i la baixa a Firebase Auth queden desactivades en aquest mode.

### 2. Executa l'API en local

```bash
# Arrenca el servidor HTTP (aplica les migracions automàticament en iniciar)
go run ./cmd/app
```

Per aplicar **només les migracions** i sortir (útil en desplegaments o CI):

```bash
go run ./cmd/app migrate
```

### 3. Executa amb Docker

La imatge [`Dockerfile`](Dockerfile) compila estàticament `./cmd/app` i l'executa sobre `gcr.io/distroless/static-debian12:nonroot`:

```bash
docker build -t api-aprop .
docker run --env-file .env -p 8080:8080 api-aprop
```

---

## ⚙️ Configuració

L'aplicació carrega automàticament `.env` (i cau a `.env.example` si falta alguna clau no definida). La referència completa és a [`.env.example`](.env.example).

### Variables obligatòries

| Variable | Descripció |
|---|---|
| `PORT` | Port HTTP d'escolta (p. ex. `8080`). |
| `DB_HOST`, `DB_PORT`, `DB_USERNAME`, `DB_PASSWORD`, `DB_DATABASE` | Connexió a PostgreSQL / Supabase. |
| `APP_TOKEN`, `GENCAT_EVENTS_URL`, `GENCAT_PAGE_SIZE` | Token, URL i mida de pàgina per a Dades Obertes de la Generalitat. |
| `TALAIA_API_KEY`, `TALAIA_EVENTS_URL` | Clau i URL base per importar esdeveniments astronòmics de Talaia. |
| `GROQ_API_KEYS`, `GROQ_MODEL` | Claus de Groq AI (separades per comes per rotació/failover) i model LLM. |
| `FIREBASE_CREDENTIALS_FILE` | Ruta al JSON de compte de servei de Firebase Admin SDK. |

<details>
<summary><strong>Variables opcionals (CORS, Storage, Traducció, Push, Gemini, Mobilicat, Moderació)</strong></summary>

| Variable | Per defecte | Descripció |
|---|---|---|
| `DB_SSLMODE` | `disable` | Mode SSL de PostgreSQL (`disable`, `require`, `verify-ca`, `verify-full`). |
| `DB_POOL_SIZE` | *(per defecte pgxpool)* | Nombre màxim de connexions del pool. |
| `CORS_ALLOWED_ORIGINS` | *(buit)* | Orígens de navegador permesos separats per comes (el comodí `*` s'ignora). |
| `CORS_ADMIN_ORIGINS` | *(buit)* | Orígens addicionals de la webapp d'administració afegits a CORS. |
| `TEXT_MODERATION` | `ai` | Moderació automàtica de text en esdeveniments no oficials: `ai` (diccionari i, si no troba res, el model de `GROQ_*`/`GEMINI_*`), `lexical` (només diccionari) o `off`. |
| `GEMINI_API_KEY` | *(buit)* | Clau de Google Gemini usada com a còpia de seguretat si fallen totes les claus de Groq. |
| `GEMINI_MODEL` | `gemini-3.8-flash` | Model de Gemini per al *fallback* de l'assistent. |
| `SUPABASE_URL`, `SUPABASE_SECRET_KEY` | *(buit)* | Necessàries per pujar avatars (`avatars`) i cartells (`event-images`). Sense elles respon `503`. |
| `S3_AVATAR_BUCKET` | `avatars` | Nom del bucket privat de fotos de perfil. |
| `S3_EVENT_IMAGE_BUCKET` | `event-images` | Nom del bucket públic de cartells d'esdeveniments. |
| `TRANSLATOR_URL`, `TRANSLATOR_API_KEY` | *(buit)* | Servei extern `POST /translate` per traduir esdeveniments (`?lang=es\|en`). |
| `FIREBASE_WEB_API_KEY` | *(buit)* | Clau web de Firebase per enviar correus a `POST /auth/password-reset` (sense ella: `503`). |
| `PUSH_DISPATCH_INTERVAL` | `30s` | Interval d'enviament del *outbox* de notificacions push (FCM). |
| `MOBILICAT_API_KEY` | *(buit)* | Clau esperada a `X-API-Key` per a `POST /api/v1/congestion/estimate` (sense ella: `503`). |
| `MOBILICAT_CONGESTION_K` | `20` | Constant `K` de la fórmula de congestió `0.1 + 0.9·(1 − e^(−score/K))`. |

</details>

---

## 🔌 Resum d'endpoints

- **Contracte:** totes les claus JSON són en **`kebab-case`** (excepte l'endpoint de Mobilicat) i els errors tenen el format `{"error": "<missatge>"}`.
- **Especificació detallada:** consulteu [`api/openapi.yaml`](api/openapi.yaml) (en cas de discrepància, mana el codi de `internal/handlers/`).
- **Autenticació:** capçalera `Authorization: Bearer <Firebase ID token>` (o `X-User-ID: <UUID>` en local sense fitxer de credencials). Un compte desactivat respon `403 {"error": "account deactivated"}`.

### Exemple ràpid d'ús

```bash
# Llistar esdeveniments actius (en local sense Firebase)
curl "http://localhost:8080/events?pageSize=5&pageNum=0"

# Consultar esdeveniments dins una àrea del mapa
curl "http://localhost:8080/events/map?minLat=41.35&maxLat=41.45&minLng=2.10&maxLng=2.25"

# Enviar una consulta a l'assistent cultural
curl -X POST "http://localhost:8080/assistant/messages" \
  -H "Content-Type: application/json" \
  -H "X-User-ID: 00000000-0000-0000-0000-000000000001" \
  -d '{"text": "concerts a Girona aquest cap de setmana", "by-voice": false}'
```

<details>
<summary><strong>Catàleg complet de grups d'endpoints</strong></summary>

| Grup | Endpoints principals |
|---|---|
| **Autenticació** | `POST /auth/sync` · `POST /auth/password-reset` *(públic)* |
| **Esdeveniments i categories** | `GET /events` · `GET /events/search` · `GET /events/map` *(i `/event/map`)* · `GET /events/recommended` · `GET /events/popular` · `GET /events/{id}` · `POST /events` · `PUT /events/{id}` · `DELETE /events/{id}` · `POST /events/{id}/cancel` · `POST /events/{id}/image` · `GET /categories` · `GET /categories/{id}` |
| **Inscripcions i agenda** | `POST/DELETE/GET /events/{id}/enroll` *(àlies `/signup`)* · `PATCH/GET /events/{id}/enrollment/attendance` · `GET /users/{userId}/events` *(àlies `/signups`)* · `GET /users/{userId}/attended` · `POST /users/me/agenda/export-google` |
| **Valoracions i xat** | `GET/POST /events/{id}/ratings` · `PUT/DELETE /events/{id}/ratings/me` · `POST /events/{id}/creator/ratings` · `PUT/DELETE /events/{id}/creator/ratings/me` · `GET/POST /events/{id}/messages` |
| **Usuaris, social i XP** | `GET /users` · `GET/PATCH/DELETE /users/me` · `POST /users/me/avatar` · `GET /users/me/settings` · `GET /users/me/xp-history` · `GET /users/{id}` · `GET /users/{id}/created-events` · `GET /users/{id}/ratings` · `GET /users/{id}/friends` · `GET /users/me/friend-requests` · `POST /users/{id}/friend-requests` · `POST /users/{id}/friend-requests/{date}/accept\|deny` · `POST /users/{id}/unfriend` · `GET /users/me/blocked` · `POST/DELETE /users/{id}/block` |
| **Preferències (Test)** | `GET /preferences` · `GET /preferences/test` · `GET /preferences/test/status` · `POST /preferences/test/prompted` · `POST /preferences/test` |
| **Notificacions i Push** | `GET /notifications/{id}` · `GET /notifications/user/{id}` · `POST /notifications/{id}/read` · `POST /notifications/user/{id}/read` · `GET /notificationtypes` · `PUT /users/me/devices` · `DELETE /users/me/devices/{token}` |
| **Assistent (IA)** | `POST /assistant/messages` · `GET /assistant/conversation` · `GET /assistant/suggestions` · `POST /assistant/feedback` |
| **Denúncies i Admin (`/admin/*`)** | `POST /reports/users` · `POST /reports/events` · `GET /admin/me` · `GET /admin/events/unofficial` · `GET /admin/events/{id}` · `POST /admin/events/{id}/approve\|withdraw\|image-scan` · `GET /admin/users` · `GET /admin/users/{id}` · `POST /admin/users/{id}/deactivate\|reactivate` · `GET /admin/reports` · `GET /admin/reports/{id}` · `POST /admin/reports/{id}/resolve` |
| **Integració Mobilicat** | `POST /api/v1/congestion/estimate` *(protegit per `X-API-Key`)* |

</details>

---

## 🤖 Assistent cultural (Xatbot)

L'assistent respon consultes en llenguatge natural i recomana exclusivament activitats reals del catàleg mitjançant *function calling* directe sobre el servei, sense servidor extern intermediari.

```mermaid
sequenceDiagram
  participant App as Client (App)
  participant API as api-aprop
  participant LLM as Groq AI / Gemini
  participant DB as PostgreSQL

  App->>API: POST /assistant/messages
  API->>LLM: Chat completion + definició d'eines
  LLM-->>API: tool_calls (search_events / get_event / get_app_help)
  API->>DB: Cerca al catàleg (unaccent + preferències)
  API->>LLM: Resultat real de les eines
  LLM-->>API: Resposta en català
  API->>DB: Desa els dos missatges i recomanacions (R12)
  API-->>App: 201 resposta, criteris interpretats i esdeveniments
```

- **Eines internes:** `search_events`, `get_event` i `get_app_help` (a partir de la guia incrustada de l'aplicació).
- **Resiliència i rendiment:** temps màxim de resposta de **8 s** (NFR `< 10 s`). Si el proveïdor d'IA falla (`502`) o esgota el temps (`504`), no es desa res a la conversa i el client pot reintentar.
- **Integritat (R12):** validat al servei i a la BD — només els missatges de l'assistent interpreten i recomanen, i només els de l'usuari poden ser per veu (`by-voice`).

| Codi HTTP | Motiu |
|---|---|
| `400` | Falta identitat en mode local, cos JSON invàlid o text buit / > 1.000 caràcters. |
| `401` | Usuari de Firebase no sincronitzat encara amb `POST /auth/sync`. |
| `429` | Límit de missatges per minut superat per a l'usuari. |
| `502` | El proveïdor d'IA (Groq / Gemini) no respon correctament. |
| `504` | L'assistent ha superat el temps màxim de 8 s. |

---

## 🧪 Desenvolupament i qualitat

### Proves, format i anàlisi estàtica

```bash
# Format i comprovació estàtica
gofmt -s -w .
go vet ./...

# Execució de proves (unitàries i integració si TEST_POSTGRES_URL està definida)
go test ./...
go test -race -coverprofile=coverage.out ./...

# Compilació del binari
go build -v ./cmd/app
```

### Consultes SQL amb `sqlc`

Totes les consultes SQL es defineixen a `internal/repositories/postgres/queries/*.sql`. No s'escriu SQL directe als repositoris ni s'editen manualment els fitxers generats a `internal/repositories/postgres/sqlc/`.

```bash
# Instal·lació de la versió exacta utilitzada pel projecte
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1

# Regenera el codi tipat després de canviar queries/*.sql o migrations/
sqlc generate
```

### Migracions de base de dades

1. Cada migració s'ha de crear tant a `migrations/0000XX_<nom>.up.sql` (i `.down.sql`) com a `supabase/migrations/YYYYMMDD0000XX_<nom>.sql` amb el **mateix SQL**.
2. Han de ser **idempotents** (`IF NOT EXISTS` / `IF EXISTS`), sense `BEGIN`/`COMMIT`.
3. `TestMigrationsInSyncWithSupabase` i `TestNewMigrationsAreIdempotent` (a `migrations/`) verifiquen aquestes regles automàticament, i la CI comprova l'execució real sobre Supabase local.

### Pipeline CI/CD

El flux [`.github/workflows/go.yml`](.github/workflows/go.yml) valida cada PR cap a `develop` o `main` amb 4 treballs:
- **Tests & Build:** compila `cmd/app` i executa `go test -race` amb un servei real de PostgreSQL 17.
- **Migrations on local Supabase:** aplica `supabase/migrations/` i executa `./aprop-api migrate` dues vegades (incloent-hi recuperació d'estat `dirty`).
- **Lint:** `golangci-lint` v2 (configurat a [`.golangci.yml`](.golangci.yml)).
- **Vulnerabilities:** `govulncheck ./...`.
- **Release (CD):** en etiquetes `v*`, publica la imatge Docker a GHCR i crea la GitHub Release.

---

## 🤝 Contribució i documentació

- **Branques i commits:** crea branques `feature/<nom>` des de `develop` i segueix el format de commit `Tasca #<ID> <Títol>: <descripció>` (o `Issue #<ID> ...`). Les PR van dirigides a `develop` (i les *releases* a `main`).
- **Documentació addicional:**
  - [docs/README.md](docs/README.md) - Índex de tota la documentació.
  - [`docs/architecture.md`](docs/architecture.md) — Arquitectura detallada, fluxos i regles d'enginyeria.
  - [`api/openapi.yaml`](api/openapi.yaml) — Contracte OpenAPI 3.0.3.
  - [`docs/decisions-pendents.md`](docs/decisions-pendents.md) — Registre de decisions tècniques (`DP-NNN`).
  - [`AGENTS.md`](AGENTS.md) — Convencions de desenvolupament i flux de treball de l'equip.

---

## 📄 Context del projecte

Projecte acadèmic desenvolupat per l'equip **FiveGuys** dins l'assignatura **Projecte d'Enginyeria del Software (PES)** de la **Facultat d'Informàtica de Barcelona (FIB–UPC)**. El repositori no inclou un fitxer `LICENSE` separat.
