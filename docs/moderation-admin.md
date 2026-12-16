# Moderació i administració

> Codi: `internal/handlers/admin_handler/`, `internal/handlers/report_handler/`, `internal/services/{admin,moderation,report,text_moderation}_service/`,
> `internal/middleware/admin_middleware/`. Decisions: DP-055 a DP-059 a [decisions-pendents.md](decisions-pendents.md).

## Accés a la webapp d'administració

Tot `/admin/*` es registra amb `router.NewAdminGroup` i passa pel middleware `RequireAdmin`, després del de Firebase.
Només hi entren usuaris amb `Users.IsAdmin` i compte `Active`: sense identitat `401`; sense el rol o amb el compte
no actiu `403` (també a rutes `/admin/*` que no existeixen). El rol **no** es dona per API: el designa algú de
l'equip des de la BD (DP-055). La webapp és un altre origen: s'ha d'afegir a `CORS_ADMIN_ORIGINS`.

## Denúncies (usuaris)

| Ruta | Descripció |
|---|---|
| `POST /reports/users` | Cos `{"user-id", "reason"}` (motiu obligatori, ≤ 1000 caràcters). `201` amb la denúncia `Pending`; `400` si és un mateix (R14); `404`; `409` si ja n'hi ha una de pendent contra aquest usuari. |
| `POST /reports/events` | Cos `{"event-id", "reason"}`. `400` si és un esdeveniment propi (R14); `404`; `409` repetida; `422` si l'esdeveniment és oficial, extern o ja retirat. |

## Endpoints de moderadors (`/admin/*`)

| Ruta | Descripció |
|---|---|
| `GET /admin/me` | Moderador autenticat. |
| `GET /admin/reports` | Denúncies, de la més recent a la més antiga. Filtres: `state`, `type`, `event-id`, `user-id`; paginat (`pageSize` 20, màx. 50). |
| `GET /admin/reports/{id}` | Detall de la denúncia (denunciant, usuari o esdeveniment denunciat, resolució). |
| `POST /admin/reports/{id}/resolve` | Cos `{"decision": "accept"\|"reject", "resolution"}`. `reject` la tanca; `accept` a més desactiva l'usuari (R6) o retira l'esdeveniment (R7). `403` per R14; `409` si ja està resolta (R15). |
| `GET /admin/events/unofficial` | Backlog d'esdeveniments no oficials per `status` (`Pending` per defecte, `Approved`, `Withdrawn`, `all`), cerca `q`, `flagged=true` (només els amb alerta, del risc més alt al més baix) i `image-scanned=false`. Resposta `{total, pending-count, page-num, page-size, events}`. |
| `GET /admin/events/{id}` | Fitxa de moderació amb totes les denúncies. `422` si és oficial o extern. |
| `POST /admin/events/{id}/approve` | Marca com a revisat; torna a `Pending` si el creador canvia el títol, la descripció o la imatge. |
| `POST /admin/events/{id}/withdraw` | Cos `{"reason"}`. En una transacció: denúncia d'ofici `Accepted`, accepta les pendents, passa a `Withdrawn` i notifica els inscrits (`Cancelacio`) i el creador (`Administracio`, no desactivable). |
| `POST /admin/events/{id}/image-scan` | Desa l'anàlisi nsfwjs que fa la webapp: `{"image": "<URL>", "predictions": [{"class-name", "probability"}]}`. El backend calcula l'alerta (avís des de 0,6). `409` si la imatge ja no és la de l'esdeveniment. |
| `GET /admin/users` | Usuaris amb estat del compte i comptadors de denúncies. Filtres: `q`, `state`, `reported=true`. |
| `GET /admin/users/{id}` | Fitxa de l'usuari, els seus esdeveniments no oficials i les denúncies. |
| `POST /admin/users/{id}/deactivate` | Cos `{"reason"}`. En una transacció: denúncia d'ofici, accepta les pendents, compte `Deactivated` i retira els seus no oficials (R7) notificant els inscrits. Després deshabilita Firebase i revoca sessions (`firebase-synced`). |
| `POST /admin/users/{id}/reactivate` | Compte `Active`, restaura els esdeveniments retirats per la desactivació (tornen a `Pending`) i rehabilita Firebase. |

R14 s'aplica a totes: un moderador no actua sobre ell mateix, un altre moderador ni sobre esdeveniments seus.

## Comprovació automàtica del text (US #306)

En crear o editar un esdeveniment no oficial, i cada dia amb la càrrega diària (`Backfill`), es comprova el títol i
la descripció. `TEXT_MODERATION` tria el mode: `ai` (per defecte: diccionari de paraules més el model de llenguatge
de [assistant.md](assistant.md), que rep el títol i la descripció), `lexical` (només el diccionari) o `off`.
Un valor invàlid atura l'arrencada. Una alerta **no bloqueja** l'esdeveniment: el prioritza al backlog
(`text-warning`, `text-warning-reason`, `text-risk-score`, `text-checked-at`). En canviar el títol o la descripció,
la comprovació es repeteix.

## Comprovació d'imatges (US #307)

La fa la webapp amb nsfwjs i la desa amb `image-scan`. Una nova imatge reinicia l'anàlisi.
