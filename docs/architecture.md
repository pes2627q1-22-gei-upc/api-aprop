# Arquitectura del backend (`api-aprop`)

## Objectiu i estat

El backend `api-aprop` és una API REST construïda en **Go** que serveix com a punt d'entrada únic per a l'aplicació mòbil Flutter (`frontend-aprop`), la web d'administració i les integracions amb altres equips de PES (com Mobilicat i Talaia).

Seguim una arquitectura en capes inspirada en l'**Arquitectura Hexagonal (Ports i Adaptadors)**:
- El nucli del domini i la lògica de negoci (`services/` i `models/`) són completament independents del transport HTTP i del motor de base de dades.
- Els adaptadors primaris (`handlers/`) gestionen les peticions HTTP mitjançant la llibreria estàndard `net/http` sense frameworks externs (ADR-0001).
- Els adaptadors secundaris (`repositories/` i `clients/`) estan aïllats darrere d'interfícies en Go, facilitant proves unitàries deterministes mitjançant fakes o mocks.

## Diagrama físic i de flux

```mermaid
flowchart TD
  subgraph Clients
    APP[App Mòbil Flutter]
    WEB[Web Administració]
    EXT[Equips PES: Mobilicat / Talaia]
  end

  subgraph api-aprop [Backend api-aprop]
    ROUTER[internal/router<br/>http.ServeMux + authMiddleware]
    HANDLERS[internal/handlers<br/>event, assistant, auth, signup]
    SERVICES[internal/services<br/>event, assistant, auth, signup]
    REPOS[internal/repositories/postgres<br/>sqlc + pgxpool]
    CLIENTS[internal/clients<br/>gencat, groq, firebase, mcp, translate, google calendar]
  end

  subgraph Persistència i Externs
    SUPABASE[(Supabase PostgreSQL 15+<br/>RLS + Migracions)]
    FIREBASE[Firebase Auth Service]
    GENCAT[Dades Obertes Gencat]
    GROQ[Groq AI API]
    TRANSLATOR[Servei de traducció]
    GCAL[Google Calendar API]
    MCP[mcp-aprop<br/>cmd/mcp]
  end

  APP -->|HTTP REST / JSON| ROUTER
  WEB -->|HTTP REST / JSON| ROUTER
  EXT -->|HTTP REST / JSON| ROUTER

  ROUTER --> HANDLERS
  HANDLERS --> SERVICES
  SERVICES --> REPOS
  SERVICES --> CLIENTS

  REPOS -->|pgxpool| SUPABASE
  CLIENTS -->|HTTPS| FIREBASE
  CLIENTS -->|HTTPS| GENCAT
  CLIENTS -->|HTTPS| GROQ
  CLIENTS -->|HTTPS| TRANSLATOR
  CLIENTS -->|HTTPS| GCAL
  CLIENTS -->|Streamable HTTP /mcp| MCP
  MCP -->|pgxpool| SUPABASE
```

## Responsabilitats i estructura de paquets

