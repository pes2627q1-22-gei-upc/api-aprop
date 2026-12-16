# 40 · API i serveis

> **Quan llegir-ho:** en crear o consumir un endpoint, en integrar un servei extern o en tractar amb
> Talaia/Mobilicat. El contracte real és el codi del backend: si hi ha discrepància, mana el codi
> (`cmd/app/main.go`, `internal/router/router.go`, `internal/handlers/*`).
> **Font:** `incepcio-2.pdf` §9.5, §11 i l'estat real de `api-aprop@develop`.

## Endpoints existents (backend `develop`)

Totes les respostes i cossos de petició utilitzen claus JSON en **kebab-case**.

**Límit de peticions (issue #290, `rate_limit_middleware`, DP-071):** qualsevol endpoint pot respondre `429` amb
`Retry-After` (segons) i `{"error": "too many requests, try again later"}`, sense arribar al handler. Per usuari (UID de
Firebase): 20 peticions de cop i després 120/min; `POST /assistant/messages` 3 de cop i 6/min (cada missatge crida Groq);
`POST /auth/sync` 5 de cop i 5/min; `POST /events` i `PUT /events/{id}` junts (revisen el text amb Groq) 5 de cop i
6/min. Per IP, abans de validar el token: 100 de cop i 300/min a totes les peticions, i
`POST /auth/password-reset` 5 de cop i 1/min. Comptadors en memòria per instància. `RATE_LIMIT=off` el desactiva;
darrere d'un proxy invers cal `RATE_LIMIT_TRUST_PROXY=true`.

### Esdeveniments i Categories (`event_handler`)
| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `GET /events` | `EventHandler.ListEvents` | Llistat d'esdeveniments amb filtres per categoria, dates i cerca | Implementat |
| `GET /events/recommended` | `EventHandler.GetRecommendedEvents` | Llistat paginat d'esdeveniments actius recomanats amb puntuació i paginació a SQL (`recommendations.sql`) | Implementat (DP-036) |
| `GET /events/{id}` | `EventHandler.GetEvent` | Detall complet d'un esdeveniment per ID (inclou `creator-name` i `creator-reliability` per als no oficials, `null` als oficials o sense valoracions; els llistats d'esdeveniments també els inclouen, issue #391) | Implementat |
| `POST /events` | `EventHandler.CreateEvent` | Creació d'esdeveniments no oficials | Implementat |
| `PUT /events/{id}` | `EventHandler.UpdateEvent` | Modificació d'un esdeveniment no oficial: només el creador (`403` si no ho és o si és oficial), només si l'estat és `Active` (`409` si no, p. ex. `Withdrawn`) i complint R5 contra la data de creació (`400`) | Implementat (DP-038) |
| `DELETE /events/{id}` | `EventHandler.DeleteEvent` | Esborrat d'un esdeveniment no oficial i de les dades que en depenen (només el creador; 204) | Implementat |
| `POST /events/{id}/cancel` | `EventHandler.CancelEvent` | Cancel·lació d'un esdeveniment no oficial: només el creador (`403`). En una transacció, l'estat passa d'`Active` a `Cancelled` i cada inscrit (excepte el creador) rep una notificació `Cancelacio` («<títol> s'ha cancel·lat.»). `200` amb `{event-id, state, notified-users}`; `409` si ja no és actiu o ja ha acabat; `404` si no existeix. Després, `PUT /events/{id}` respon `409` | Implementat (Tasca #180, DP-041) |
| `GET /events/map` | `EventHandler.ListMapEvents` | Esdeveniments amb coordenades i metadades bàsiques per al mapa | Implementat |
| `GET /categories` | `EventHandler.GetCategories` | Llistat de totes les categories del catàleg | Implementat |
| `GET /categories/{id}` | `EventHandler.GetCategory` | Detall d'una categoria específica | Implementat |

### Inscripcions i Agenda (`signup_handler`)
| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `POST /events/{id}/signup` | `SignUpHandler.SignUp` | Inscripció d'un usuari a un esdeveniment | Implementat |
| `GET /users/{userId}/events` | `SignUpHandler.ListUserEvents` | Consulta de les activitats a les quals s'ha apuntat l'usuari (Agenda) | Implementat |
| `POST /users/me/agenda/export-google` | `AgendaHandler.ExportGoogle` | Exporta a Google Calendar les activitats futures no marcades (`exportadaGoogle`). Cos `{"access-token"}`; `200` `{"exported","skipped","failed"}`; `400` cos/token invàlid; `401` sense sessió o `google token rejected`; `502` si la primera crida a Google falla | Implementat (US #57, Tasca #200, DP-052) |

### Valoracions (`rating_handler`)
| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `POST /events/{id}/ratings` | `RatingHandler.Rate` | Valora un esdeveniment assistit (1–5; R9/R10) | Implementat (`feature/event-rating`, DP-033) |
| `PUT /events/{id}/ratings/me` | `RatingHandler.UpdateMine` | Modifica la meva valoració (cos `{"score":1..5}`; `200` amb la valoració; `400`/`401`; `404` si no existeix l'esdeveniment o la valoració) | Implementat (Tasca #205, DP-036) |
| `DELETE /events/{id}/ratings/me` | `RatingHandler.DeleteMine` | Elimina la meva valoració (`204`; `401`; `404` si no existeix l'esdeveniment o la valoració). `Users.Rating` (fiabilitat) es recalcula amb el trigger d'`EventRatings` | Implementat (Tasca #205, DP-036) |
| `GET /events/{id}/enrollment/attendance` | `RatingHandler.HasAttended` | Consulta si l'usuari autenticat ha confirmat l'assistència (`has-attended`, R10) | Implementat (`feature/event-rating`, DP-033) |

### Xat d'esdeveniment (`message_handler`)
| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `GET /events/{id}/messages?pageNum=<n>&pageSize=<n>` | `MessageHandler.ListMessages` | Missatges del xat de l'esdeveniment, del més nou al més antic, amb l'autor (`user-id`, `username`, `name`, `profile-picture`). Només per als inscrits (R11, `403`). Resposta `{event-id, total, page-num, page-size, messages: [...]}`; `pageNum` des de 0, `pageSize` 50 per defecte i màxim 100 (`400` si no); `404` si l'esdeveniment no existeix | Implementat (Tasca #147, DP-040) |
| `POST /events/{id}/messages` | `MessageHandler.SendMessage` | Envia un missatge (cos `{"text": "..."}`, retallat, 1–1000 caràcters). R11: l'autor ha d'estar inscrit (`403`). `201` amb el missatge; `400`/`401`/`404`; `409` si el mateix usuari n'envia dos en el mateix instant (clau R1). Taula `EventMessages` (migració 000019); el text es desa comprimit amb DEFLATE quan ocupa menys (`bytea` amb byte de format) | Implementat (Tasca #147, DP-040) |

### Preferències i test d'interessos (`preference_handler`)
| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `GET /preferences/test` | `PreferenceHandler.GetQuestions` | Fins a 25 esdeveniments amb títol i imatges no buits, diversificats per categoria (round-robin per primera categoria) i en ordre aleatori; categories en format brut (`agenda:categories/...`) | Implementat (Tasca #154, DP-044) |
| `GET /preferences/test/status` | `PreferenceHandler.GetTestStatus` | Estat del test de l'usuari autenticat: `200 {"completed": bool, "date-taken": <RFC3339 UTC \| null>}` | Implementat (Tasca #154, DP-044) |
| `POST /preferences/test` | `PreferenceHandler.SubmitTest` | Substitució idempotent (R1: un sol `TestInteressos` actiu per usuari): dins la mateixa transacció elimina `PreferenceTestChoices` i `PreferenceTests` previs, desa el nou test i recalcula des de zero els pesos a `UserPreferences`. Repetible indefinidament | Implementat (Tasca #154, DP-044) |
| `GET /preferences` | `PreferenceHandler.GetUserPreferences` | Pesos actuals de preferència per categoria de l'usuari autenticat | Implementat |

### Assistent Virtual i Xatbot (`assistant_handler`)
| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `POST /assistant/messages` | `AssistantHandler.SendMessage` | Envia un missatge a l'assistent; orquestra Groq AI i eines MCP per retornar resposta i recomanacions. `429` + `Retry-After` a partir del 4t missatge de cop (després 6/min, issue #290); el servei a més en limita 20/min | Implementat |
| `GET /assistant/conversation` | `AssistantHandler.GetConversation` | Recupera l'historial de la conversa activa de l'usuari | Implementat |

### Autenticació i Usuaris (`auth_handler`)
| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `POST /auth/sync` | `AuthHandler.Sync` | Sincronitza l'usuari autenticat amb Firebase a la taula d'usuaris de Supabase | Implementat |
| `POST /auth/password-reset` | `PasswordResetHandler.Reset` | **Públic** (sense `Authorization`; fora del router). Cos `{"identifier": "<correu o nom d'usuari>"}`. Fa que Firebase enviï el correu de restabliment de contrasenya (en català). `204` tant si el compte existeix com si no; `400` identificador invàlid; `429` + `Retry-After` si es repeteix abans de 60 s o si la mateixa IP en fa més de 5 de cop (després 1/min, issue #290); `502` si Firebase falla; `503` sense `FIREBASE_WEB_API_KEY` | Implementat (DP-039) |

### Compte d'usuari (`user_handler`)
| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `GET /users/me` i `GET /users/{id}` | `UserHandler.GetMyProfile` / `GetUserProfile` | Perfil propi (amb correu) o públic. `experience` és la suma de `xp_gains`; `level` és 1..5 (mai `null`); `level-name`, `current-level-experience` (llindar del nivell actual), `next-level-experience` (`null` al nivell màxim) i `badges` (5 insignies, `unlocked` si l'XP arriba al llindar). Sense files d'XP: nivell 1, 0 XP i només la primera insignia desbloquejada | Implementat (Tasca #213, DP-051) |
| `GET /users?q=<query>&pageNum=<n>&pageSize=<n>` | `UserHandler.SearchUsers` | Cerca usuaris pel nom d'usuari o el nom (conté el text, sense distingir majúscules; els comodins `%` i `_` es cerquen literalment). Exclou l'usuari que cerca, els usuaris bloquejats en qualsevol sentit i els comptes que no estan en estat `Active`. Primer les coincidències exactes i les que comencen pel text. Paginat com `GET /events/search` (`pageNum` des de 0, `pageSize` 20 per defecte, màxim 50). Resposta `{query, total, page-num, page-size, users: [{id, username, name, profile-picture}]}`; `q` buit → pàgina buida; `400` paginació invàlida o `q` > 100 caràcters; `401` sense identitat | Implementat (DP-037) |
| `POST /users/{id}/block` | `UserHandler.BlockUser` | Bloqueja l'usuari (`{id}`: UUID, Firebase UID o nom d'usuari). En una transacció elimina l'amistat i passa a `Rejected` les sol·licituds pendents o acceptades entre tots dos (R3). `201` amb `{id, username, name, profile-picture, date-blocked}`; `400` si és un mateix (R2); `404` si no existeix; `409` si ja estava bloquejat. No es notifica el bloquejat | Implementat (Tasca #108, DP-042) |
| `DELETE /users/{id}/block` | `UserHandler.UnblockUser` | Desbloqueja l'usuari (`204`; `404` si no existeix o no estava bloquejat). L'amistat no es recupera | Implementat (Tasca #108, DP-042) |
| `GET /users/me/blocked` | `UserHandler.ListBlockedUsers` | Usuaris que he bloquejat, del més recent al més antic (pantalla «Usuaris bloquejats», fig. 19). Llista sense paginació | Implementat (Tasca #108, DP-042) |
| `DELETE /users/me` | `UserHandler.DeleteMyAccount` | Baixa del compte (RGPD): esborra en una transacció l'usuari, la seva configuració, els esdeveniments no oficials que ha creat (amb les dades que en depenen) i totes les files que el referencien; dins la transacció esborra el compte de Firebase Auth i, després del commit, l'avatar del bucket privat (best-effort). `204`; `401` sense identitat; `404` usuari inexistent; `502` si Firebase falla (no s'esborra res) | Implementat (DP-031) |
| `POST /users/me/avatar` | `UserHandler.UploadAvatar` | Puja la foto de perfil (multipart `avatar` o `file`; JPEG, PNG o WebP; màxim 5 MB) al bucket **privat** `avatars` de Supabase Storage i esborra l'anterior. `200` amb el perfil; `400` imatge invàlida; `502` si Storage falla; `503` sense `SUPABASE_URL`/`SUPABASE_SECRET_KEY` | Implementat (Tasca #247, DP-045) |

### Fotos de perfil privades (Tasca #247)
Les fotos pujades es desen al bucket privat `avatars` (`S3_AVATAR_BUCKET`) i `Users.ProfilePicture` guarda la ruta de l'objecte
(`<uuid>/avatar-<ms>.<ext>`), no una URL. Totes les respostes que inclouen `profile-picture` (`GET /users/{id}`, `PATCH /users/me`,
`POST /users/me/avatar`, `GET /users?q=`, `POST /users/{id}/block`, `GET /users/me/blocked`, `GET`/`POST /events/{id}/messages` i
`POST /auth/sync`) la retornen com una **URL signada** que caduca en 1 hora (la mateixa URL es reutilitza mentre li queden ≥ 30 min). Les
URL externes (p. ex. la foto de Google) es retornen tal qual. Si no es pot signar, `profile-picture` surt buit (o l'avatar generat al
perfil). `PATCH /users/me` només accepta `profile-picture` buit o una URL `http(s)` (`400` en cas contrari). Detalls a DP-045.

### Cartells d'esdeveniments (issue #360)
`POST /events/{id}/image` (multipart `image` o `file`; JPEG, PNG o WebP; màxim 5 MB; només el creador) puja el cartell al bucket
**públic** `event-images` (`S3_EVENT_IMAGE_BUCKET`) de Supabase Storage amb `SUPABASE_URL`/`SUPABASE_SECRET_KEY` i desa a `images`
la URL pública (`<SUPABASE_URL>/storage/v1/object/public/event-images/events/<id>/poster-<ms>.<ext>`). `201` amb `image-url`; `400`
imatge invàlida; `502` si Storage falla; `503` sense configuració. La migració 000044 crea el bucket a Supabase. Detalls a DP-064.

### Idioma i traducció d'esdeveniments (US #28)
Idiomes: `ca` (original, per defecte), `es`, `en`. L'idioma de l'usuari es guarda a `Settings.Language` i es llegeix/modifica
amb el camp `language` de `GET /users/me` (només al perfil propi) i `PATCH /users/me` (`400` si no és `ca`/`es`/`en`).

### Notificacions push (`push_handler`, Tasca #275)
Cada notificació de la bústia (`Notifications`) s'envia també com a push als dispositius del destinatari amb Firebase
Cloud Messaging. Un ticker (`PUSH_DISPATCH_INTERVAL`, 30 s per defecte) envia les pendents (`PushedAt` nul); les de
més de 24 h es descarten sense enviar. Sense el fitxer de credencials de Firebase no s'envia res. Supòsits a DP-050.

| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `PUT /users/me/devices` | `PushHandler.RegisterDevice` | Registra el dispositiu de l'usuari autenticat: cos `{"token": "<token FCM o FID>", "platform": "android"\|"ios"\|"web"}`. L'app el crida després d'iniciar sessió i quan FCM renova el token. Un token ja registrat passa a l'usuari actual. `204`; `400` cos, token (buit o > 4096 caràcters) o plataforma invàlids; `401` sense identitat | Implementat (DP-050) |
| `DELETE /users/me/devices/{token}` | `PushHandler.UnregisterDevice` | Oblida el dispositiu (en tancar la sessió). Idempotent: `204` encara que no existís; `401` sense identitat | Implementat (DP-050) |

- **Contingut del push:** títol segons el tipus i cos = `text` de la notificació (màx. 1000 caràcters), tots dos en l'idioma de `Settings.Language` del destinatari (issue #395), i `data` (cadenes) amb `notification-id`, `type`, `event-id` i `friend-id` quan n'hi ha, perquè l'app obri la fitxa o Avisos.
- **Idioma dels avisos (issue #395):** la bústia i el push redacten el `text` en `ca`/`es`/`en` a partir d'`action` i dels camps estructurats (`notification_model.Localize`); el títol i l'horari (`event-schedule`) de l'esdeveniment es tradueixen amb la cau `EventTranslations` (`TranslationService.TranslateNotifications`, límit de 2 s, per a la bústia; `TranslateNotificationsForPush`, límit de 10 s, per al push, que deixa la traducció a la cau). Els recordatoris i les recomanacions hi afegeixen l'horari. Els textos es continuen desant en català. DP-072.
- **Preferència:** `push-enabled` (per defecte `true`) es llegeix a `GET /users/me` (només al perfil propi) i es canvia amb `PATCH /users/me`. Desactivat, les notificacions continuen arribant a la bústia però sense push.
- Els tokens que FCM rebutja definitivament (`UNREGISTERED`, `INVALID_ARGUMENT`, `SENDER_ID_MISMATCH`) s'esborren; `DELETE /users/me` també esborra els dispositius (`ON DELETE CASCADE`).

Els endpoints que retornen esdeveniments (`GET /events`, `/events/{id}`, `/events/search`, `/events/map`, `/event/map`, `/events/recommended`,
`/events/popular`, `/users/{id}/created-events`, `/users/{userId}/events`) accepten `?lang=ca|es|en`. Resolució: `?lang` → idioma de
l'usuari autenticat → original. `lang` invàlid → `400`. Es tradueixen `title`, `subtitle`, `description`, `schedule`, `tickets` i
`url-names` (cada nom d'enllaç separat per comes); `place`, `municipality`, `address`, etc. queden sense traduir.
El xatbot (`assistant_handler`) **no** tradueix (DP-043).

Traducció: `translate_client` (`POST {TRANSLATOR_URL}/translate`, `TRANSLATOR_API_KEY` opcional; desplegat sobre Cloudflare Workers AI) →
`translation_service`, que cacheja a `EventTranslations` (clau `(Event, Lang)`, `SourceHash` = SHA-256 dels sis camps
originals: si l'esdeveniment canvia, es torna a traduir). Sense `TRANSLATOR_URL`, o si el servei falla, es retorna el text original
(i es registra el motiu); mai no falla la petició. Detalls i supòsits a DP-043.

### Webapp d'administració (`admin_handler`, US #332)
Endpoints de la webapp dels moderadors. Es registren amb `router.NewAdminGroup`: tot `/admin/*` passa pel middleware
`RequireAdmin` (`internal/middleware/admin_middleware`) després del de Firebase. Només hi entren els usuaris amb el rol
`Users.IsAdmin` i el compte `Active`: sense identitat `401`; sense el rol o amb el compte no actiu `403` (també a les rutes
`/admin/*` que no existeixen). El rol no es pot donar per API: el designa algú de l'equip des de la BD (DP-055).
La webapp crida l'API des d'un altre origen: cal afegir-lo a `CORS_ADMIN_ORIGINS` (o a `CORS_ALLOWED_ORIGINS`). L'API no
accepta el comodí `*`: només respon amb `Access-Control-Allow-Origin` als orígens configurats (DP-063).

| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `GET /admin/me` | `AdminHandler.Me` | Moderador autenticat: `200` amb `{id, username, name, email, profile-picture, account-state, is-admin}`; `401` sense identitat o usuari no registrat; `403` `admin role required` o `account is not active` | Implementat (Tasca #333, DP-055) |
| `GET /admin/events/unofficial?status=&q=&flagged=&image-scanned=&pageNum=&pageSize=` | `AdminHandler.ListUnofficialEvents` | Backlog d'esdeveniments `NoOficial` per `review-status` (`Pending` per defecte, `Approved`, `Withdrawn` o `all`) i cerca `q` al títol o al nom d'usuari/correu del creador. Pendents del més antic al més recent. `flagged=true`: llista prioritària, només els que tenen alerta de text o d'imatge, del risc més alt al més baix (US #306/#307); `image-scanned=false`: els que la webapp encara ha d'analitzar amb nsfwjs. Resposta `{total, pending-count, page-num, page-size, events}`; cada esdeveniment amb `state`, `review-status`, `reviewed-by`, `reviewed-at`, `creator` (amb `email` i `account-state`), `pending-reports` i les alertes (`text-warning`, `text-warning-reason`, `text-risk-score`, `text-checked-at`, `image-scanned`, `image-warning`, `image-warning-label`, `image-risk-score`, `image-scanned-at`) | Implementat (Tasques #336, #328 i #330; DP-057, DP-058) |
| `GET /admin/events/{id}` | `AdminHandler.GetUnofficialEvent` | Fitxa de moderació: l'esdeveniment i `reports` (totes les denúncies sobre ell). `404` inexistent; `422` oficial o extern | Implementat (Tasca #336, DP-057) |
| `POST /admin/events/{id}/approve` | `AdminHandler.ApproveEvent` | Marca l'esdeveniment com a revisat (`review-status` `Approved`, `reviewed-by`, `reviewed-at`) i surt del backlog. Torna a `Pending` si el creador en canvia el títol, la descripció o la imatge. `403` si és seu (R14); `409` ja retirat; `422` oficial o extern | Implementat (Tasca #336, DP-057) |
| `POST /admin/events/{id}/image-scan` | `AdminHandler.ScanImage` | Desa l'anàlisi nsfwjs que la webapp ha fet de la imatge: `{"image": "<URL analitzada>", "predictions": [{"class-name": "Porn", "probability": 0.93}, ...]}` (classes `Drawing`, `Hentai`, `Neutral`, `Porn`, `Sexy`). El backend calcula l'alerta (classe de risc més probable, avís des de 0,6). `200` amb l'esdeveniment; `400` prediccions invàlides; `403` R14; `409` la imatge ja no és la de l'esdeveniment; `422` oficial o extern | Implementat (Tasca #330, DP-058) |
| `POST /admin/events/{id}/withdraw` | `AdminHandler.WithdrawEvent` | Cos `{"reason": "..."}`. En una transacció: denúncia d'ofici `Accepted` (R7, R15), accepta les denúncies pendents de l'esdeveniment, `state` i `review-status` passen a `Withdrawn` i es notifica els inscrits (tipus `Cancelacio`) i el creador (amb el motiu, tipus `Administracio`, que no es pot desactivar). `200` amb `{event, report-id, accepted-reports, notified-users}`; `403` R14; `409` ja retirat; `422` oficial o extern (R7) | Implementat (Tasca #176, DP-057) |

### Denúncies (`report_handler`, US #41 i #44)
Taula `Reports` (migració 000035): `Type` `User` (DenúnciaUsuari) o `Event` (DenúnciaEsdeveniment, només `NoOficial`), `State`
`Pending`/`Accepted`/`Rejected`, `ResolvedBy` i `DateResolved` (R15, amb `CHECK`) i `ExOfficio` per a les denúncies d'ofici que crea el
backend en la moderació proactiva. R14 al backend (i `CHECK` per a l'autodenúncia). Supòsits a DP-056.

| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `POST /reports/users` | `ReportHandler.ReportUser` | Cos `{"user-id": "<uuid>", "reason": "..."}` (motiu obligatori, ≤ 1000 caràcters). `201` amb la denúncia `Pending`; `400` cos invàlid o `you cannot report yourself` (R14); `404` usuari inexistent; `409` ja té una denúncia pendent contra aquest usuari | Implementat (Tasca #173, DP-056) |
| `POST /reports/events` | `ReportHandler.ReportEvent` | Cos `{"event-id": 12, "reason": "..."}`. `201`; `400` o `you cannot report your own event` (R14); `404` esdeveniment inexistent; `409` denúncia pendent repetida; `422` esdeveniment oficial, extern o ja retirat | Implementat (Tasca #173, DP-056) |
| `GET /admin/reports?state=&type=&event-id=&user-id=&pageNum=&pageSize=` | `ReportHandler.ListReports` | **Moderadors** (`RequireAdmin`). Denúncies de la més recent a la més antiga, filtrables per estat (`Pending`/`Accepted`/`Rejected`, sense distingir majúscules), tipus (`User`/`Event`), esdeveniment i usuari implicat (denúncies contra l'usuari i contra els seus esdeveniments). Paginació com `GET /users?q=` (`pageNum` des de 0, `pageSize` 20, màx. 50). Resposta `{total, page-num, page-size, reports}` | Implementat (Tasca #177, DP-056) |
| `POST /admin/reports/{id}/resolve` | `AdminHandler.ResolveReport` | **Moderadors**. Cos `{"decision": "accept"|"reject", "resolution": "..."}`. `reject` tanca la denúncia; `accept` a més desactiva l'usuari (DenúnciaUsuari, R6) o retira l'esdeveniment (DenúnciaEsdeveniment, R7) amb aquesta denúncia com a justificació, si no ho estaven. `200` amb `{report, deactivation?, withdrawal?}`; `400`; `403` R14 (denúncia contra el moderador o sobre un esdeveniment seu, o acceptar-ne una contra un altre moderador); `404`; `409` ja resolta (R15) | Implementat (Tasca #175, DP-059) |
| `GET /admin/users?q=&state=&reported=&pageNum=&pageSize=` | `AdminHandler.ListUsers` | **Moderadors** (US #338). Usuaris amb `account-state` (`Active`/`Deactivated`), `is-admin`, `pending-reports`, `accepted-reports`, `unofficial-events` i les dades de desactivació (`deactivated-by`, `deactivated-at`, `deactivation-reason`). Cerca `q` al nom d'usuari, nom o correu; `state` (`all` per defecte); `reported=true` només els denunciats, els més denunciats primer. Paginació com la resta (`pageNum`, `pageSize` 20, màx. 50) | Implementat (Tasca #339, DP-059) |
| `GET /admin/users/{id}` | `AdminHandler.GetUser` | **Moderadors**. Fitxa: l'usuari, `events` (els seus no oficials, amb les alertes i `withdrawn-by-deactivation`) i `reports` (contra ell i els seus esdeveniments). `400` id invàlid; `404` | Implementat (Tasca #339, DP-059) |
| `POST /admin/users/{id}/deactivate` | `AdminHandler.DeactivateUser` | **Moderadors** (US #42). Cos `{"reason": "..."}`. En una transacció: denúncia d'ofici `Accepted` (R6, R15), accepta les denúncies pendents contra l'usuari, compte `Deactivated` i retira els seus no oficials (R7) notificant els inscrits dels actius. Després deshabilita el compte de Firebase i revoca les sessions (`firebase-synced`). `200` amb `{user, report-id, accepted-reports, withdrawn-events, notified-users, firebase-synced}`; `403` R14 (ell mateix) o un altre moderador; `404`; `409` ja desactivat | Implementat (Tasca #175, DP-059) |
| `POST /admin/users/{id}/reactivate` | `AdminHandler.ReactivateUser` | **Moderadors**. Compte `Active`, restaura els esdeveniments retirats per la desactivació (tornen a `Pending`) i rehabilita Firebase. `200` amb `{user, restored-events, firebase-synced}`; `403` ell mateix; `404`; `409` no desactivat | Implementat (Tasca #175, DP-059) |
| `GET /admin/reports/{id}` | `ReportHandler.GetReport` | **Moderadors**. Detall amb els mateixos camps que la llista: `id`, `type`, `state`, `reason`, `date-created`, `ex-officio`, `reporter`, `reported-user` (o `null`; inclou `account-state`), `reported-event` (o `null`; `id`, `title`, `description`, `images`, `start-date`, `state` i `creator`), `resolved-by`, `date-resolved` i `resolution`. `404` si no existeix | Implementat (Tasca #177, DP-056) |

### Integració amb Mobilicat (`congestion_handler`)
Fora del router i del middleware de Firebase: s'autentica amb la capçalera `X-API-Key` (`MOBILICAT_API_KEY`).
**Excepció:** claus JSON en **snake_case**, segons el contracte acordat amb Mobilicat (DP-032).

| Mètode i ruta | Handler | Descripció | Estat |
|---|---|---|---|
| `POST /api/v1/congestion/estimate` | `CongestionHandler.Estimate` | Factor de congestió (0.1–1.0), nivell (`LOW`/`MEDIUM`/`HIGH`) i nombre d'esdeveniments per a 1–100 ubicacions (lat/lng WGS84 + `radius_km`, 1 km per defecte) en una franja (`start_time`/`end_time`, ara per defecte) | Implementat (DP-032) |

```json
// Petició
{ "timeframe": { "start_time": "2026-10-15T18:00:00Z", "end_time": "2026-10-15T22:00:00Z" },
  "locations": [ { "id": "punt_1", "latitude": 41.3871, "longitude": 2.1701, "radius_km": 1.5 } ] }
// Resposta 200
{ "results": [ { "id": "punt_1", "latitude": 41.3871, "longitude": 2.1701,
                 "congestion_factor": 0.85, "level": "HIGH", "events_count": 4 } ] }
```

---

## Endpoints planificats (Sprint 1 - En curs)

| Mètode i ruta | Història / Tasca | Descripció |
|---|---|---|
| `DELETE /events/{id}/enroll` | **US #49** (Tasca #186) | Desapuntar-se d'un esdeveniment (decrementar places i eliminar de l'agenda) |
| `GET /users/me` i `GET /users/{id}` | **US #36** (Tasca #165) | Obtenir el perfil propi o d'un altre usuari amb mètriques i plans |
| `PATCH /users/me` | **US #12** (Tasca #119) | Modificar nom, biografia i foto de perfil de l'usuari |

---

## Serveis consumits (sempre des del backend)

| Servei | Ús | Si falla |
|---|---|---|
| **Supabase (PostgreSQL 15+)** | Base de dades principal gestionada al cloud amb Row Level Security (RLS) habilitat | L'API retorna error 500 |
| **Supabase Storage** | Fotos de perfil al bucket privat `avatars` (URLs signades) i cartells d'esdeveniments al bucket públic `event-images` (`s3_client`, API REST amb `SUPABASE_SECRET_KEY`) | Pujada: `502`/`503`; lectura: `profile-picture` buit |
| **Firebase Auth** | Validació de tokens JWT d'usuaris (`firebase_client`) | Petició no autoritzada (401) |
| **Firebase Cloud Messaging (API V1)** | Enviament de notificacions push als dispositius (`firebase_client/push.go`, mateix compte de servei) | La notificació queda a la bústia i es reintenta fins a 24 h |
| **Dades Obertes de Catalunya** | Ingesta diària automàtica d'esdeveniments oficials (`gencat_client`) | Es manté l'últim catàleg sincronitzat |
| **Groq AI (Llama 3.3 70B)** | Processament de llenguatge natural i orquestració de consultes per al xatbot | Error 502/504 en el xatbot; la resta de l'app funciona normalment |
| **Servidor MCP (`cmd/mcp`)** | Eines de catàleg per a Groq AI mitjançant el protocol MCP | Error 502 en el xatbot |
| **Google Maps API** | Geocodificació i visualització de mapa interactiu | El llistat d'esdeveniments continua actiu |
| **Google Calendar API v3** | Exportació unidireccional de l'agenda (`google_calendar_client`, token OAuth de l'usuari) | `502` en `POST /users/me/agenda/export-google`; l'agenda interna segueix igual |
| **Talaia (PES)** | Activitats astronòmiques externes | Mostra únicament activitats locals |
| **Mobilicat (PES)** | Ens consumeix: estimació de congestió (`POST /api/v1/congestion/estimate`) a partir dels esdeveniments i les inscripcions | Contracte provisional a DP-032; autenticació amb `X-API-Key` |
