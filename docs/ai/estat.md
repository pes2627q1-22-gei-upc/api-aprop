# Estat viu del Backend (`api-aprop`)

> **Quan llegir-ho:** sempre a l'inici d'una sessió de treball i en passar el relleu a un altre membre o assistent.
> S'actualitza a cada canvi significatiu d'estat.

## Sprint

- **Fase:** Sprint 1 (MVP)
- **Període:** 05/10/2026 – 28/10/2026
- **Objectiu:** Posada en marxa de la infraestructura base, ingesta de dades reals de la Generalitat, visualització d'esdeveniments (llista i mapa), registre/autenticació d'usuaris, inscripció bàsica a activitats i assistent cultural amb IA.

## En curs

| Taiga | Història / Tasca | Repo | Branca | Responsable | Estat |
|---|---|---|---|---|---|
| **#338 / #339 i #42 / #175** | Moderació d'usuaris: estat `Deactivated` (migració 000037), `GET /admin/users`, `GET /admin/users/{id}`, `POST /admin/users/{id}/deactivate` (denúncia d'ofici, R6/R7/R14, retirada dels no oficials i Firebase deshabilitat), `POST /admin/users/{id}/reactivate`, `POST /admin/reports/{id}/resolve` i `403 account deactivated` a tota l'API | `api-aprop` | `feature/user-moderation-339-175` | Arnau Serra | Implementat amb tests unitaris i d'integració contra PostgreSQL 16 local; Firebase (deshabilitar/revocar) no provat contra el projecte real; depèn de les PR de #333, #173/#177, #336/#176 i #328/#330; PR oberta a `develop` (DP-059 oberta) |
| **#306 / #328 i #307 / #330** | Alertes de contingut il·lícit: columnes d'alerta a `UnofficialEvents` (migració 000036), filtre lèxic del títol i la descripció en crear/editar i *backfill* a l'arrencada (`TEXT_MODERATION`), llista prioritària `GET /admin/events/unofficial?flagged=true` i `POST /admin/events/{id}/image-scan` amb el resultat de nsfwjs de la webapp | `api-aprop` | `feature/content-moderation-328-330` | Arnau Serra | Implementat amb tests unitaris i d'integració contra PostgreSQL 16 local; depèn de les PR de #333, #173/#177 i #336/#176; PR oberta a `develop` (DP-058 oberta) |
| **#335 / #336 i #43 / #176** | Backlog de no oficials: `ReviewStatus` (migració 000035), `GET /admin/events/unofficial`, `GET /admin/events/{id}`, `POST /admin/events/{id}/approve` i `POST /admin/events/{id}/withdraw` amb denúncia d'ofici (R7, R14, R15) i notificació als inscrits | `api-aprop` | `feature/unofficial-review-336-176` | Arnau Serra | Implementat amb tests unitaris i d'integració contra PostgreSQL 16 local; depèn de les PR de #333 i #173/#177; PR oberta a `develop` (DP-057 oberta) |
| **#41 / #173 i #44 / #177** | Denúncies: taula `Reports` (migració 000034, R14/R15 amb `CHECK`), `POST /reports/users`, `POST /reports/events`, `GET /admin/reports` (filtres i paginació) i `GET /admin/reports/{id}` | `api-aprop` | `feature/reports-173-177` | Arnau Serra | Implementat amb tests unitaris i d'integració contra PostgreSQL 16 local; depèn de la PR de #333; PR oberta a `develop` (DP-056 oberta) |
| **#332 / #333** | Accés restringit de moderadors: `Users.IsAdmin` (migració 000033), middleware `RequireAdmin` per a `/admin/*`, `GET /admin/me` i `CORS_ADMIN_ORIGINS` per a la webapp | `api-aprop` | `feature/admin-access-333` | Arnau Serra | Implementat amb tests unitaris; migració i consulta provades contra PostgreSQL 16 local (test d'integració); PR oberta a `develop` (DP-055 oberta) |
| **#30 / #154** | Repetir el test d'interessos: substitució transaccional R1 a `POST /preferences/test`, nou `GET /preferences/test/status` i selecció diversa amb imatges a `GET /preferences/test` | `api-aprop` | `feature/interest-test-retake-30` | Wenqiang He | Implementat amb tests unitaris i consultes generades amb `sqlc`; pendent de proves d'integració contra PostgreSQL/Supabase (DP-044 oberta) |
| **#275** | Configuració de Firebase + notificacions push (part backend): `PUT`/`DELETE /users/me/devices`, `push-enabled` a `PATCH /users/me` i outbox (`Notifications.PushedAt`) que envia cada notificació de la bústia amb FCM | `api-aprop` | `feature/push-notifications` | Arnau Serra | Implementat amb tests unitaris; credencials i API FCM V1 verificades contra Firebase (resposta `NotRegistered` a un token fals); migració 000027 i SQL no provats contra BD; lliurament a un mòbil real pendent del frontend (DP-050 oberta) |
| **#28** | Canviar idioma (part backend): `Settings.Language` (`ca`/`es`/`en`), `?lang=` als endpoints d'esdeveniments i traducció automàtica (`TRANSLATOR_URL`) amb cau a `EventTranslations` (`title`, `subtitle`, `description`, `schedule`, `tickets`, `url-names`) | `api-aprop` | `feature/change-language-28` | Wenqiang He | PR oberta #74 cap a `develop`, actualitzada amb els camps demanats a la revisió i sincronitzada amb `develop` (pendent de re-provar migració 000022 actualitzada contra PostgreSQL/Supabase; DP-043 oberta) |
| **#247** | Restringir accés fotos de perfil: bucket privat `avatars` a Supabase Storage i URLs signades a totes les respostes amb `profile-picture` | `api-aprop` | `feature/restringir-fotos-perfil` | Arnau Serra | Implementat amb tests unitaris; no provat contra Supabase Storage real; migració 000025; pendent de PR a `develop` (DP-045 oberta) |
| **#147** | Xat d'esdeveniment: migració `EventMessages` (R1) i `GET`/`POST /events/{id}/messages` amb inscripció obligatòria (R11) | `api-aprop` | `feature/xat-esdeveniment` | Arnau Serra | Implementat amb tests unitaris; migració 000019 i SQL no provats contra BD; PR oberta a `develop` (DP-040 oberta) |
| **#180** | Cancel·lar esdeveniment: `POST /events/{id}/cancel` amb autoria, estat `Cancelled` i notificacions de cancel·lació als inscrits | `api-aprop` | `feature/cancellar-esdeveniment` | Arnau Serra | Implementat amb tests unitaris; migració 000020 i SQL no provats contra BD; PR oberta a `develop` (DP-041 oberta) |
| **#108** | Usuaris bloquejats (part backend): `POST`/`DELETE /users/{id}/block` i `GET /users/me/blocked`, eliminant l'amistat | `api-aprop` | `feature/usuaris-bloquejats` | Arnau Serra | Implementat amb tests unitaris; migració 000021 i SQL no provats contra BD; pantalla (fig. 19) pendent al frontend; PR oberta a `develop` (DP-042 oberta) |
| **#118** | Recuperar contrasenya (part backend): `POST /auth/password-reset` amb correu o nom d'usuari | `api-aprop` | `feature/recuperar-contrasenya` | Arnau Serra | Implementat amb tests unitaris; enviament real no provat (cal `FIREBASE_WEB_API_KEY`); part frontend pendent (DP-039 oberta) |
| **#188** | Endpoint `PUT /events/{id}`: autoria, tipus `NoOficial`, estat actiu i R5 | `api-aprop` | `feature/modificar-esdeveniment` | Arnau Serra | Implementat amb tests unitaris; migració 000018 i SQL no provats contra BD; pendent de PR a `develop` (DP-038 oberta) |
| **#161** | Endpoint `GET /users?q=<query>` paginat, filtrant bloquejos i comptes desactivats | `api-aprop` | `feature/cercar-usuaris` | Arnau Serra | Implementat amb tests unitaris; SQL no provat contra BD; pendent de PR a `develop` (DP-037 oberta) |
| **#51** | Llista d'esdeveniments recomanats (`GET /events/recommended` amb puntuació i paginació a SQL `recommendations.sql`) | `api-aprop` | `feature/recommended-events` | Wenqiang He | PR oberta #60 cap a `develop`, pendent de revisió i prova contra Supabase (`DP-034` oberta) |
| **#112** | Endpoints per a Mobilicat: `POST /api/v1/congestion/estimate` (API key, snake_case) | `api-aprop` | `feature/mobilicat-endpoints` | Arnau Serra | Implementat i provat amb tests unitaris; SQL no provat contra BD; pendent de PR a `develop` (DP-032 oberta) |
| **#116** | Endpoint `DELETE /users/me`: esborrat transaccional RGPD i baixa a Firebase Auth | `api-aprop` | `feature/delete-users` | Arnau Serra | Implementat amb tests unitaris; SQL no provat contra BD; PR a `develop` (DP-031 oberta) |
| **#209** | Guanyar experiència: `xp_gains`, XPService i premis per accions | `api-aprop` | `feature/xp-gains-209` | Wenqiang He | Premis atòmics amb les accions i deduplicats per entitat; test d'interessos només premia la primera compleció; migració/SQL pendent de verificar contra PostgreSQL; punts i llindars provisionals (DP-051) |
| **#213** | Nivell, XP total, llindars i 5 insignies a `GET /users/me` i `GET /users/{id}` | `api-aprop` | `feature/xp-profile-213` | Wenqiang He | Implementat amb tests de handler i de servei; calcula XP/nivell (1..5 per posició) i insígnies des de `xp_service` i les columnes `users.experience`/`users.level` ja no es llegeixen per als perfils (sense files d'XP o si falla el càlcul: fallback a nivell 1 i 0 XP, DP-053); llindars provisionals (DP-051); no provat contra PostgreSQL |
| **#217** | Personalitzar perfil segons nivell (US #67): `Users.ActiveBadge` desa el número de posició 1..5 (sense FK a `levels`, DP-054), `active-badge` a `PATCH /users/me` (`null` el treu) valida contra `CurrentLevel.Number` i `active-badge` a `GET /users/me` i `GET /users/{id}` | `api-aprop` | `feature/level-badge-217` | Wenqiang He | Rebase sobre #209/#213 resolt; tests unitaris; migració 000030 i SQL pendents de verificar contra PostgreSQL/Supabase |
| **#246** | Unificar la identificació de l'usuari (Firebase UID → UUID) i els helpers d'IDs | `api-aprop` | `feature/unificar-usuari` | Arnau Serra | Pendent de PR a `develop` (DP-011 segueix oberta per a notificacions) |
| **#236** | Correccions dels endpoints d'esdeveniments (llistat, mapa, modificació, imatge, recomanats) | `api-aprop` | `Fix-esdeveniments` | Arnau Serra | PR oberta a `develop`, pendent de revisió (DP-026 oberta) |
| **#228** | Adaptar i estructurar la documentació al backend | `api-aprop` | `documentation` | Wenqiang He | Documentació sincronitzada, adaptada a Go/Supabase i en revisió |
| **#184** | `POST /events/{id}/ratings` i `GET /events/{id}/enrollment/attendance` (R8/R9/R10, US #48 Valorar esdeveniment); reutilitza `EventRatings`, sense migració nova | `api-aprop` | `feature/event-rating` | Wenqiang He | PR oberta #59 cap a `develop`, pendent de prova contra BD real (DP-033 oberta) |
| **#226** | Endpoints test d'interessos (US #27) | `api-aprop` | `feature/interest-test` | Wenqiang He | Branca creada, taules llestes al model de Supabase |
| **#186** | Endpoint `DELETE /events/{id}/enroll` (US #49) | `api-aprop` | `develop` | Wenqiang He | Assignada al Sprint 1 per completar el cicle d'inscripcions |
| **#165** | Endpoints de consulta de perfil (US #36) | `api-aprop` | `develop` | Wenqiang He | Assignada al Sprint 1 |
| **#119** | Endpoint edició de perfil (US #12) | `api-aprop` | `develop` | Wenqiang He | Assignada al Sprint 1 |

