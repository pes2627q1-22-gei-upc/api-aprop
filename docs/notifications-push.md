# Notificacions i push

> Codi: `internal/services/notification_service/`, `internal/services/push_service/`, `internal/models/notification_model/`,
> `internal/clients/firebase_client/push.go`. Supòsits del push a DP-050.

## Bústia de notificacions

Cada notificació es desa a `Notifications` (bústia) i, a més, s'envia com a push si l'usuari ho permet.

| Ruta | Descripció |
|---|---|
| `GET /notifications/{id}` | Una notificació. |
| `POST /notifications/{id}/read` | Marca una notificació com a llegida. |
| `GET /notifications/user/{id}` | Notificacions d'un usuari (admet paràmetres de filtratge; vegeu `openapi.yaml`). |
| `POST /notifications/user/{id}/read` | Marca com a llegides totes les d'un usuari. |
| `GET /notificationtypes` | Tipus que l'usuari pot activar o desactivar. |

### Tipus i accions

Els clients no han d'interpretar el text en català: cada notificació porta `type-name` i una `action` canònica.

| Tipus (`NotificationTypes`) | `action` |
|---|---|
| `Recordatori` | `reminder` |
| `Valoracio` | `rating-reminder` |
| `Recomanacio` | `recommendation` |
| `Cancelacio` | `event-cancelled`, o `event-withdrawn` si el text acaba en «s'ha retirat.» |
| `SolicitudAmistat` | `friend-request` |
| `Social` | `friend-accepted`, `friend-rejected`, `friend-removed`, `friend-signup`, `friend-unenroll` o `friend-request` |
| `Nivell` | `level-up` |
| `Administracio` | `moderation` |

`Administracio` (avisos de moderació al creador) i `SolicitudAmistat` no són configurables: `GET /notificationtypes` i
la configuració els deixen fora. `Administracio` s'envia sempre; `SolicitudAmistat` segueix `Social`. Si una fila antiga
no té `action`, el servei la deriva del tipus i del text.

## Generació

| Origen | Quan |
|---|---|
| Recordatoris d'esdeveniments propers | Cada 5 minuts (`CreateReminders`) |
| Recordatoris per valorar i recomanacions | Càrrega diària a mitjanit i a l'arrencada (`CreateRatingReminders`, `CreateRecommendations`) |
| Amistats i inscripcions d'amics | En fer l'acció (sol·licitud, acceptació, rebuig, eliminació, apuntar-se o desapuntar-se) |
| Cancel·lació d'un no oficial | En cancel·lar: cada inscrit, excepte el creador, rep «<títol> s'ha cancel·lat.» |
| Retirada o desactivació | Un moderador retira un esdeveniment o desactiva un compte (vegeu [moderation-admin.md](moderation-admin.md)) |
| Pujada de nivell | En guanyar prou XP (vegeu [data-model.md](data-model.md)) |

## Push (FCM)

Un temporitzador (`PUSH_DISPATCH_INTERVAL`, 30 s per defecte, mínim 1 s) envia les notificacions pendents
(`PushedAt` nul) amb Firebase Cloud Messaging; les de més de 24 h es descarten sense enviar. Sense el fitxer de
credencials de Firebase no s'envia res i les notificacions només arriben a la bústia.

| Ruta | Descripció |
|---|---|
| `PUT /users/me/devices` | Cos `{"token", "platform": "android"\|"ios"\|"web"}`. L'app el crida en iniciar sessió i quan FCM renova el token. Un token ja registrat passa a l'usuari actual. `204`; `400` si el cos, el token (buit o > 4096 caràcters) o la plataforma són invàlids. |
| `DELETE /users/me/devices/{token}` | Oblida el dispositiu en tancar la sessió. Idempotent: `204` encara que no existís. |

- **Contingut:** títol segons el tipus i cos = `text` de la notificació (màx. 1000 caràcters), tots dos en l'idioma de `Settings.Language` del destinatari (issue #395), i `data` (cadenes) amb
  `notification-id`, `type` i, quan n'hi ha, `event-id` i `friend-id`, perquè l'app obri la fitxa o Avisos.
- **Idioma dels avisos (issue #395, DP-072):** la bústia i el push redacten el `text` en `ca`/`es`/`en` a partir d'`action` i dels camps estructurats (`notification_model.Localize`). El títol i l'horari (`event-schedule`) de l'esdeveniment es tradueixen amb la cau `EventTranslations`: `TranslationService.TranslateNotifications` (límit de 2 s) per a la bústia i `TranslateNotificationsForPush` (límit de 10 s) per al push. Els recordatoris i les recomanacions hi afegeixen l'horari. Els textos es continuen desant en català.
- **Preferència:** `push-enabled` (per defecte `true`) es llegeix a `GET /users/me` i es canvia amb `PATCH /users/me`.
  Desactivat, les notificacions continuen arribant a la bústia sense push.
- **Neteja:** els tokens que FCM rebutja definitivament (`UNREGISTERED`, `INVALID_ARGUMENT`, `SENDER_ID_MISMATCH`)
  s'esborren; `DELETE /users/me` també esborra els dispositius.
