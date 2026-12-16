# API REST

> **Contracte:** `api/openapi.yaml` és el contracte per als clients, però no cobreix tots els endpoints (vegeu
> «Fora d'`openapi.yaml`»). Si hi ha discrepància, mana el codi (`internal/handlers/*`).
> Arquitectura: [architecture.md](architecture.md).

## Convencions

- JSON en **kebab-case** (`start-date`, `tickets-url`). Única excepció: Mobilicat, en *snake_case* (DP-032).
- Autenticació: capçalera `Authorization: Bearer <token de Firebase>`. L'usuari ha d'haver fet `POST /auth/sync`
  (si no, `401 user not registered`). Un compte `Deactivated` rep `403 account deactivated`.
- Els serveis treballen amb l'UUID de l'usuari; on s'indica, `{id}` també accepta UID de Firebase o nom d'usuari.
- Paginació: `pageNum` des de 0 i `pageSize` (el màxim varia per endpoint, vegeu els handlers).
- `?lang=ca|es|en` als endpoints que retornen esdeveniments (vegeu «Idioma»).
- Límit de peticions (issue #290, DP-071): qualsevol endpoint pot respondre `429` + `Retry-After` (segons). Per usuari: 20 de cop i 120/min; `POST /assistant/messages` 3 de cop i 6/min; `POST /auth/sync` 5 i 5/min; `POST /events` i `PUT /events/{id}` junts 5 i 6/min. Per IP, abans del token: 100 de cop i 300/min.
- Errors: codis HTTP estàndard (`400`, `401`, `403`, `404`, `409`, `422`, `429`, `502`, `503`) amb el cos
  d'`internal/handlers/response`.

## Endpoints per domini

Les rutes són les registrades als handlers. Els detalls de cada cos i resposta són a `openapi.yaml`.

### Autenticació i compte
| Ruta | Descripció |
|---|---|
| `POST /auth/sync` | Sincronitza l'usuari de Firebase amb la taula `Users`. |
| `POST /auth/password-reset` | **Públic.** `{"identifier": "<correu o nom d'usuari>"}`. Firebase envia el correu. `204` tant si el compte existeix com si no; `429` + `Retry-After` si es repeteix abans de 60 s; `503` sense `FIREBASE_WEB_API_KEY`. |
| `GET`/`PATCH`/`DELETE /users/me` | Perfil propi (amb correu, `language` i `push-enabled`), modificació i baixa del compte. La baixa (RGPD) esborra en una transacció les dades de l'usuari i els seus esdeveniments no oficials, i el compte de Firebase; `502` si Firebase falla (no s'esborra res). |
| `GET /users/me/settings` | Configuració de l'usuari. |
| `POST /users/me/avatar` | Foto de perfil (multipart `avatar` o `file`; JPEG, PNG o WebP; màx. 5 MB) al bucket privat. |
| `GET /users/me/xp-history` | Historial d'experiència. |

### Usuaris i amistats
| Ruta | Descripció |
|---|---|
| `GET /users?q=` | Cerca per nom d'usuari o nom. Exclou el sol·licitant, els bloquejats (en qualsevol sentit) i els comptes no `Active`. `pageSize` 20 per defecte, màx. 50. |
| `GET /users/{id}` | Perfil públic: `experience`, `level`, `level-name`, `current-level-experience`, `next-level-experience` i `badges`. |
| `GET /users/{id}/created-events`, `GET /users/{id}/ratings` | Esdeveniments creats i valoracions rebudes. |
| `GET /users/me/friends`, `GET /users/{id}/friends` | Llista d'amistats. |
| `GET /users/me/friend-requests`, `POST /users/{id}/friend-requests` | Sol·licituds rebudes i enviament. |
| `POST /users/{id}/friend-requests/{date}/accept` · `/deny` | Resposta a una sol·licitud. |
| `POST /users/{id}/unfriend` | Elimina l'amistat. |
| `POST`/`DELETE /users/{id}/block`, `GET /users/me/blocked` | Bloqueig (R2, R3): en una transacció elimina l'amistat i rebutja les sol·licituds entre tots dos. No es notifica el bloquejat. |

### Esdeveniments i categories
| Ruta | Descripció |
|---|---|
| `GET /events` | Llistat amb filtres (categoria, regió, dates, permanent, gratuït, oficial, modalitat) i paginació. |
| `GET /events/search?q=` | Cerca amb rellevància, paginada. |
| `GET /events/popular`, `GET /events/recommended` | Populars; recomanats per a l'usuari (puntuació i paginació a SQL). |
| `GET /events/map`, `GET /event/map` | Esdeveniments amb coordenades per al mapa (dues rutes). |
| `GET /events/{id}` | Detall; inclou `creator-name` i `creator-reliability` en els no oficials (també als llistats d'esdeveniments, issue #391). |
| `POST /events` | Crea un esdeveniment **no oficial** (R5: l'inici no pot ser anterior a la creació). Dona XP. |
| `PUT /events/{id}` | Edita un no oficial: només el creador (`403`) i només si és `Active` (`409`). |
| `DELETE /events/{id}` | Esborra un no oficial i el que en depèn (només el creador). |
| `POST /events/{id}/cancel` | Cancel·la un no oficial (`Cancelled`) i notifica els inscrits. `409` si ja no és actiu o ja ha acabat. |
| `POST /events/{id}/image` | Cartell (multipart `image` o `file`; JPEG, PNG o WebP; màx. 5 MB; només el creador) al bucket públic `event-images`. `201` amb `image-url`; `503` sense configuració de Storage. |
| `GET /categories`, `GET /categories/{id}` | Catàleg de categories. |

### Inscripcions, agenda i assistència
`signup` i `enroll` són dues rutes per a la mateixa operació; el mateix passa amb `enrollment/attendance` i `signup/attendance`.

| Ruta | Descripció |
|---|---|
| `POST`/`DELETE`/`GET /events/{id}/signup` (alias `/enroll`; consulta també a `GET /events/{id}/enrollment`) | Apuntar-se, desapuntar-se i consultar la inscripció. |
| `GET`/`PATCH /events/{id}/enrollment/attendance` (alias `/signup/attendance`) | Consulta i confirmació de l'assistència (R8, R10). Confirmar-la dona XP. |
| `GET /users/{userId}/signups`, `GET /users/{userId}/attended` | Plans de l'usuari i activitats a què ha assistit. `GET /users/{userId}/events` és un alias. |
| `POST /users/me/agenda/export-google` | Exporta a Google Calendar les activitats futures no exportades. Cos `{"access-token"}`; `200` `{exported, skipped, failed}`; `401` si Google rebutja el token; `502` si falla la primera crida. |

### Valoracions
| Ruta | Descripció |
|---|---|
| `GET`/`POST /events/{id}/ratings`, `PUT`/`DELETE /events/{id}/ratings/me` | Valoració d'un esdeveniment (1–5). Exigeix haver assistit (R10). Dona XP. |
| `POST /events/{id}/creator/ratings`, `PUT`/`DELETE /events/{id}/creator/ratings/me` | Valoració de l'organitzador; alimenta `creator-reliability`. |

### Xat d'esdeveniment
| Ruta | Descripció |
|---|---|
| `GET /events/{id}/messages` | Missatges del més nou al més antic, només per als inscrits (R11, `403`). `pageSize` 50 per defecte, màx. 100. |
| `POST /events/{id}/messages` | Cos `{"text"}` (1–1000 caràcters). `409` si el mateix usuari en fa dos en el mateix instant. |

### Preferències
| Ruta | Descripció |
|---|---|
| `GET /preferences/test` | Fins a 25 esdeveniments diversificats per categoria. |
| `POST /preferences/test` | Desa el test i recalcula els pesos (substitució idempotent, repetible). Dona XP. |
| `GET /preferences/test/status`, `POST /preferences/test/prompted` | Estat del test i marca de «ja s'ha proposat». |
| `GET /preferences` | Pesos per categoria de l'usuari. |

### Assistent, notificacions, denúncies i administració
- Assistent: [assistant.md](assistant.md) (`/assistant/*`).
- Notificacions i push: [notifications-push.md](notifications-push.md) (`/notifications/*`, `/notificationtypes`, `/users/me/devices`).
- Denúncies i administració: [moderation-admin.md](moderation-admin.md) (`/reports/*`, `/admin/*`).

### Integració amb Mobilicat
`POST /api/v1/congestion/estimate`, fora del router i del token de Firebase: s'autentica amb `X-API-Key`
(`MOBILICAT_API_KEY`; `503` si no està configurada). Claus en *snake_case* (DP-032). Retorna `congestion_factor`
(0,1–1,0), `level` (`LOW`/`MEDIUM`/`HIGH`) i `events_count` per a 1–100 ubicacions (`radius_km` 1 per defecte).

## Idioma

Idiomes: `ca` (original, per defecte), `es`, `en`. L'idioma de l'usuari es guarda a la configuració i es
llegeix i modifica amb el camp `language` de `GET`/`PATCH /users/me` (`400` si no és `ca`/`es`/`en`).

Els endpoints que retornen esdeveniments accepten `?lang=ca|es|en`. Resolució: `?lang`, l'idioma de l'usuari
autenticat i, si no n'hi ha, l'original; un `lang` invàlid dona `400`. Es tradueixen `title`, `subtitle`,
`description`, `schedule`, `tickets` i `url-names`; `place`, `municipality` o `address` no. La traducció es desa a
`EventTranslations` (clau `(Event, Lang)`, amb el hash de l'original per retraduir si canvia). Sense
`TRANSLATOR_URL`, o si el servei falla, es retorna el text original i mai falla la petició. L'assistent **no**
tradueix (DP-043).

## Fotos de perfil

Es desen al bucket privat `avatars` i `Users.ProfilePicture` guarda la ruta de l'objecte. Les respostes que
inclouen `profile-picture` la retornen com una URL signada que caduca en 1 hora; les URL externes (p. ex. la de
Google) es retornen tal qual. Si no es pot signar, el camp surt buit. `PATCH /users/me` només accepta
`profile-picture` buit o una URL `http(s)`. Detalls a DP-045.

## Fora d'`openapi.yaml`

Rutes dels handlers que no són a `openapi.yaml` (es documenten només aquí i al codi):
`POST /auth/password-reset`, `POST /api/v1/congestion/estimate`, `GET /users?q=`, `GET /users/{userId}/events`
i `GET`/`PATCH /events/{id}/signup/attendance`.