## Fet recentment (Sprint 1)

- **Release v1.0.0 (MVP):** Preparació de la primera release v1.0.0 del backend (`api-aprop`) cap a `main` amb el pipeline complet de CI/CD (validació de PRs, comprovació de build de binaris `cmd/app` i `cmd/mcp`, execució de tests, linting, anàlisi de vulnerabilitats i publicació d'imatge Docker a GHCR + GitHub Release en etiquetes `v*`).
- **#224 (Tasca Tancada):** Migració de base de dades PostgreSQL a Supabase amb migracions versionades (000001 a 000005) i Row Level Security (RLS) habilitat. Col·lecció Postman configurada.
- **#225 (Tasca Tancada):** Reimplementació del xatbot assistent amb Groq AI (tool calling) integrat amb el servidor MCP (`cmd/mcp`).
- **#78 / #80 (Tasques Tancades):** Integració d'endpoints per al mapa d'esdeveniments (`GET /events/map` i `GET /event/map`).
- **#88:** Backend per al filtratge d'esdeveniments i consulta de categories (`GET /categories`).
- **#7:** Sincronització d'usuaris entre Firebase Auth i Supabase (`POST /auth/sync`).
- **#221:** Endpoints de consulta del calendari / inscripció a esdeveniments (`POST /events/{id}/signup`, `GET /users/{userId}/events`).

## Propers passos

1. Revisar els canvis de la tasca **#51** (`feature/recommended-events`) i validar la consulta de `recommendations.sql` i els supòsits de `DP-034` contra Supabase.
2. Finalitzar la branca `documentation` i preparar el commit per a revisió.
3. Iniciar la implementació de la tasca **#226** a la branca `feature/interest-test` (endpoints per al test de 25 preguntes i càlcul de pesos de categories a `UserPreferences`).
