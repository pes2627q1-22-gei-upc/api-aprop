# Instruccions per als assistents de codi — AProp! (backend)

AProp! és la plataforma de FiveGuys (PES, FIB–UPC) per descobrir i planificar activitats culturals a Catalunya
a partir de les Dades Obertes de la Generalitat. Aquest repositori és l'**API backend en Go** (`api-aprop`).
El client mòbil Flutter és a `../frontend-aprop` (amb el seu propi `AGENTS.md`).

## Abans de començar

1. Llegeix `docs/README.md` (índex) i només els documents que la tasca necessiti. Per a codi i disseny,
   comença per `docs/architecture.md`.
2. Consulta `docs/decisions-pendents.md` abans de tocar el que hi estigui relacionat.
3. Si la documentació i el codi discrepen, **mana el codi**; corregeix la documentació en el mateix canvi.

## Límit d'acció (regla de l'equip)

- **Revisió humana obligatòria:** cap assistent no fa `git commit`, `git push`, merge ni tag sense una
  confirmació explícita en aquell mateix torn. Proposa el missatge (`Tasca #<ref> <Títol>: <descripció>`) i
  deixa els canvis per revisar.
- Indica sempre què has modificat i què has pogut verificar. No presentis com a acabat el que no ho està.
- **Decisions pendents:** si fas un canvi sense estar-ne segur (requisit ambigu, contracte inexistent,
  dependència nova, valor deduït), registra'l a `docs/decisions-pendents.md` (DP-NNN), marca el codi amb
  `TODO(DP-NNN)` i digues-ho a la resposta.
- Mai `git add -A` ni `git add .`: afegeix els fitxers un per un i revisa `git diff --cached --stat`
  (cap `.env`, clau ni fitxer generat). No treballis a `master` ni a `develop`: usa `feature/<nom>`.

## Stack

- **Go 1.26** amb `net/http` (`http.ServeMux`, patrons `MÈTODE /ruta/{param}`). Sense framework web (ADR-0001).
- **Base de dades:** Supabase (PostgreSQL 15+) amb RLS (ADR-0004). Driver `pgx/v5`.
- **SQL:** `sqlc` v1.31.1 (`sqlc.yaml`, `internal/repositories/postgres/queries/*.sql`).
- **Migracions:** `migrations/` (incrustades amb `embed.FS`) i `supabase/migrations/` amb el mateix SQL.
- **IA:** Groq amb *tool calling* directe i Gemini de reserva (ADR-0006, ADR-0007). **No hi ha servidor MCP.**
- **Autenticació i push:** Firebase Auth i FCM. **Fitxers:** Supabase Storage. **Dades:** Gencat, Talaia.
- **Un sol binari:** `cmd/app`. Imatge Docker `distroless`.

## Ordres habituals

```bash
go run ./cmd/app            # servidor API
go run ./cmd/app migrate    # només migra i surt
gofmt -s -w . && go vet ./...
go test ./...               # amb TEST_POSTGRES_URL s'executen les proves d'integració
go test -v -race ./...
sqlc generate               # OBLIGATORI en canviar queries/*.sql o migracions
docker build -t api-aprop . && docker run --env-file .env -p 8080:8080 api-aprop
```

## Arquitectura i codi

Detall a `docs/architecture.md`. Resum:

- `cmd/app/main.go`: configuració, connexió, migracions, cablejat, tasques periòdiques i servidor.
- `internal/router/`: registre de rutes; `NewAdminGroup` protegeix `/admin/*` amb `RequireAdmin`.
- `internal/handlers/<x>_handler/`: només transport HTTP, validació d'entrada i resposta amb `handlers/response`.
  Identifiquen l'usuari amb `requester.ID`; els serveis reben sempre l'UUID.
- `internal/services/<x>_service/`: lògica de negoci darrere d'`interface.go`; no depenen d'HTTP.
- `internal/repositories/<x>_repository/` (ports) i `internal/repositories/postgres/` (adaptadors).
- `internal/clients/<x>_client/`: serveis externs darrere d'interfícies.
- `internal/models/<x>_model/`: models purs amb JSON en **kebab-case**.

Regles:

- **JSON en kebab-case** (`start-date`, `place-id`). Única excepció: Mobilicat, en *snake_case*.
- **SQL només amb `sqlc`:** mai SQL inline als repositoris ni edicions a mà de `sqlc/*.go`. Si una migració crea
  un `TYPE` dins un bloc `DO $$`, declara'l també a `internal/repositories/postgres/sqlc_schema_compat.sql`.
- **Transaccions** (`pgx.Tx`) quan una operació modifica diverses taules o files correlacionades.
- **Errors** embolicats (`fmt.Errorf("...: %w", err)`) i `context.Context` com a primer paràmetre als repositoris
  i a les crides externes.
- **Migracions idempotents** (`IF [NOT] EXISTS`), una sola cosa per fitxer, sense `BEGIN`/`COMMIT`; a `migrations/`
  **i** a `supabase/migrations/`.
- Codi i identificadors en anglès; termes de domini segons `docs/glossary.md`.
- Una funcionalitat que depèn d'un servei extern ha de fallar de manera aïllada (la resta de l'API segueix).

## Documentació

- En català. Una sola font: si una dada ja existeix en un altre fitxer, enllaça-la.
- Canvia `docs/` en el mateix canvi que el comportament que descriu (endpoints, variables d'entorn, taules).
- Un canvi d'arquitectura demana un ADR nou a `docs/decisions/`; no reescriguis un ADR acceptat.
- El que no es pot confirmar es marca `TODO(confirmar)`; no t'inventis dades del projecte.
- `AGENTS.md` ha de tenir menys de 150 línies: edita'l només quan canviï una regla, no per afegir-hi l'estat.