| Ubicació | Responsabilitat |
|---|---|
| `cmd/app/main.go` | Punt d'entrada de l'API. Carrega configuració (`.env`), connecta amb Supabase, executa migracions, instancia i injecta dependències, i inicia el servidor HTTP. |
| `cmd/mcp/main.go` | Servidor MCP independent que exposa el catàleg d'esdeveniments com a eines MCP (Streamable HTTP a `/mcp`) per al xatbot. |
| `internal/router/` | Multiplexor de rutes HTTP (`http.ServeMux`). Aplica CORS, `authMiddleware` i el límit de peticions per usuari (en aquest ordre) i registra els handlers de l'aplicació. |
| `internal/middleware/auth_middleware/` | Middleware d'autenticació que valida els tokens JWT de Firebase Auth i injecta el context d'usuari a la petició. |
| `internal/middleware/admin_middleware/` | `RequireAdmin` del grup `/admin/*` (webapp d'administració, US #332): després del middleware de Firebase, només deixa passar usuaris amb `Users.IsAdmin` i el compte `Active` (`401`/`403`) i desa el moderador al context. `router.NewAdminGroup` registra els handlers d'administració en un mux propi que només és accessible a través d'aquest middleware. |
| `internal/middleware/cors_middleware/` | Política CORS: només els orígens de `CORS_ALLOWED_ORIGINS` més els de la webapp d'administració (`CORS_ADMIN_ORIGINS`); sense cap origen configurat no se'n permet cap i el comodí `*` s'ignora (DP-063). Embolcalla el middleware d'autenticació perquè el *preflight* no porta token. |
| `internal/middleware/rate_limit_middleware/` | Límit de peticions (issue #290): *token bucket* en memòria per clau amb `golang.org/x/time/rate`; en exhaurir-lo respon `429` amb `Retry-After` sense arribar al handler. Tres capes a `cmd/app/main.go`: **per IP** a tot el servidor, abans de validar el token (100 de cop, 300/min); **per usuari** (UID de Firebase) dins el router, després de l'autenticació i dins CORS (20 de cop, 120/min), amb límits propis per a `POST /assistant/messages` (Groq, 3 de cop, 6/min) i `POST /auth/sync` (5 de cop, 5/min), i un de compartit per a `POST /events` i `PUT /events/{id}`, que revisen el text amb Groq (5 de cop, 6/min); i **per IP** a `POST /auth/password-reset` (5 de cop, 1/min). `RATE_LIMIT=off` el desactiva i `RATE_LIMIT_TRUST_PROXY=true` agafa la IP de l'última entrada de `X-Forwarded-For` (DP-071). |
| `internal/middleware/security_headers_middleware/` | Capçaleres de seguretat a **totes** les respostes (embolcalla el mux sencer a `cmd/app/main.go`): `X-Content-Type-Options: nosniff`, `Cache-Control: no-store` (per defecte; un handler el pot sobreescriure), `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'`, `X-Frame-Options: DENY` i `Referrer-Policy: no-referrer` (DP-062). |
| `internal/handlers/requester/` | Identifica qui fa la petició: `requester.ID` tradueix el UID de Firebase del context a l'UUID de la BD amb `auth_service.ResolveUserID` (sense middleware, llegeix l'UUID de `X-User-ID`). Sense identitat respon `401`; si el compte no ha fet `POST /auth/sync`, `401 user not registered`. Tots els handlers l'han de fer servir; els serveis reben sempre l'UUID. |
| `internal/handlers/<x>_handler/` | Adaptadors HTTP: parsegen peticions, validen formats d'entrada, invoquen el servei corresponent i serialitzen la resposta JSON utilitzant `handlers/response`. |
| `internal/services/<x>_service/` | Lògica de negoci de l'aplicació. Defineixen la seva interfície (`interface.go`) i orquestren repositoris i clients externs. |
| `internal/repositories/<x>_repository/` | Interfícies que defineixen les operacions de persistència de dades requerides pels serveis. |
| `internal/repositories/postgres/` | Implementació de la persistència en PostgreSQL (Supabase) utilitzant consultes tipades generades per `sqlc`. |
| `internal/clients/<x>_client/` | Clients HTTP per consumir serveis externs (`gencat_client`, `groq_client`, `firebase_client`, `mcp_client`, `translate_client`, `google_calendar_client`), cadascun darrere d'una interfície (`interface.go`). |
| `internal/models/<x>_model/` | Structs del domini amb tags de serialització JSON en kebab-case (`start-date`, `place-id`, etc.). `user_model.NormalizeID` / `ParseID` són l'única validació i conversió d'IDs d'usuari (UUID canònic). |
| `internal/drivers/postgres_driver/` | Configuració del pool de connexions amb PostgreSQL mitjançant `pgxpool`. |
| `supabase/migrations/` | Migracions oficials versionades de l'esquema de Supabase (amb suport per a Row Level Security). |
| `migrations/` | Migracions SQL incrustades (`embed.FS`) que s'apliquen automàticament en iniciar `cmd/app`. |

## Flux de dades d'una petició

```text
Petició HTTP (ex: GET /events/map)
       │
       ▼
security headers + límit per IP (cmd/app/main.go)
       │
       ▼
internal/router (CORS → authMiddleware → límit per usuari)
       │
       ▼
internal/handlers/event_handler.ListMapEvents
       │ (valida query params i context)
       ▼
internal/services/event_service.ListMapEvents
       │ (aplica regles de negoci i filtratge)
       ▼
internal/repositories/postgres.ListMapEvents
       │ (executa query SQL via sqlc sobre pgxpool)
       ▼
Base de Dades (Supabase PostgreSQL)
```

## Principis de disseny i regles d'enginyeria

1. **Sense framework web:** Només `net/http` estàndard amb el routing millorat de Go 1.22+ (`mux.HandleFunc("GET /events/{id}", ...)`).
2. **Contracte de JSON en kebab-case:** Totes les respostes i cossos de petició utilitzen claus en kebab-case (`start-date`, `tickets-url`, `is-closed`), d'acord amb el contracte establert amb el frontend.
3. **Respostes i errors estandarditzats:** El paquet `internal/handlers/response` centralitza l'enviament de respostes JSON d'èxit i missatges d'error coherents.
4. **Resiliència davant serveis externs:** Si un servei com Groq AI o Gencat cau, només es veu afectada la funcionalitat dependent (amb un codi 502/504), mantenint operatiu el catàleg i la navegació d'esdeveniments.
5. **Transaccions per a operacions compostes:** Quan una operació modifica més d'una taula o requereix consistència transaccional (com inscripcions amb decrement de places o tests de preferències), s'ha d'executar dins d'un bloc de transacció `pgx.Tx`.
6. **Aïllament de claus i secrets:** Les claus privades (credencials de servei de Firebase, claus de Groq AI, credencials de BD) només resideixen al backend a través de variables d'entorn (`.env`).
7. **Regles per a les migracions:** una migració pot quedar aplicada però no registrada (caiguda, aplicació manual), així que ha de poder repetir-se sense error.
   - Escriu-les idempotents: `IF NOT EXISTS` / `IF EXISTS` a tot `CREATE`, `ADD COLUMN` i `DROP` (des de la 000020 ho força `TestNewMigrationsAreIdempotent`).
   - Una sola cosa per fitxer i sense `BEGIN`/`COMMIT`, `CONCURRENTLY` ni `VACUUM`: així, si falla, Postgres la desfà sencera i l'API es recupera sola de l'estat `dirty`.
   - Cada migració va a `migrations/` **i** a `supabase/migrations/` amb el mateix SQL (ho comprova la CI).
   - No apliquis canvis d'esquema a mà fora de `migrations/`.
   - `api migrate` només migra i surt (la CI l'usa; a Render servirà com a `preDeployCommand` si el pla ho permet).
