# Decisions pendents

> **Quan llegir-ho:** abans de començar una tasca (per saber què no està decidit), quan facis un canvi sense
> estar-ne segur i en revisar una PR. Hi registren entrades tant els assistents d'IA com les persones.
> Les entrades antigues poden citar fitxers de documentació que ja no existeixen (`docs/ai/*`, PDFs, agents
> especialitzats): són registre històric. La documentació vigent és a [README.md](README.md).

## Quan s'hi ha d'afegir una entrada

Sempre que es faci (o es deixi de fer) un canvi basat en un supòsit que ningú no ha confirmat:

- requisit o criteri d'acceptació ambigu o contradictori (Taiga, mockups);
- contracte del backend o d'un altre equip que encara no existeix;
- dependència, paquet o servei nou;
- desviació de l'arquitectura o d'una convenció;
- dades, valors o noms deduïts (enums, llindars, textos);
- dubte de seguretat, privacitat o integritat.

**Al codi**, el punt afectat es marca amb `TODO(DP-NNN)` (no amb un `TODO` genèric). A la resposta a l'usuari,
s'indica quines DP s'han obert. Mai no es presenta un supòsit com a decisió presa.

## Format

```markdown
### DP-NNN · <Títol curt>
- **Estat:** oberta | resolta AAAA-MM-DD | descartada AAAA-MM-DD
- **Obert per:** AAAA-MM-DD · <persona o eina> · Taiga #<ID> si n'hi ha
- **Context:** <fitxers o pantalla afectats>
- **Dubte:** <què no se sap, en 1–2 línies>
- **Opcions:** A) … · B) …
- **Provisionalment:** <què s'ha fet mentrestant i on hi ha el `TODO(DP-NNN)`>, o «res, bloqueja la tasca»
- **Qui decideix:** equip | frontend | backend | PO (professor) | altre equip
- **Resolució:** <quan es tanqui: decisió + on queda (ADR, codi)>
```

Regles: numeració correlativa (no es reutilitza cap número); les noves van al final d'«Obertes». En resoldre
una DP, omple «Resolució», canvia'n l'estat, mou-la a «Resoltes» i substitueix els `TODO(DP-NNN)` del codi.
Si la resolució és d'arquitectura, crea un ADR a [decisions/](decisions/); si és una convenció, afegeix-la a
[architecture.md](architecture.md).

## Obertes


### DP-051 · Valors d'XP per acció i llindars dels cinc nivells
- **Estat:** resolta 2026-12-03
- **Obert per:** 2026-12-02 · Codex · Taiga #209
- **Context:** migració `000029_xp_gains`, `xp_service`, fluxos de completar el test, confirmar assistència, valorar i crear esdeveniments.
- **Dubte:** la història defineix les accions, però no els punts que atorguen ni els llindars dels nivells. El mockup només mostra una barra d'exemple `340/500`. També cal confirmar si repetir el test d'interessos ha de donar XP de nou.
- **Opcions:** A) confirmar punts i llindars amb el PO · B) adoptar els valors provisionals introduïts en aquesta tasca.
- **Provisionalment:** `10/20/20/30` punts per completar test/confirmar assistència/valorar/crear esdeveniment; llindars `0/100/340/500/1000`. Els premis s'escriuen a la mateixa transacció que l'acció. Assistència, valoració i creació es dedupliquen per usuari/acció/esdeveniment; el test d'interessos només premia la primera compleció, també si es repeteix. Accions sense entitat (test) es dedupliquen amb índex específic; els llindars i punts continuen pendents de confirmació.
- **Qui decideix:** PO (professor) + equip
- **Resolució:** 2026-12-03 · l'usuari confirma els valors: 10/20/20/30 punts (test/assistència/valoració/creació) i llindars 0/100/340/500/1000; el test d'interessos només dona XP la primera vegada. Queda a la migració `000029_xp_gains` i a `xp_model`.

### DP-001 · Internacionalització de la UI
- **Estat:** oberta
- **Obert per:** 2026-10-16 · configuració IA (Cursor)
- **Context:** `lib/` (textos dins de les pantalles), skill `i18n-textos`
- **Dubte:** l'NFR demana textos en fitxers de traducció i ca/es/en; el mockup de Configuració només mostra ca/es; `AGENTS.md` prohibeix afegir paquets sense necessitat.
- **Opcions:** A) `flutter_localizations` + `intl` amb ARB (ca/es/en) · B) el mateix però només ca/es · C) ajornar-ho fins a la història «Canviar idioma»
- **Provisionalment:** UI només en català; cap paquet afegit.
- **Qui decideix:** equip
- **Resolució:**

### DP-002 · Llibreria de migracions de BD
- **Estat:** oberta
- **Obert per:** 2026-10-16 · configuració IA (Cursor)
- **Context:** `api-aprop/migrations/`, skill `migracio-bd`
- **Dubte:** la memòria diu «llibreria migrations», però no és a `go.mod`.
- **Opcions:** A) `golang-migrate/migrate` amb `embed` · B) una altra llibreria · C) un runner propi mínim amb `database/sql`
- **Provisionalment:** convenció de fitxers `NNNNNN_nom.up.sql` / `.down.sql`.
- **Qui decideix:** backend
- **Resolució:**

### DP-003 · Mètode d'accés: Google o usuari i contrasenya
- **Estat:** oberta
- **Obert per:** 2026-10-16 · configuració IA (Cursor)
- **Context:** `lib/features/auth/`, mockups (Incepció 2 §8), Taiga #7
- **Dubte:** els mockups preveuen l'accés amb Google; el codi i els criteris de #7 implementen usuari o correu + contrasenya.
- **Opcions:** A) tots dos via Firebase · B) només Google · C) només correu i contrasenya
- **Provisionalment:** comptes de demostració amb contrasenya; botó de Google desactivat.
- **Qui decideix:** equip / PO
- **Resolució:**

### DP-004 · Claus de Firebase i Google Maps al client
- **Estat:** oberta
- **Obert per:** 2026-10-16 · configuració IA (Cursor)
- **Context:** `docs/ai/30-arquitectura.md`, ADR-0003
- **Dubte:** els PDFs diuen que totes les claus van al backend, però el login de Firebase i el SDK de Maps normalment s'executen al client amb claus restringides.
- **Opcions:** A) SDK al client amb claus restringides per app · B) tot via backend (proxy)
- **Provisionalment:** res integrat.
- **Qui decideix:** equip (cal un ADR)
- **Resolució:**

### DP-005 · Clau única dels esdeveniments oficials
- **Estat:** oberta
- **Obert per:** 2026-10-16 · configuració IA (Cursor)
- **Context:** `event_model.Event.Code`, UML R1 «(Oficial, codi)»
- **Dubte:** el `Code` de la Generalitat no és únic (es reutilitza), però el UML el fa servir com a clau.
- **Opcions:** A) clau composta (codi + data d'inici + espai) · B) ID propi + `UNIQUE` a una altra combinació · C) corregir el UML
- **Provisionalment:** ID intern assignat pel repositori.
- **Qui decideix:** backend
- **Resolució:**

### DP-006 · Contractes amb Talaia i Mobilicat
- **Estat:** oberta
- **Obert per:** 2026-10-16 · configuració IA (Cursor)
- **Context:** `docs/ai/40-api-i-serveis.md`
- **Dubte:** rutes, formats, autenticació i versionat dels serveis que intercanviem.
- **Opcions:** —
- **Provisionalment:** interfície + fake al backend quan es comenci la integració. Mobilicat: primer endpoint `POST /api/v1/congestion/estimate` implementat; supòsits a DP-032.
- **Qui decideix:** altre equip + backend
- **Resolució:**

### DP-007 · Contrast de `AppTheme.muted` sobre `cream`
- **Estat:** oberta
- **Obert per:** 2026-10-16 · configuració IA (Cursor)
- **Context:** `lib/app/theme/app_theme.dart`
- **Dubte:** ≈ 4,4:1 sobre `cream`, per sota de l'AA de WCAG (4,5:1) en text normal; sobre `cardBackground` és ≈ 4,9:1.
- **Opcions:** A) enfosquir `muted` · B) fer-lo servir només sobre targetes o en text gran
- **Provisionalment:** cap canvi al tema.
- **Qui decideix:** frontend
- **Resolució:**

### DP-008 · Primera versió SemVer
- **Estat:** resolta 2026-10-28
- **Obert per:** 2026-10-16 · configuració IA (Cursor)
- **Context:** skill `release-semver`
- **Dubte:** la primera release ha de ser `v0.1.0` o el MVP ha de ser `v1.0.0`?
- **Opcions:** A) `v0.x` fins al MVP i `v1.0.0` al MVP · B) `v1.0.0` al final de l'Sprint 1
- **Provisionalment:** res.
- **Qui decideix:** equip
- **Resolució:** es publica la versió `v1.0.0` com a primera release en tancar el Sprint 1 (MVP) fusionant a la branca `main`, alineant-se amb la release `v1.0.0` de `frontend-aprop`.

### DP-009 · Atributs i valors d'enum que només són al diagrama UML
- **Estat:** oberta
- **Obert per:** 2026-10-16 · configuració IA (Cursor)
- **Context:** `docs/ai/20-model-domini.md` (marques `TODO(confirmar)`)
- **Dubte:** el diagrama és una imatge; falten atributs i valors exactes (estat del compte, del NoOficial, de la denúncia, llindars d'XP).
- **Opcions:** —
- **Provisionalment:** noms deduïts de les restriccions textuals.
- **Qui decideix:** qui va fer el diagrama
- **Resolució:**

### DP-010 · Enrollment backend contract and Calendar integration
- **Estat:** oberta
- **Obert per:** 2026-10-18 · Codex · Taiga #82
- **Context:** `EnrollmentRepository`, `DemoEnrollmentRepository`, list/detail participation controls and future Agenda integration.
- **Dubte:** enrollment endpoints, error format, authenticated identity and persistence are not agreed in the available backend contract. The calendar feature is developed separately and is not present on `develop`.
- **Opcions:** A) implement an authenticated API adapter once backend and Calendar agree the contract · B) keep the frontend on the shared demo repository until then.
- **Provisionalment:** implement a Dart-only repository contract with confirmed, idempotent enrollment and a stream of enrolled activity IDs per user. Demo data is retained in memory across sign-outs and cleared on app shutdown. Calendar will subscribe to the same repository; no HTTP endpoints, enrollment DTOs or calendar screen are invented. `TODO(DP-010)` marks the demo adapter.
- **Qui decideix:** frontend + backend + calendar owner
- **Resolució:**

### DP-011 · Identitat provisional `X-User-ID` als endpoints d'inscripció
- **Estat:** oberta
- **Obert per:** 2026-10-19 · agent (Cursor, Claude) amb confirmació de l'usuari · Taiga #39
- **Context:** `api-aprop`: `POST /events/{id}/signup` (capçalera `X-User-ID`) i `GET /users/{userId}/events`
- **Dubte:** encara no hi ha Firebase Auth al backend ni taula d'usuaris; qualsevol client pot apuntar o consultar els plans d'un altre UUID.
- **Opcions:** A) validar el token de Firebase en un middleware i obtenir-ne l'usuari (eliminar `X-User-ID` i comprovar que `{userId}` és el de la sessió) · B) mantenir-ho només en desenvolupament
- **Provisionalment:** l'UUID arriba a la capçalera o a la ruta sense autorització; `TODO(DP-011)` als handlers. El frontend continua amb el repositori de demostració (DP-010).
- **Actualització 2026-10-26** (Claude Code, branca `fix/resolve-user-id`): inscripcions (`signup`/`enroll` i estat), xatbot i preferències apliquen l'opció A: amb el middleware, l'usuari surt del token de Firebase i es tradueix a UUID (`internal/handlers/requester`), i `X-User-ID` s'ignora; només es llegeix sense middleware. Queda oberta per a `GET /users/{userId}/events` (no es comprova que `{userId}` sigui el de la sessió), les notificacions (`/notifications/user/{id}`) i el `userId` del mapa.
- **Actualització 2026-11-11** (Claude Code, branca `feature/unificar-usuari`, Taiga #246): events i users també identifiquen el requester amb `internal/handlers/requester`, el resolver és únic (`auth_service.ResolveUserID`) i sense identitat sempre es respon `401`. Per decisió de l'usuari, les notificacions **no** s'han tocat: `GET /notifications/user/{id}` i `POST /notifications/user/{id}/read` continuen sense comprovar que `{id}` sigui el de la sessió (`TODO(DP-011)` al handler).
- **Qui decideix:** backend + equip (ADR-0003)
- **Resolució:**

### DP-012 · Unicitat de `SignUp` (R1) sense restricció a la BD
- **Estat:** oberta
- **Obert per:** 2026-10-19 · agent (Cursor, Claude) amb confirmació de l'usuari · Taiga #39
- **Context:** `api-aprop/migrations/000001_initial_migration.up.sql` (PK `(UserID, Event, SignUpDate)`), `queries/signups.sql`
- **Dubte:** la clau primària inclou la data, de manera que la BD admet inscripcions duplicades del mateix usuari al mateix esdeveniment.
- **Opcions:** A) migració amb `UNIQUE (UserID, Event)` (eliminant duplicats) + `ON CONFLICT DO NOTHING` · B) mantenir la comprovació a la consulta
- **Provisionalment:** `INSERT … WHERE NOT EXISTS`, idempotent en peticions seqüencials però no davant peticions concurrents; la llista fa `DISTINCT`. `TODO(DP-012)` a la consulta/repositori.
- **Qui decideix:** backend
- **Resolució:**

### DP-013 · Dates dels plans a l'Agenda: diversos dies, permanents, sense data i hora
- **Estat:** oberta
- **Obert per:** 2026-10-19 · vigilant-decisions (Cursor) · Taiga #39 / #84
- **Context:** `AgendaViewModel._resolvePlans` (agrupa per `_dateOnly(activity.startsAt)`), `AgendaPlanCard` (`formatAgendaTime(startsAt)`), `Activity` (només `startsAt`); `api-aprop`: `Events.StartDate` és `Date` i admet `NULL` (migració 000002), `EndDate`, `Permanent`, `Schedule` en text lliure, i `ListUserSignedUpEvents` filtra per solapament `[StartDate, COALESCE(EndDate, StartDate)]`.
- **Dubte:** el frontend posa el punt només al dia d'inici, mentre que el backend ja retorna els esdeveniments de diversos dies per solapament; tampoc no hi ha criteri per als permanents o sense data d'inici, ni d'on surt l'hora «19.00 h» si el backend només té dates i un horari en text.
- **Opcions:** A) afegir `endsAt` (i una hora opcional) a `Activity` i marcar tots els dies de l'interval · B) marcar només el dia d'inici i mostrar el període a la targeta · C) excloure de l'Agenda els permanents/sense data
- **Provisionalment:** només `startsAt` (documentat com a fora d'abast a `docs/calendar.md`); sense marcador al codi.
- **Qui decideix:** frontend + backend (+ PO per als permanents)
- **Resolució:**

### DP-014 · Desviacions de l'Agenda respecte del mockup (fig. 11) i textos inventats
- **Estat:** oberta
- **Obert per:** 2026-10-19 · vigilant-decisions (Cursor) · Taiga #39 / #84
- **Context:** `agenda_plan_card.dart`, `agenda_date_formatter.dart` (`formatAgendaMonth`), `agenda_screen.dart`, `main_shell.dart`; `docs/source/incepcio-2.pdf` p. 25
- **Dubte:** el mockup i el seu text diuen que la targeta mostra categoria (xip), municipi, hora, **procedència** («Font: Agenda Cultural · Generalitat») i l'etiqueta «Apuntat ✓»; la implementació no mostra ni la procedència ni «Apuntat» i posa hora i categoria en una sola línia. El títol del mes és «Setembre de 2026» (mockup: «Setembre 2026») i s'ha eliminat el subtítol «Els teus plans culturals». Els textos del dia buit («No tens cap pla per a aquest dia.», «Apunta’t a activitats des d’Inici…») i d'error no són al mockup (només diu «missatge específic»).
- **Opcions:** A) alinear la targeta, el títol i el subtítol amb el mockup i validar els textos · B) acceptar la versió compacta i actualitzar `docs/ai/50-ui-mockups.md`
- **Provisionalment:** 2026-10-19, confirmat per l'usuari: la targeta ja mostra la procedència («Font: Agenda Cultural · Generalitat» o «Publicat per …») i «Apuntat ✓», i el títol es manté «Setembre de 2026» (forma catalana correcta). Queden per validar amb l'equip el subtítol i els textos del dia buit i d'error; sense marcador al codi.
- **Qui decideix:** frontend + equip (disseny)
- **Resolució:**

### DP-015 · Accessibilitat del calendari mensual
- **Estat:** oberta
- **Obert per:** 2026-10-19 · vigilant-decisions (Cursor) · Taiga #39 / #84
- **Context:** `month_calendar.dart` (`_DayCell`, punt `colors.secondary`)
- **Dubte:** el punt coral sobre `cream` té un contrast ≈ 2,7:1 (WCAG 1.4.11 en demana 3:1 per a elements gràfics; la semàntica sí que diu «amb plans»). Les cel·les fan 48 px d'alt, però l'amplada és 1/7 de la pantalla: a 320 px queden ≈ 41 px, per sota dels 48 dp recomanats.
- **Opcions:** A) enfosquir el punt o fer-lo més gran i reduir el farciment lateral per assolir 48 dp · B) acceptar-ho (el color ve del mockup) i documentar-ho
- **Provisionalment:** 2026-10-19, confirmat per l'usuari: el punt passa a `forest` (`colorScheme.primary`, ≈ 12:1 sobre `cream`; `cream` sobre el dia seleccionat). Queda oberta l'amplada de les cel·les en pantalles estretes; sense marcador al codi.
- **Qui decideix:** frontend
- **Resolució:**

### DP-016 · Contracte d'API de l'assistent (xatbot) amb el backend
- **Estat:** oberta
- **Obert per:** 2026-10-19 · Antigravity · Taiga #91 / #14
- **Context:** `AssistantRepository`, `DemoAssistantRepository`, `AssistantMessage`, `AssistantInterpretation` (`lib/features/assistant/`).
- **Dubte:** l'endpoint HTTP del backend per consultar Gemini, el format JSON de la consulta/resposta (criteris interpretats de tipus, municipi i dates, i llista d'activitats recomanades) i la persistència de `ConversaXatbot` no estan definits a `api-aprop`.
- **Opcions:** A) l'endpoint retorna el text, els filtres interpretats i les activitats completes · B) l'endpoint retorna IDs d'activitats que es resolen contra `ActivityRepository`.
- **Provisionalment:** contracte `AssistantRepository` en Dart pur i `DemoAssistantRepository` (marcat amb `TODO(DP-016)`) que interpreta tipus, municipi i dates en local sobre `ActivityRepository` sense inventar rutes ni DTO HTTP.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-017 · Contracte del backend per crear activitats no oficials
- **Estat:** oberta
- **Obert per:** 2026-10-19 · Claude Code (Opus 5.5) · Taiga #93 / #31
- **Context:** `ActivityRepository.createActivity`, `NewActivity`, `DemoActivityRepository`, `MainShell._showCreatedActivity`.
- **Dubte:** no hi ha endpoint per publicar un `NoOficial` a `api-aprop`: ruta, JSON, format del preu (s'ha fet servir `double` en euros, `0` = gratuïta) i si el backend apunta automàticament la persona creadora.
- **Opcions:** A) el backend crea l'activitat i la inscripció de qui la crea en una sola operació · B) el frontend crida després l'endpoint d'inscripció.
- **Provisionalment:** `createActivity` en Dart pur i implementació en memòria; `MainShell` apunta la creadora amb `EnrollmentViewModel` (`TODO(DP-017)`).
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-018 · Categories de les activitats: llista i nombre per activitat
- **Estat:** oberta
- **Obert per:** 2026-10-19 · Claude Code (Opus 5.5) · Taiga #93 / #31
- **Context:** `activity_options.dart` (`activityCategories`), `CreateActivityViewModel`, formulari «Crea una activitat».
- **Dubte:** la llista tancada de categories no està definida, i el CA1 diu «categoria (≥ 1)» mentre que el model `Activity` en té una sola.
- **Opcions:** A) una sola categoria (com ara) · B) diverses categories (cal canviar `Activity.category` i la llista, la fitxa i l'agenda).
- **Provisionalment:** una sola categoria triada d'una llista provisional (Música, Teatre, Exposicions) (`TODO(DP-018)`). L'usuari ho ha decidit així de moment per no canviar el model.
- **Qui decideix:** equip
- **Resolució:**

### DP-019 · Imatge de portada de les activitats creades
- **Estat:** oberta
- **Obert per:** 2026-10-19 · Claude Code (Opus 5.5) · Taiga #93 / #94
- **Context:** `activity_options.dart` (`activityImageTemplates`), portada i panell «Imatge de portada» del formulari.
- **Dubte:** el CA1 diu que el cartell és opcional i es puja a S3; les plantilles definitives no existeixen i la pujada (#94) necessita un paquet (com `image_picker`) i un endpoint.
- **Opcions:** A) imatge obligatòria, amb una plantilla per defecte (com ara) · B) imatge opcional amb un marcador quan no n'hi ha.
- **Provisionalment:** les tres fotografies de demostració fan de plantilla; la primera és la portada per defecte; «Puja una foto» és al panell però desactivat (`TODO(DP-019)`).
- **Qui decideix:** equip
- **Resolució:**

### DP-020 · Ubicació exacta de les activitats creades i paquet de mapes
- **Estat:** oberta
- **Obert per:** 2026-10-19 · Claude Code (Opus 5.5) · Taiga #93 / #31 / #21
- **Context:** camp «Municipi» del formulari; història #21 (mapa). Relacionada amb DP-004.
- **Dubte:** el CA1 i el CA2 demanen espai/coordenades i que l'activitat surti al mapa; no hi ha paquet de mapes ni servei per passar d'adreça a coordenades.
- **Opcions:** A) `flutter_map` + OpenStreetMap (sense clau) · B) Google Maps (clau d'API, vegeu DP-004); en tots dos casos, centrar el mapa al municipi i deixar ajustar el marcador.
- **Provisionalment:** 2026-10-20, l'usuari (Sukhjeet) ha triat B: `google_maps_flutter` al formulari, amb la clau a `android/local.properties` (`docs/google-maps.md`); la clau de l'equip la crea un altre membre i iOS encara no està configurat. El municipi es converteix en coordenades amb una llista de demostració (`DemoLocationRepository`) i l'usuari ajusta el marcador (`TODO(DP-020)`). Cal que l'equip ho confirmi, perquè la història #21 farà servir el mateix paquet.
- **Qui decideix:** equip
- **Resolució:**

### DP-021 · Disseny del formulari de creació sense mockup
- **Estat:** oberta
- **Obert per:** 2026-10-19 · Claude Code (Opus 5.5) · Taiga #93
- **Context:** `CreateActivityScreen`, `start_date_time_sheet.dart`, botó flotant «Crear activitat» (`AppTheme.sage`).
- **Dubte:** el CA1 cita el botó de la fig. 7, però no hi ha mockup del formulari. L'usuari l'ha dissenyat prenent Partiful i Luma com a referència: portada a dalt, categories en fila horitzontal, rodes de data i hora, camp d'indicacions.
- **Opcions:** A) validar-lo tal com està · B) fer-ne un mockup i ajustar-lo.
- **Provisionalment:** implementat així (`TODO(DP-021)`).
- **Qui decideix:** equip
- **Resolució:**

### DP-022 · Mapa d'Inici: vista inicial, càrrega per zona i estil dels grups
- **Estat:** oberta
- **Obert per:** 2026-10-20 · Claude Code (Opus 5.5) · Taiga #21 / #79
- **Context:** `ActivitiesScreen` (selector Mapa / Llista), `activities_map.dart`, `DemoActivityRepository`.
- **Dubte:** el mockup (fig. 7) obre Inici amb el mapa; el CA3 demana carregar per zona visible en < 3 s, i no hi ha endpoint per zona; el número dels grups surt amb l'estil per defecte de Google, no amb el verd del mockup.
- **Opcions:** A) vista inicial mapa · B) vista inicial llista (com ara); per a la zona: endpoint amb els límits del mapa o carregar-ho tot; per als grups: acceptar l'estil de Google o fer l'agrupació a Dart amb icones pròpies.
- **Provisionalment:** la llista és la vista inicial (si Google Maps falla o no hi ha clau, Inici funciona igual); es mostren totes les activitats carregades; grups amb l'estil de Google (`TODO(DP-022)`).
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-023 · API d'Avisos, respostes d'amistat i accés als perfils
- **Estat:** oberta
- **Obert per:** 2026-10-19 · Codex · Taiga #86
- **Identificador:** renumerat de DP-017 a DP-023 el 2026-10-21 en integrar `develop`, per conservar la DP-017 de creació d’activitats sense col·lisions.
- **Context:** `features/notifications/`, mockups aprovats d'Avisos i Incepció 2 pp. 29–30; no hi ha contracte de notificacions/amistats ni funcionalitat de perfils disponible al client.
- **Dubte:** falten endpoints autenticats de bústia/lectura/resposta, persistència, sincronització d'amistats i enviament d'avisos. Les publicacions d'amics dels mockups tampoc no tenen una variant explícita al UML. Els criteris complets de Taiga #86 no són al repositori.
- **Opcions:** A) acordar contractes i integrar perfils/amistats · B) validar primer la pantalla i les interaccions amb dades demo aïllades.
- **Provisionalment:** projecció de bústia en Dart pur, dades demo per compte, lectura/resposta confirmades i callbacks de destinació. El perfil s'indica com a pendent fins que hi hagi un callback real. La resposta d'amistat simula només el resultat a la bústia: no implementa un graf d'amistats, push, programació de recordatoris, tipus UML nous ni rutes d'API. Els recordatoris històrics no creen inscripcions. Filtres desplaçables amb pantalla estreta/text ampliat, paletes centrals al tema i inicials si no hi ha avatar. `TODO(DP-023)` marca els límits demo/integració. Textos nous de càrrega/error/buit provisionals en català.
- **Qui decideix:** frontend + backend + responsables de perfils/amistats
- **Resolució:**

### DP-024 · Desplegament a EC2 des del CD
- **Estat:** oberta
- **Obert per:** 2026-10-25 · Claude Code (Opus 5.5) · Taiga US #222
- **Context:** `.github/workflows/go.yml`, job `publish`; `docs/ai/60-metodologia-i-qualitat.md` (release → imatge → GHCR → EC2).
- **Dubte:** no hi ha cap servidor EC2 ni secrets de desplegament (host, usuari, clau SSH, ruta del `docker-compose.yml`/`.env`) definits.
- **Opcions:** A) job de deploy per SSH que fa `docker compose pull && up -d` a l'EC2 · B) l'EC2 consulta GHCR per si mateix (p. ex. Watchtower).
- **Provisionalment:** el CD només publica la imatge a GHCR (`git tag` i `latest`) quan es fa push d'un tag. `TODO(DP-024)` al workflow.
- **Qui decideix:** backend (infraestructura)
- **Resolució:**

### DP-025 · Llindar de cobertura del 80 % al CI
- **Estat:** oberta
- **Obert per:** 2026-10-25 · Claude Code (Opus 5.5) · Taiga US #222
- **Context:** `.github/workflows/go.yml`, job `test`; `docs/ai/agents/devops-ci.md` demana un llindar del 80 %.
- **Dubte:** la cobertura total actual és del 36,4 % (inclou el codi generat per `sqlc` i paquets sense proves); si s'aplica el llindar ara, cap PR no es podria integrar.
- **Opcions:** A) aplicar el 80 % excloent `sqlc/`, `cmd/` i models · B) pujar-lo gradualment · C) només informar-ne.
- **Provisionalment:** el CI calcula la cobertura, la mostra al log i la desa com a artefacte, però no falla per cobertura.
- **Qui decideix:** equip
- **Resolució:**

### DP-026 · Imatge d'un esdeveniment en modificar-lo amb `PUT /events/{id}`
- **Estat:** oberta
- **Obert per:** 2026-10-27 · Claude Code (Opus 5.5) · Taiga Tasca #236
- **Context:** `EventService.UpdateUnofficialEvent`; la imatge es puja a part amb `POST /events/{id}/image`.
- **Dubte:** el `PUT` substitueix tots els camps i, si el cos no porta `images`, esborrava la imatge pujada. No hi ha cap contracte que digui si el formulari d'edició l'ha d'enviar.
- **Opcions:** A) un `images` buit conserva la imatge actual (no es pot treure) · B) el client sempre envia `images` i un buit l'esborra · C) endpoint `DELETE /events/{id}/image`.
- **Provisionalment:** A (`TODO(DP-026)`).
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-027 · Reimplementació de l'assistent: tool calling directe i cerca amb rànquing
- **Estat:** oberta
- **Obert per:** 2026-11-07 · Claude Code (Sonnet 5.5) · branca `feature/assistant-tool-calling`
- **Context:** s'elimina MCP (`cmd/mcp`, `internal/mcp_server`, `internal/clients/mcp_client`, `/mcp`, `MCP_TOKEN`); el servei crida les eines directament (`assistant_service/tools.go`). `SearchEvents` ignora accents (`unaccent`, migració 000012) i ordena per rellevància del text + pes màxim de `UserPreferences`.
- **Dubte:** (1) l'extensió `unaccent` i la consulta no s'han provat contra Supabase; (2) els pesos de rellevància (títol 3, categoria 2, subtítol 1, descripció 1) i la suma amb la preferència són deduïts, no mesurats; (3) `ADR-0005` i `docs/architecture.md` encara descriuen MCP; (4) falten les eines `list_categories`/`get_user_context`, el filtre de tema fusionat i els IDs recomanats a l'historial; (5) ajuda de l'app: `assistant_service/help_guide.md` s'ha extret del codi del frontend el 2026-11-07 i s'ha de mantenir sincronitzada; l'assistent respon en l'idioma de l'usuari tot i que la UI és només en català; (6) Gemini com a còpia de seguretat (`GEMINI_API_KEY`, `GEMINI_MODEL`) sense provar; (7) `GET /assistant/suggestions` no és a `api/openapi.yaml` ni el frontend l'usa; (8) la navegació des del xat requereix un contracte nou amb el frontend i no s'ha fet.
- **Opcions:** A) mantenir el rànquing actual · B) afegir cerca per text complet (`tsvector`) · C) afegir `pgvector` si A/B no basten.
- **Provisionalment:** A.
- **Qui decideix:** equip
- **Resolució:**


### DP-028 · Millores de l'assistent: accions de pantalla, feedback i límit de missatges
- **Estat:** oberta
- **Obert per:** 2026-11-07 · Claude Code (Sonnet 5.5) · branca `feature/assistant-tool-calling`
- **Context:** `POST /assistant/feedback` (migració 000013, taula `ChatbotFeedback`), camp `action.screen` a la resposta de `POST /assistant/messages`, límit de 20 missatges/minut per usuari (`429`), registre de les crides a eines, ajuda amb l'estat de l'usuari (`user-has-done-test`).
- **Dubte:** (1) `action.screen` és un enum tancat (`home`, `agenda`, `discover`, `notifications`, `profile`, `settings`, `interest-test`) deduït del tema de la guia (`topicScreens` a `help.go`); el frontend ha de dir quines pantalles existeixen de debò; temes sense pantalla clara (mapa, crear activitat, amics) no en porten; (2) `action` no es desa: una conversa recarregada amb `GET /assistant/conversation` no el porta; (3) el límit és en memòria (es perd en reiniciar i no es comparteix entre instàncies) i els 20/min no s'han validat amb ús real; (4) la migració 000013 no s'ha aplicat a Supabase ni es reflecteix a `supabase/migrations/`; la consulta de `sqlc` s'ha escrit a mà (sqlc no és instal·lat): cal `sqlc generate` i comparar; (5) `gemini-2.5-flash` retorna 404; el valor per defecte és ara `gemini-3.8-flash` (el que suggereix Google) però la crida de prova ha donat 503/timeout, així que Gemini continua sense verificar; (6) el model respon sovint en català a preguntes en castellà o anglès tot i la regla del prompt; (7) `api/openapi.yaml` no inclou els endpoints nous.
- **Opcions:** A) deixar-ho així i validar amb el frontend · B) desar `action` en una columna nova · C) límit compartit (Redis/BD).
- **Provisionalment:** A.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-029 · Confirmar l'assistència: codi d'error R8, camp i esquema
- **Estat:** oberta
- **Obert per:** 2026-11-14 · Claude Code (Sonnet 5.5) · branca `feature/attendance-confirmation` (Taiga #211, US #64)
- **Context:** `PATCH /events/{id}/enrollment/attendance` amb cos `{"attendance": true|false|null}` (el camp ha de ser present). Migració 000015: `SignUp.Attendance boolean` nul·lable (`null` = desconeguda). El codi sqlc afegit coincideix amb la sortida de `sqlc generate` v1.31.1 (verificat en una còpia; la resta de diferències de `sqlc` són prèvies).
- **Dubte:** (1) R8 viola → `409 Conflict` (alternativa `422`); (2) esborrar el valor (`null`) es permet abans de l'inici; (3) no inscrit → `404`; (4) el nom del camp i la forma de la resposta no tenen contracte amb el frontend; (5) la migració 000015 s'ha provat en un PostgreSQL 16 local (migracions 1–15 + SQL i servei reals), però no s'ha aplicat a Supabase; (6) es compara `StartDate < ara` amb l'hora del servidor, sense zona horària d'esdeveniment; com que `Events.StartDate` és de tipus `date` (sense hora), un esdeveniment d'avui ja compta com a començat des de les 00:00.
- **Opcions:** A) 409 · B) 422.
- **Provisionalment:** A.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-030 · Especificació de la consulta GetUserProfile quan es completin els Settings
- **Estat:** oberta
- **Obert per:** 2026-11-17 · Lluc Paez · branca `fix/db-corrections` (Storyless)
- **Context:** `GET /users/{id}`.
- **Dubte:** (1) La consulta GET /users/{id} actualment retorna el camp showPlans dels Settings de l'usuari, cosa que s'entén perquè és necessari per calcular si els plans de l'usuari objectiu s'han de mostrar a l'usuari que fa la petició. El problema és la resta dels camps, com ara NotificationBefore, però també totes les altres configuracions que s'hauran d'afegir més tard. Hem de decidir què retorna aquesta consulta i què no. Penso que tindria més sentit fer una consulta separada per la resta de configuracions, ja que és informació que no cal per mostrar el perfil d'un usuari (i que els altres usuaris no haurien de tenir).
- **Opcions:** A) GetUserProfile retorna ShowPlans però cap altre Setting. Els Settings s'obtindran amb una consulta separada GET users/{id}/settings o GET settings/{id} segons convingui. · B) GetUserProfile retorna tots els Settings.
- **Provisionalment:** A.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-031 · Baixa del compte (`DELETE /users/me`): abast de l'esborrat RGPD
- **Estat:** oberta
- **Obert per:** 2026-11-16 · Claude Code (Opus 5.5) · branca `feature/delete-users` (Taiga #116)
- **Context:** `UserRepository.DeleteUser` (`queries/account_deletion.sql`), `user_service.DeleteAccount`, `firebase_client.DeleteUser`, `s3_client.DeleteAvatar`. Opcions 1–3 confirmades per l'equip (Arnau) abans d'implementar.
- **Dubte / supòsits:**
  1. **Esborrat físic** (no anonimització): es treu la fila de `Users`, els seus `Settings` i totes les files que la referencien (notificacions pròpies i les d'altres sobre l'usuari, sol·licituds d'amistat, amistats, bloquejos, inscripcions, valoracions donades i **rebudes**, missatges, test i preferències, nivell, estat i converses del xatbot).
  2. Els **esdeveniments no oficials creats per l'usuari s'esborren** amb les dades que en depenen (inscripcions i valoracions d'altres usuaris incloses), reutilitzant la lògica de `DELETE /events/{id}` (`deleteEventTx`). Els altres usuaris no en reben cap avís.
  3. L'**avatar** s'esborra de S3 després del commit, en mode best-effort (un error només es registra). Les imatges dels esdeveniments esborrats **no** s'eliminen de S3. La petició `DELETE` a S3 no va signada, igual que la pujada actual.
  4. Ordre: transacció a la BD → baixa a Firebase (dins la transacció, abans del commit; si falla → `502` i rollback) → commit. Si el commit fallés després d'esborrar el compte de Firebase, les dades quedarien a la BD sense compte: es registra amb `slog.Error` i s'han d'esborrar a mà. Un compte de Firebase inexistent no és error (idempotent).
  5. Sense credencials de Firebase (desenvolupament local) només s'esborra de la BD.
  6. No es demana cap confirmació addicional (contrasenya o reautenticació recent) al backend: la confirmació és responsabilitat del frontend.
  7. No s'ha provat contra PostgreSQL/Supabase (sense BD a l'entorn de desenvolupament): només tests unitaris.
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors.
- **Qui decideix:** equip (backend + frontend)
- **Resolució:**

### DP-032 · Contracte amb Mobilicat: estimació de congestió
- **Estat:** oberta
- **Obert per:** 2026-11-16 · Claude Code (Opus 5.5) · branca `feature/mobilicat-endpoints` (Taiga #112)
- **Context:** `POST /api/v1/congestion/estimate` (`congestion_handler`, `congestion_service`, `queries/congestion.sql`), segons el correu de Mobilicat. Opcions 1–4 confirmades per l'equip (Arnau) abans d'implementar; la resta són supòsits pendents de Mobilicat.
- **Dubte / supòsits:**
  1. JSON en **snake_case** (`start_time`, `radius_km`, `congestion_factor`, `events_count`) tal com el correu, excepció a la regla kebab-case del projecte.
  2. Autenticació amb capçalera `X-API-Key` comparada amb `MOBILICAT_API_KEY` (sense la clau configurada → `503`; clau absent o incorrecta → `401`). Cal fer arribar la clau a Mobilicat per un canal privat.
  3. Fórmula: `score = Σ(1 + inscripcions no marcades com a absents)`, `factor = 0.1 + 0.9·(1 − e^(−score/K))`, K = 20 (`MOBILICAT_CONGESTION_K`), arrodonit a 2 decimals. Nivells: `LOW` < 0.4 ≤ `MEDIUM` < 0.7 ≤ `HIGH`.
  4. Compten els esdeveniments (oficials i no oficials) amb coordenades dins del radi (haversine) i dates que se solapen amb la franja, excepte els de modalitat `Online`. Un esdeveniment no permanent sense data de fi dura un dia; un de permanent sense data de fi, indefinidament. Sense `StartDate` no compta.
  5. Granularitat de dia: `Events.StartDate/EndDate` són `date`, així que la franja es converteix a dies de `Europe/Madrid`; les hores de `start_time`/`end_time` no afinen més.
  6. Valors per defecte: sense `timeframe` → ara; només `start_time` → `end_time = start_time`; només `end_time` → `start_time = ara`; `end_time < start_time` → `400`. Radi per defecte 1 km (també si és 0), màxim 50 km.
  7. Límits: 1–100 ubicacions per petició; `id` obligatori i retornat; resultats en el mateix ordre. A més de `locations`, s'accepta un objecte `location` individual ("ubicació individual o array" del correu).
  8. Sense versionat més enllà del prefix `/api/v1` del correu ni límit de peticions (rate limit).
  9. Mètode `POST` tot i ser una operació de només lectura (segura i idempotent): el cos porta fins a 100 ubicacions amb `id` i una franja niuada, que no caben bé a la query string, i un `GET` amb cos no té semàntica definida (RFC 9110) i molts clients i proxies el descarten. Si Mobilicat ho demana, es pot afegir `GET /api/v1/congestion/estimate?latitude=…&longitude=…` per a una sola ubicació.
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors.
- **Qui decideix:** Mobilicat + backend
- **Resolució:**

### DP-033 · Valorar un esdeveniment: taula reutilitzada, codi d'error R10 i consulta d'assistència
- **Estat:** oberta
- **Obert per:** 2026-11-17 · Claude Code (Sonnet 5.5) · branca `feature/event-rating` (Taiga #184, US #48)
- **Context:** `POST /events/{id}/ratings` amb cos `{"score": 1..5}` → `201 {"user-id","event-id","score"}` i `GET /events/{id}/enrollment/attendance` (alias `/signup/attendance`) → `200 {"user-id","event-id","has-attended"}`. La tasca demanava una taula `ratings`, però `EventRatings` ja existeix (migració 000001: PK `(UserID, Event)` = únic per usuari/esdeveniment, `CHECK rating 1..5` des de la 000008, FK a `Users` des de la 000009), així que es reutilitza i **no s'afegeix cap migració**. `ratings.sql.go` s'ha generat amb `sqlc` v1.31.1 a partir de `ratings.sql`.
- **Dubte:** (1) R10 (no ha assistit) → `403` (alternatives `409`/`422`); (2) valoració repetida → `409` (no s'actualitza; potser s'hauria de permetre editar); (3) `score` fora de 1..5 o no enter → `400`; (4) R8 no es torna a comprovar: R10 exigeix `attendance = true`, que R8 ja només deixa fixar un cop l'esdeveniment ha començat; (5) `RatingDate` s'omple amb `now()` de la BD; (6) `GET /events/{id}/enrollment/attendance` retorna `has-attended: true|false` per saber si mostrar el botó de valorar; (7) sense migració ni prova contra una BD real.
- **Opcions:** A) 403 + 409 · B) 422 + 409 · C) 403 + upsert (editar).
- **Provisionalment:** A.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-034 · Fórmula de recomanació en SQL, exclusió d'esdeveniments inscrits i paginació obligatòria
- **Estat:** oberta
- **Obert per:** 2026-11-17 · Antigravity · Taiga #51 (`feature/recommended-events`)
- **Context:** `internal/services/event_service/event_service.go` (`GetRecommendedEvents`), `internal/handlers/event_handler/event_handler.go` (`GetRecommendedEvents`) i `internal/repositories/postgres/queries/recommendations.sql` (`ListRecommendedEvents`)
- **Dubte:** (1) La tasca demana combinar `Interès./pes` (`UserPreferences`) i `SignUp`, però no fixa una fórmula exacta ni si els esdeveniments on l'usuari ja està inscrit s'han d'excloure o només penalitzar; (2) tampoc no especifica si `pageSize` i `pageNum` han de ser obligatoris amb `pageSize > 0` i `pageNum >= 0` (`400` en cas contrari) o si han de tenir valors per defecte com a `GET /events` (`defaultPageSize = 20`, `pageNum = 0`); (3) `ListRecommendedEvents` a `recommendations.sql` calcula la puntuació, ordena i pagina (`LIMIT`/`OFFSET`) directament a PostgreSQL (generat amb `sqlc` v1.31.1), però encara no s'ha executat contra una BD PostgreSQL/Supabase real.
- **Opcions:** A) Excloure els esdeveniments on l'usuari ja està inscrit, puntuar a SQL com a mitjana per categoria de `(COALESCE(pes_preferència, 1.0) + LEAST(inscripcions_categoria * 0.5, 2.0))` + `LEAST(0.1 * LN(1 + inscripcions_globals), 0.5)` i exigir `pageSize > 0` i `pageNum >= 0` · B) Incloure els ja inscrits (penalitzats o no), ajustar pesos/topalls o posar valors per defecte de paginació.
- **Provisionalment:** A (`TODO(DP-034)` a `event_service.go` i `event_handler.go`).
- **Qui decideix:** backend + equip

### DP-035 · Fiabilitat de l'organitzador: font de les valoracions i llistat
- **Estat:** oberta
- **Obert per:** 2026-11-17 · Claude Code (Sonnet 5.5) · branca `feature/organizer-reliability` (US #59)
- **Context:** `reliability` = mitjana de `EventRatings.Rating` dels `UnofficialEvents` creats per l'usuari (`20-model-domini.md`: /fiabilitat); `null` si no n'hi ha. Per revisió de la PR #67 es llegeix de `Users.Rating`, que un trigger sobre `EventRatings` (migració 000017, amb backfill) recalcula a cada alta, edició o baixa de valoració. Nou `GET /users/{id}/ratings` (`id` o `me`) amb `event-id`, `event-title`, `rating`, `rating-date`.
- **Dubte:** (1) la revisió demanava calcular-ho des de `UserRatings`, però aquesta taula no té columna de puntuació (només rater, rated, event, ratingdate), així que la font continua sent `EventRatings`; (1b) el trigger és `SECURITY DEFINER` i no s'ha provat contra Supabase; (2) el llistat no exposa qui valora (privacitat) i és visible per a qualsevol usuari autenticat; (3) sense paginació; (4) la consulta no s'ha provat contra Supabase; `sqlc generate` v1.31.1 s'ha executat i només s'ha conservat `users.sql.go`.
- **Opcions:** A) EventRatings · B) UserRatings · C) mitjana de totes dues.
- **Provisionalment:** A.
- **Qui decideix:** equip

### DP-036 · Editar i eliminar la meva valoració (`/events/{id}/ratings/me`)
- **Estat:** oberta
- **Obert per:** 2026-11-18 · Claude Code (Sonnet 5.5) · branca `feature/rating-edit-delete-205` (Taiga #205, US #61)
- **Context:** `PUT /events/{id}/ratings/me` (cos `{"score": 1..5}`, el mateix que `POST`) → `200 {"user-id","event-id","score"}`; `DELETE /events/{id}/ratings/me` → `204`. L'usuari es resol de l'autenticació (només toca la seva valoració). Sense migració: `UPDATE`/`DELETE` sobre `EventRatings`. La fiabilitat de l'organitzador (`GetUserReliability`) és un `AVG` calculat en llegir, així que no cal recalcular res.
- **Dubte:** (1) `PUT` retorna `200` (el `POST` retorna `201`); (2) `404` tant si l'esdeveniment no existeix com si l'usuari no té valoració (mateix codi, missatge diferent); (3) `RatingDate` es conserva en editar (alternativa: posar-la a `now()`); (4) no es torna a comprovar R10 en editar/eliminar (la valoració ja existeix); (5) si s'ha de poder eliminar/editar una valoració d'un esdeveniment ja finalitzat o esborrat; (6) SQL no provat contra BD real.
- **Opcions:** A) `RatingDate` conservada · B) `RatingDate = now()` en editar.
- **Provisionalment:** A.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-037 · Cerca d'usuaris `GET /users?q=`
- **Estat:** oberta
- **Obert per:** 2026-11-18 · Claude Code (Opus 5.5) · branca `feature/cercar-usuaris` (Taiga #161)
- **Context:** `UserHandler.SearchUsers`, `user_service.SearchUsers`, `queries/user_search.sql`. (Obert com a DP-035; renumerada a DP-037 en fer merge de `develop`, que ja tenia DP-033 a DP-036.)
- **Dubte / supòsits:**
  1. Es cerca per «conté» (`ILIKE`) al nom d'usuari i al nom, sense distingir majúscules. Els comodins `%`, `_` i `\` es cerquen literalment. Ordre: nom d'usuari exacte, després els que comencen pel text i al final la resta, alfabèticament. No s'ignoren els accents (`Nuria` no troba `Núria`).
  2. «Comptes desactivats»: s'exclouen tots els usuaris amb un `AccountState` diferent d'`Active` (ara és l'únic estat que existeix; R6 en preveu el `Desactivat`).
  3. Bloquejos: s'exclouen en els dos sentits (qui ha bloquejat l'usuari que cerca i qui ell ha bloquejat), com fa `IsBlocked`.
  4. L'usuari que cerca no surt als resultats. Cal identitat (`401` sense).
  5. Paginació com `GET /events/search`: `pageNum` (des de 0) i `pageSize` (20 per defecte, màxim 50); `q` buit retorna una pàgina buida en lloc de tots els usuaris; `q` de més de 100 caràcters → `400`.
  6. Cada resultat només porta `id`, `username`, `name` i `profile-picture` (ni el correu ni si és amic).
  7. SQL no provat contra PostgreSQL/Supabase; `user_search.sql.go` s'ha escrit a mà en el format de sqlc.
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-038 · Estat d'un esdeveniment no oficial i modificació amb `PUT /events/{id}`
- **Estat:** oberta
- **Obert per:** 2026-11-18 · Claude Code (Opus 5.5) · branca `feature/modificar-esdeveniment` (Taiga #188)
- **Context:** (Obert com a DP-034 amb la migració 000017; renumerades a DP-038 i 000018 en fer merge de `develop`, que ja les tenia ocupades.) La tasca demana verificar l'«estat actiu», però la BD no tenia cap estat per als NoOficials (`20-model-domini.md`: `NoOficial.estat: Retirat, … TODO(confirmar)`). L'equip (Arnau) ha triat afegir una columna d'estat.
- **Dubte / supòsits:**
  1. Migració 000018: enum `UnofficialEventState ('Active', 'Withdrawn')` i columna `UnofficialEvents.State NOT NULL DEFAULT 'Active'`. Els esdeveniments existents queden `Active`. Els oficials no en tenen (R7: mai no poden estar Retirats).
  2. `PUT /events/{id}` respon `409 Conflict` si l'estat no és `Active`. L'ordre de comprovacions és: autoria i tipus (`403`) → estat (`409`) → camps i R5 (`400`).
  3. De moment cap endpoint no canvia l'estat (la retirada arribarà amb les denúncies, R7). L'estat no surt a les respostes JSON dels esdeveniments.
  4. No s'ha bloquejat `POST /events/{id}/image` ni `DELETE /events/{id}` per als esdeveniments retirats, ni s'amaguen dels llistats: fora de l'abast de #188.
  5. Pendent de confirmar si cal un estat `Cancelled` (cancel·lat pel creador), diferent de `Withdrawn`. → La Tasca #180 l'afegeix (DP-041).
  6. La migració i la consulta `GetUnofficialEventState` no s'han provat contra PostgreSQL/Supabase; `events.sql.go` s'ha escrit a mà en el format de sqlc (sense regenerar, pels ajustos manuals del fitxer).
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors.
- **Qui decideix:** equip (backend + frontend)
- **Resolució:**

### DP-039 · Recuperar la contrasenya: endpoint públic `POST /auth/password-reset`
- **Estat:** oberta
- **Obert per:** 2026-11-18 · Claude Code (Opus 5.5) · branca `feature/recuperar-contrasenya` (Taiga #118, part backend)
- **Context:** (Obert com a DP-033; renumerada a DP-039 en fer merge de `develop`, que ja tenia fins a la DP-038.) `password_reset_handler`, `password_reset_service`, `firebase_client.IdentityToolkitClient`. La tasca és sobretot de frontend (`sendPasswordResetEmail`, `ForgotPasswordScreen`); el backend hi afegeix poder fer-ho amb el nom d'usuari i un límit al servidor.
- **Dubte / supòsits:**
  1. Endpoint **públic** (qui ha oblidat la contrasenya no té sessió), muntat fora del router com el de Mobilicat. Cos `{"identifier": "..."}`: si conté `@` és un correu; si no, un nom d'usuari que es busca a la BD per obtenir-ne el correu.
  2. **Anti-enumeració:** respon `204` tant si el compte existeix com si no. Amb un nom d'usuari, els límits i els errors de Firebase tampoc no es comuniquen (un nom inexistent no arriba mai a Firebase). Una fallada de xarxa amb Firebase sí que retorna `502`.
  3. Enviament amb l'API REST de Firebase Auth (`accounts:sendOobCode`, `PASSWORD_RESET`) i la **Web API key** (`FIREBASE_WEB_API_KEY`; sense ella → `503`). L'Admin SDK no serveix: només genera l'enllaç i caldria un servei de correu propi. El correu i la pàgina de l'enllaç són les plantilles de Firebase, en català (`X-Firebase-Locale: ca`).
  4. Límit: 1 petició per identificador i per correu cada 60 s (`429` + `Retry-After`), en memòria (es perd en reiniciar i no es comparteix entre instàncies). Sense límit per IP. Firebase hi afegeix les seves quotes.
  5. El frontend (`FirebaseAuthRepository.sendPasswordResetEmail`) hauria de cridar aquest endpoint en lloc de `FirebaseAuth.sendPasswordResetEmail`, per poder acceptar el nom d'usuari. Pendent de la part FE.
  6. No provat contra Firebase real (sense la clau a l'entorn de desenvolupament): només tests unitaris amb `httptest`.
- **Opcions:** A) aquest endpoint · B) només el SDK de Firebase al client (sense nom d'usuari ni límit propi).
- **Provisionalment:** A.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-040 · Xat d'esdeveniment: taula `EventMessages` i `GET`/`POST /events/{id}/messages`
- **Estat:** oberta
- **Obert per:** 2026-11-19 · Claude Code (Opus 5.5) · branca `feature/xat-esdeveniment` (Taiga #147)
- **Context:** `message_handler`, `message_service`, `queries/event_messages.sql`, migració 000019. La tasca demanava una migració de la taula `event_messages`, però la taula ja existia com a `Messages` (migració 000001) amb la PK `(UserID, Event, DateSent)`, que és la clau R1 (autor + esdeveniment + dataEnviament). L'equip (Arnau) ha triat reanomenar-la.
- **Dubte / supòsits:**
  1. Migració 000019: `Messages` → `EventMessages` (com `EventRatings`), `DateSent DEFAULT now()` i índex `(Event, DateSent DESC)`. Es mantenen la PK i les FK. S'han actualitzat `DeleteUserMessages` i `DeleteEventMessages`.
  1b. **Compressió del text** (demanada per l'equip per estalviar espai a la BD): Postgres només comprimeix files de més d'~2 kB, que un missatge no arriba a fer, així que la comprimeix l'API (`message_codec.go`). `Message` passa a `bytea`: 1 byte de format (`0` = text UTF-8 tal qual, `1` = DEFLATE de `compress/flate`, sense dependències noves) + el text. Només es comprimeix si ocupa menys; els missatges curts (menys d'~100 bytes, la majoria) queden igual (+1 byte). Els llargs ocupen aproximadament la meitat. Conseqüències: el text ja no es pot llegir ni cercar des de SQL o el panell de Supabase (afecta, p. ex., futures denúncies de missatges); la BD només limita la mida (2..4001 bytes) i el límit de 1–1000 caràcters el comprova l'API; les files existents es converteixen al format `0`; el `down` no pot descomprimir els missatges en format `1` i els substitueix per `[missatge comprimit]`. L'alternativa que estalviaria més espai és esborrar els xats dels esdeveniments acabats fa N dies (tasca diària a `runDaily`), pendent de decidir.
  2. R11 també s'aplica a la lectura: només els inscrits poden veure el xat (`403` en tots dos casos, com R10 a les valoracions). «Inscripció activa» = existeix una fila a `SignUp` (desapuntar-se l'esborra).
  3. El creador d'un esdeveniment no oficial no hi té accés si no s'hi ha inscrit.
  4. No es comprova l'estat de l'esdeveniment (`Withdrawn`), ni si ja ha acabat, ni els bloqueigs entre usuaris: tots els inscrits veuen tots els missatges.
  5. Paginació: del més nou al més antic, `pageNum` des de 0, `pageSize` 50 per defecte i màxim 100. Sense temps real (el client fa polling).
  6. Dos missatges del mateix usuari al mateix esdeveniment en el mateix microsegon violen la clau R1 → `409`.
  7. Cada missatge porta `user-id`, `username`, `name`, `profile-picture`, `event-id`, `text` i `date-sent`.
  8. La migració i les consultes no s'han provat contra PostgreSQL/Supabase; `event_messages.sql.go` s'ha escrit a mà en el format de sqlc.
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-041 · Cancel·lar un esdeveniment no oficial (`POST /events/{id}/cancel`)
- **Estat:** oberta
- **Obert per:** 2026-11-19 · Claude Code (Opus 5.5) · branca `feature/cancellar-esdeveniment` (Taiga #180)
- **Context:** `EventHandler.CancelEvent`, `EventService.CancelUnofficialEvent`, `EventRepository.Cancel`, consultes `CancelUnofficialEvent` i `CreateCancellationNotifications`, migració 000020. (La DP-040 és a la PR #69 del xat.)
- **Dubte / supòsits:**
  1. Migració 000020: nou valor `Cancelled` a `UnofficialEventState` (diferent de `Withdrawn`, que és per denúncies, R7) i nou tipus de notificació `Cancelacio` a `NotificationTypes` (`NumNotificationTypes` passa a 4). El tipus s'insereix amb la migració perquè `NotificationRepository` esborra i recrea els tipus quan no n'hi ha `NumNotificationTypes`, i aquest esborrat fallaria si ja hi ha notificacions. El `down` no pot treure el valor de l'enum (Postgres no ho permet) i torna els cancel·lats a `Active`.
  2. Autoria com a `PUT`/`DELETE`: només el creador (`403` per a la resta i per als oficials). Ordre: autoria (`403`) → acabat (`409`) → estat (`409`).
  3. Només es pot cancel·lar un esdeveniment `Active` que no hagi acabat (darrer dia = `EndDate`, o `StartDate` si no en té, abans d'avui → `409`). Un esdeveniment en curs sí que es pot cancel·lar. Tornar-lo a cancel·lar dona `409`.
  4. El canvi d'estat i les notificacions van en una sola transacció; l'`UPDATE` només actua si l'estat encara és `Active`, així dues peticions alhora no generen notificacions duplicades.
  5. Es notifica un cop cada usuari inscrit, excepte el creador, amb el text «<títol> s'ha cancel·lat.» (en català, com els recordatoris). No es tenen en compte les preferències de notificació de `Settings`. Com que ja tenen una notificació de l'esdeveniment, `CreateReminders` ja no els enviarà el recordatori.
  6. Les inscripcions no s'esborren, l'esdeveniment segueix als llistats i el JSON de l'esdeveniment no mostra l'estat. Tampoc no es bloquegen les noves inscripcions, el xat ni la imatge d'un esdeveniment cancel·lat. Cal decidir-ho amb el frontend.
  7. Resposta `200 {event-id, state, notified-users}`. No hi ha manera de desfer la cancel·lació.
  8. La migració i les consultes no s'han provat contra PostgreSQL/Supabase; el codi de `sqlc` s'ha escrit a mà en el seu format.
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-042 · Bloquejar i desbloquejar usuaris (`/users/{id}/block`, `GET /users/me/blocked`)
- **Estat:** oberta
- **Obert per:** 2026-11-19 · Claude Code (Opus 5.5) · branca `feature/usuaris-bloquejats` (Taiga #108, part backend)
- **Context:** `user_handler/blocked_users.go`, `user_service/blocked_users.go`, `postgres/blocked_users.go`, `queries/blocked_users.sql`, migració 000021. La taula `Blocked` ja existia (000001: PK `(BlockingUser, BlockedUser)`, `CHECK` R2, FK a `Users` des de la 000009) i ja s'usava a `IsBlocked` (sol·licituds d'amistat) i a la cerca d'usuaris, però no hi havia cap endpoint. (La DP-040 i la DP-041 són a les PR #69 i #70.)
- **Dubte / supòsits:**
  1. Migració 000021: columna `DateBlocked` (`DEFAULT now()`; els bloquejos existents queden amb la data de la migració) per ordenar la llista, i índex per `BlockedUser`.
  2. R3: en bloquejar, en una sola transacció s'elimina l'amistat (les dues files de `Friendships`) i les sol·licituds `Pending` o `Accepted` entre tots dos passen a `Rejected` (es manté la `DateResolved` de les acceptades). No s'esborren perquè les notificacions socials les referencien.
  3. En desbloquejar no es recupera l'amistat: cal tornar a enviar una sol·licitud.
  4. L'usuari bloquejat no rep cap notificació. Bloquejar no amaga els esdeveniments, el xat ni les notificacions antigues de l'altre usuari; només impedeix les sol·licituds d'amistat (`IsBlocked`) i el treu de la cerca.
  5. Rutes: `POST /users/{id}/block` (`201` amb l'usuari bloquejat), `DELETE /users/{id}/block` (`204`) i `GET /users/me/blocked` (`200`, del més recent al més antic, sense paginació). `{id}` accepta UUID, Firebase UID o nom d'usuari, com `unfriend`. Codis: `400` R2, `404` usuari inexistent o no bloquejat, `409` ja bloquejat.
  6. La migració i les consultes no s'han provat contra PostgreSQL/Supabase; `blocked_users.sql.go` s'ha escrit a mà en el format de sqlc.
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-043 · Canviar idioma (#28): idioma de l'usuari i traducció d'esdeveniments
- **Estat:** oberta
- **Obert per:** 2026-11-19 · Claude Code (Sonnet 5.5) · branca `feature/change-language-28` (Taiga #28)
- **Context:** `translate_client`, `translation_service`, `translation_repository`, `handlers/language`, `queries/translations.sql`, migració 000022. Decisions ja preses per l'usuari: idiomes `ca`/`es`/`en` (original `ca`), servei traductor extern sobre Cloudflare Workers AI (`TRANSLATOR_URL`), cau a BD i idioma persistit a `Settings`.
- **Dubte / supòsits:**
  1. **Numeració de la migració:** `develop` ja té fusionades `000020` (`event_cancellation`) i `000021` (`blocked_users`), així que s'usa **000022** (`supabase/migrations/20261119000022_event_translations.sql`). Compte amb la PR #73 (`feature/settings-improvements`), que també porta una migració pendent: si es fusiona abans, caldrà renumerar aquesta.
  2. **Idioma de resolució:** `?lang` guanya; sense ell, l'idioma de `Settings` de l'usuari autenticat; sense usuari (o si no es pot identificar o llegir), l'original. Un usuari sense `POST /auth/sync` no rep `401` per això: simplement veu l'original. `ca` no crida mai el traductor.
  3. **Camps traduïts:** arran de la revisió de la PR #74 (Lluc), es tradueixen `title`, `subtitle`, `description`, `schedule`, `tickets` i `url-names` (separat per comes per traduir cada nom d'enllaç sense trencar la correspondència amb `related-urls`). Pendent de confirmar amb el frontend si s'acaba mostrant `subtitle`. `place`, `municipality`, `region`, `address`, etc. queden sense traduir. L'esdeveniment retornat per `POST`/`PUT /events` tampoc es tradueix (és el text de l'autor).
  4. **Cau:** `EventTranslations(Event, Lang, Title, Subtitle, Description, Schedule, Tickets, URLNames, SourceHash, UpdatedAt)` amb PK `(Event, Lang)`, `ON DELETE CASCADE` i RLS. `SourceHash` = SHA-256 dels sis camps originals separats per `0x00`; un canvi a qualsevol dels sis camps invalida la traducció. No hi ha caducitat ni esborrat de traduccions antigues.
  5. **Fallada de traducció:** es retorna el text original, es registra (`slog`) i no es desa res a la cau; amb `TRANSLATOR_URL` buit el client queda desactivat (`ErrDisabled`, no es registra per petició). Els esdeveniments sense cau d'una petició es divideixen en lots de 3 (fins a 4 en paral·lel, màxim 20 per petició) amb deduplicació dels textos repetits dins de cada lot i un timeout compartit de 12 s (`context.WithTimeout`, per sota del `WriteTimeout` de 15 s del servidor); cada lot es desa a la cau independentment, de manera que si un lot falla o expira, la resta igualment es tradueixen i es guarden. Cas del mapa: `GET /events/map` no té `LIMIT`, així que amb un mapa fred es tradueixen els primers 20 esdeveniments sense cau (els que ja són a la cau sempre es serveixen traduïts); la resta apareixen en català fins que la cau s'escalfi. El timeout de 15 s del client HTTP és només el límit superior.
  6. **Camp `Settings.Language`:** no s'ha regenerat `sqlc` (`models.go` té ajustos manuals). Les consultes noves són a `queries/translations.sql` i `sqlc/translations.sql.go` s'ha escrit a mà; `GetSettings`/`UpdateUserSettings` generats no coneixen la columna, així que `UserRepository` fa una consulta addicional per llegir-la, i en desar-la usa la consulta manual `UpdateSettings` (un sol `UPDATE` amb `ShowPlans`, `NotificationBefore` i `Language`, atòmic). Si es regenera `sqlc`, `Setting` guanyarà el camp `Language` i les consultes duplicades es podran fusionar.
  7. **Fora d'abast:** el xatbot (`assistant_handler`/MCP) no tradueix els esdeveniments ni respon en l'idioma de l'usuari; la qualitat de totes les traduccions automàtiques no s'ha revisat manualment.
  8. **Millores conegudes, no corregides:** (a) cada petició autenticada fa cerques d'usuari addicionals (resolució de Firebase UID → UUID i lectura de `Settings.Language`); (b) `language.Resolve` accepta el fallback de capçalera `X-User-ID` (com la resta de l'API en mode de proves), cosa que permetria llegir l'idioma d'un altre usuari amb només conèixer el seu ID; (c) no hi ha `singleflight`: peticions concurrents pels mateixos esdeveniments sense cau tradueixen i desen dues vegades.
  9. La versió inicial (títol i descripció) es va verificar contra PostgreSQL local i Cloudflare Workers AI; l'ampliació amb `Subtitle`, `Schedule`, `Tickets` i `URLNames` està verificada amb tests unitaris i queda pendent de re-provar contra PostgreSQL/Supabase i el Worker real.
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-044 · Repetir el test d'interessos (#30/#154): substitució R1, estat i selecció de preguntes
- **Estat:** oberta
- **Obert per:** 2026-11-21 · Antigravity (Gemini 4 Neon) · branca `feature/interest-test-retake-30` (Taiga #30 / #154)
- **Context:** `internal/repositories/postgres/queries/preferences.sql`, `internal/repositories/postgres/sqlc/preferences.sql.go`, `internal/repositories/postgres/preference_repository.go` (`GetQuestions`, `GetTestStatus`, `SaveTestAndPreferences`), `internal/services/preference_service/`, `internal/handlers/preference_handler/`, `api/openapi.yaml`.
- **Dubte / supòsits:**
  1. **Unicitat R1 sense migració:** `PreferenceTests` té PK `(UserID, DateTaken)` i no té restricció `UNIQUE (UserID)` a la BD. R1 (un sol `TestInteressos` actiu per usuari) s'aplica dins la transacció de `SaveTestAndPreferences` amb `LockUserPreferenceTest` (`pg_advisory_xact_lock`) i esborrant primer `PreferenceTestChoices` i `PreferenceTests` de l'usuari abans d'inserir el nou test (`TODO(DP-044)`). `GetTestStatus` llegeix `ORDER BY DateTaken DESC LIMIT 1`.
  2. **Selecció de preguntes (`GET /preferences/test`):** `GetPreferenceTestQuestions` a `queries/preferences.sql` filtra `btrim(e.title) != ''` i `e.images IS NOT NULL AND btrim(e.images) != ''`, agrupa per `COALESCE(MIN(ec.category), 0)`, fa round-robin aleatori (`ROW_NUMBER() OVER (PARTITION BY primary_category ORDER BY random())`) prioritzant esdeveniments amb categoria (`primary_category > 0`) i barrejant el resultat final. No s'exclouen esdeveniments acabats (`enddate`) ni no oficials cancel·lats/retirats (`UnofficialEvents.State`).
  3. **Recàlcul de pesos:** en repetir el test, els pesos de totes les categories es recalculen des de zero (`1.0` per defecte, ± `0.2` per resposta, rang `[0.1, 3.0]`); les categories absents al nou test tornen a `1.0`.
  4. **Proves d'integració contra BD:** totes les consultes s'han mogut a `queries/preferences.sql` i generat amb `sqlc generate` v1.31.1 (amb `sqlc_schema_compat.sql` per al `CREATE TYPE UnofficialEventState` del bloc `DO $$` de la migració 000018), però no hi ha tests d'integració automatitzats contra una BD PostgreSQL/Supabase local (verificat per compilació `sqlc`, revisió i proves unitàries amb fakes).
- **Opcions:** A) mantenir la substitució transaccional amb lock i la selecció actual a `preferences.sql` · B) afegir una migració amb `UNIQUE (UserID)` a `PreferenceTests` i filtrar per estat `Active` / dates futures.
- **Provisionalment:** A (`TODO(DP-044)` a `internal/repositories/postgres/preference_repository.go`).
- **Qui decideix:** backend + frontend
- **Resolució:**

### DP-045 · Fotos de perfil en un bucket privat amb URLs signades (#247)
- **Estat:** oberta
- **Obert per:** 2026-11-20 · Claude Code (Opus 5.5) · branca `feature/restringir-fotos-perfil` (Taiga #247)
- **Context:** `s3_client/avatar_storage.go`, `s3_client/resolve.go`, `user_service`, `message_service`, `auth_service`, `user_handler/error_mapper.go`, migració 000025. Abans no hi havia cap bucket ni variables `S3_*`: sense `S3_ENDPOINT`, `POST /users/me/avatar` no pujava res i desava una URL inventada (`https://media.s3.eu-west-1.amazonaws.com/avatars/...`). L'usuari (Arnau) ha creat el bucket privat `avatars` sense policies i una *secret key* nova.
- **Dubte / supòsits:**
  1. **Accés:** el bucket és privat i només hi accedeix el backend amb `SUPABASE_SECRET_KEY` (capçalera `apikey`; les claus `service_role` antigues, que són JWT, també van a `Authorization`). S'usa l'API REST de Storage (`/storage/v1/object/...`) en lloc del protocol S3 per no afegir l'SDK d'AWS ni signar amb SigV4.
  2. **Què es desa:** `Users.ProfilePicture` guarda la ruta `<uuid>/avatar-<unix ms>.<jpg|png|webp>` (extensió segons el `Content-Type`, no el nom del fitxer). Només es signen les rutes que encaixen amb aquest format **i** pertanyen a l'usuari de la fila; la resta de valors que no són URL `http(s)` s'amaguen.
  3. **Lectura:** cada resposta amb `profile-picture` (perfil, cerca, bloquejats, xat, `POST /auth/sync`) signa les rutes en una sola petició (`POST /object/sign/avatars`). TTL **1 h**; la URL es cacheja en memòria i es reutilitza mentre li queda ≥ 30 min, perquè el frontend pugui fer servir la cau d'imatges. Qualsevol usuari autenticat que vegi un altre usuari rep la URL (com abans); un bloqueig no invalida les URLs ja lliurades fins que caduquen.
  4. **Errors:** si no es pot signar (Storage caigut o sense configurar) la foto surt buida (al perfil, l'avatar generat de ui-avatars) i es registra; la petició no falla. Pujada: `503` sense configuració, `502` si Storage falla, `400` tipus invàlid.
  5. **`PATCH /users/me`:** `profile-picture` només accepta buit o una URL `http(s)` externa (màx. 2048). Les rutes del bucket es rebutgen perquè ningú no pugui apuntar a l'avatar d'un altre. Encara s'accepten URL externes arbitràries: cal decidir si es tanquen.
  6. **Esborrat:** en pujar una foto nova o canviar-la amb `PATCH` s'esborra l'anterior del bucket (best-effort), igual que a la baixa del compte (DP-031), ara amb una petició autenticada (ja no queda l'esborrat sense signar de la DP-031). Si l'`UPDATE` falla després de pujar, s'esborra l'objecte pujat.
  7. **Migració 000025:** posa a `NULL` les URLs inventades `https://*.s3.*.amazonaws.com/avatars/...`. No crea el bucket: les migracions incrustades també s'executen contra PostgreSQL local, sense l'esquema `storage`.
  8. **Fora d'abast:** els cartells d'esdeveniments (`UploadEventImage`) segueixen amb el codi antic i tampoc es pugen sense `S3_ENDPOINT`. Ho arregla la issue #360 (DP-064).
  9. **No provat contra Supabase real:** pujada, signatura i esborrat només estan provats amb tests unitaris (servidor HTTP fals); falta verificar el format de resposta de `/object/sign` i que la *secret key* nova només a `apikey` funciona. Frontend: la URL caduca, cal un `cacheKey` estable (p. ex. l'id de l'usuari) si es fa servir `CachedNetworkImage`.
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors.
- **Qui decideix:** frontend + backend
- **Resolució:**

### DP-046 · Millores del xatbot: selecció estructurada d'IDs, lots de 3 i exclusió d'esdeveniments ja mostrats
- **Estat:** oberta
- **Obert per:** 2026-11-21 · Antigravity (Gemini 4 Neon) · branca `fix/app-improvements-chatbot`
- **Context:** `internal/services/assistant_service/{assistant_service.go,prompt.go,tools.go,recommendations.go}` i `api/openapi.yaml`. (Nota: el servidor MCP `cmd/mcp` ja s'havia eliminat a DP-027.)
- **Dubte / supòsits:**
  1. **Selecció estructurada d'IDs amb etiqueta final (`[RECOMMENDED_IDS: id1, id2, id3]` / `[RECOMMENDED_IDS: none]`):** s'evita `response_format` JSON per compatibilitat amb tool calling a Groq i Gemini fallback i per no afegir rondes dins el timeout de 8 s. Si el model omet l'etiqueta, el servidor busca els títols candidats dins del text (per ordre d'aparició, màxim 3) i, com a últim recurs, limita a 3 els resultats no vistos de l'última cerca (`TODO(DP-046)`).
  2. **Exclusió d'esdeveniments ja mostrats sense tocar `sqlc/`:** `tools.go` augmenta `filter.Limit` (`desired + len(excludedIDs)`, màxim 250) i filtra en Go fins als 200 darrers IDs recomanats a la conversa (`history` carregat per `ListMessages`). Com que les converses encara no es reinicien (DP-017), els IDs s'acumulen a la conversa única de l'usuari fins al límit de 200 (`TODO(DP-046)`).
  3. **Flux conversacional (preguntes aclaridores vs recomanació directa):** aplicat al prompt del sistema (`prompt.go`) i verificat amb tests unitaris amb fakes; pendent de provar amb el model real (`TestEval` contra Groq/Gemini).
- **Opcions:** A) mantenir l'etiqueta `[RECOMMENDED_IDS: ...]` + filtratge en Go · B) passar a sortida JSON estructurada o filtre `NOT (e.ID = ANY(...))` a `queries/catalogue.sql` (regenerant `sqlc`).
- **Provisionalment:** A (`TODO(DP-046)` a `recommendations.go` i `tools.go`).
- **Qui decideix:** backend + equip
### DP-047 · Traducció del test d'interessos (`GET /preferences/test?lang=`) reutilitzant `EventTranslations`
- **Estat:** oberta
- **Obert per:** 2026-11-21 · Antigravity (Gemini 4 Neon) · branca `fix/app-improvements-lang`
- **Context:** `internal/services/translation_service/`, `internal/handlers/preference_handler/preference_handler.go`, `cmd/app/main.go`, `api/openapi.yaml`.
- **Dubte / supòsits:**
  1. **Mecanisme d'idioma i traducció:** es reutilitza el paràmetre `?lang=ca|es|en` (resolt amb `language.Resolve`: `?lang` guanya; si no, `Settings.Language` de l'usuari; si no, `ca`) i la taula de cau `EventTranslations` + `translate_client` (`TRANSLATOR_URL`) existents de #28 (DP-043), en lloc d'afegir una migració nova o cridar Groq.
  2. **Compartició de cau sense invalidar `EventTranslations`:** `TestQuestion` només conté `title` i `description` (no `subtitle`, `schedule`, `tickets` ni `url-names`), i no es regenera `sqlc/*`. Per evitar invalidar ni sobreescriure les traduccions completes de 6 camps desades per `TranslateEvents`, `TranslateTestQuestions` aprofita qualsevol fila existent d'`EventTranslations` que tingui `title` (i `description`, si l'original no és buida) no buits, sense comprovar el `SourceHash` de 6 camps. En cas de miss, tradueix `title` i `description` i desa un `SourceHash` dels 2 camps (si l'esdeveniment té més camps, un `GET /events/{id}` posterior l'actualitzarà automàticament amb els 6 camps). Limitació: si s'edita el títol/descripció d'un esdeveniment ja present a `EventTranslations`, el test veurà la traducció anterior fins que un endpoint d'`/events` la refresqui.
  3. **Límit de misses:** `maxQuestionMisses = 25` (en lots de 5) per poder traduir totes les 25 preguntes del test en una sola petició (només 2 camps per pregunta en lloc de 6).
  4. **Idioma al perfil (`Settings.Language`):** es reutilitza la columna existent `Settings.Language NOT NULL DEFAULT 'ca'` (migració 000022) i `GET`/`PATCH /users/me` sense duplicar camps ni tocar `sqlc/*`.
- **Opcions:** A) reutilitzar `EventTranslations` i `TranslationService` tal com està (`TODO(DP-047)`) · B) afegir els 4 camps addicionals a `GetPreferenceTestQuestions` (requereix regenerar `sqlc`) o una taula separada de traduccions per al test.
- **Provisionalment:** A (`TODO(DP-047)` a `internal/services/translation_service/translation_service.go`).
### DP-048 · Test d'interessos: onboarding només al registre, progrés parcial i represa
- **Estat:** oberta
- **Obert per:** 2026-11-21 · Antigravity (Gemini 4 Neon) · branca `fix/app-improvements-interest`
- **Context:** `migrations/000026_interest_test_progress.{up,down}.sql`, `supabase/migrations/20261121000026_interest_test_progress.sql`, `internal/repositories/postgres/queries/preferences.sql`, `internal/repositories/postgres/preference_repository.go`, `internal/services/preference_service/`, `internal/handlers/preference_handler/`, `api/openapi.yaml`.
- **Dubte / supòsits:**
  1. **Estat `prompted` al servidor:** migració `000026` afegeix `Users.InterestTestPrompted` amb `DEFAULT true` per als comptes ja existents (evita reobrir l'onboarding als usuaris antics en iniciar sessió) i `ALTER COLUMN ... SET DEFAULT false` per als nous registres (idempotent en re-execucions). Nou endpoint `POST /preferences/test/prompted` (`204 No Content`, idempotent) i camp `prompted` a `GET /preferences/test/status`.
  2. **Taula separada `PreferenceTestProgress`:** guarda les respostes parcials («Més tard») amb PK `(UserID, Event)` i `ON DELETE CASCADE` cap a `Users` i `Events` (RLS habilitat). Així un desat parcial (`POST /preferences/test` amb `{"answers": [...], "partial": true}`) acumula respostes per `ON CONFLICT DO UPDATE` sense sobreescriure ni esborrar un `PreferenceTests`/`UserPreferences` completat prèviament (R1). En completar (`partial: false`), es fusionen l'esborrany i les respostes noves (màx. 25), es recalcula `UserPreferences` sobre el conjunt complet, es substitueix `PreferenceTests`/`PreferenceTestChoices` i s'esborra `PreferenceTestProgress`.
  3. **Represa a `GET /preferences/test`:** quan hi ha files a `PreferenceTestProgress`, es retornen com a màxim `25 - answered_count` preguntes excloent els esdeveniments ja contestats, conservant el format d'array `[]TestQuestion` (compatible amb el paràmetre d'idioma en curs).
  4. **Consultes generades amb `sqlc`:** arran de la revisió de la PR #80, les 6 consultes noves de `queries/preferences.sql` s'han generat amb `sqlc generate` v1.31.1 (fent servir `sqlc_schema_compat.sql` per al bloc `DO $$` de la migració 000018) i `preference_repository.go` ja les invoca a través de `sqlc.Queries` sense SQL directe.
- **Opcions:** A) mantenir `Users.InterestTestPrompted` + taula `PreferenceTestProgress` amb `sqlc` · B) desar el progrés dins `PreferenceTests` amb una columna `Completed` (impediria pausar una repetició sense perdre el test anterior) o només en local al dispositiu.
- **Provisionalment:** A (`TODO(DP-048)` a `migrations/000026_interest_test_progress.up.sql` i `preference_service.go`).
- **Qui decideix:** backend + frontend
- **Resolució:**

### DP-049 · Traducció parcial o asimètrica de títols d'esdeveniments entre idiomes (`EventTranslations` / `translation_service`)
- **Estat:** oberta
- **Obert per:** 2026-11-21 · Antigravity (Gemini 4 Neon) · branca `fix/app-improvements` (incidència A4)
- **Context:** `internal/services/translation_service/translation_service.go`, `internal/clients/translate_client/translator_client.go`, `internal/repositories/postgres/queries/map_events.sql`, `internal/handlers/assistant_handler/`. Relacionada amb DP-043 i DP-047.
- **Diagnòstic (per què alguns títols surten traduïts en un idioma i no en un altre):**
  1. **Bugs clars corregits a `translation_service.go`:**
     - Si el servei traductor extern retornava cadenes buides o només espais per a camps no buits, `translateBatch` / `translateQuestionBatch` sobreescrivia el camp amb `""` i desava la fila corrupta a `EventTranslations` amb un `SourceHash` vàlid. Ara es conserva el text original per a aquell camp i no es desa cap fila incompleta a la cau.
     - Quan un esdeveniment ja tenia una traducció parcial de 2 camps (`Title`, `Description`) desada per `TranslateTestQuestions` (DP-047) i `TranslateEvents` / `TranslateMapEvents` intentava actualitzar-lo als 6 camps però quedava fora de `maxMisses` o el lot fallava/expirava, es descartava la traducció de 2 camps i es retornava el títol en català. Ara, si el `SourceHash` de 2 camps coincideix amb el text actual i l'actualització a 6 camps no s'ha completat, s'aplica el fallback dels camps ja traduïts a la cau.
  2. **Limitacions estructurals de disseny (no canviades per no tocar `sqlc/*` ni trencar límits de latència):**
     - **Cau independent per `(Event, Lang)` + límit `maxMisses = 20` + timeout compartit de 12 s + fallback parcial per lots (`batchSize = 3`, màx. 4 en paral·lel):** `GET /events` sol demanar `pageSize = 50` i `GET /events/map` no té límit, de manera que només els primers 20 esdeveniments sense cau d'una petició s'intenten traduir; si un lot falla o supera els 12 s, cau en català mentre els altres lots sí que queden a la cau. En canviar d'idioma, el client llança en paral·lel les peticions de llista, mapa, agenda i descobriment sense `singleflight` al servidor (DP-043 #8c), amplificant timeouts/429 del traductor i fent que un esdeveniment quedi en cau en `es` i no en `en` (o a l'inrevés).
     - **Precedència d'`OR` a `queries/map_events.sql` (línia 36):** `AND e.enddate is null or e.enddate > now()` sense parèntesis fa que `GET /events/map` ignori el requadre geogràfic per a esdeveniments futurs i retorni molt més de 20 esdeveniments sense cau per petició. No s'edita aquí perquè requereix regenerar `internal/repositories/postgres/sqlc/*`.
     - **Comportament del model NMT extern (`TRANSLATOR_URL`):** la traducció automàtica `ca→es` i `ca→en` de títols culturals curts o noms propis pot traduir un títol en castellà i deixar-lo intacte en anglès (o viceversa), i `EventTranslations` no té caducitat.
     - **Assistent cultural:** `POST /assistant/messages` i `GET /assistant/conversation` encara no tradueixen `recommended-events` (DP-043 #7).
- **Opcions:** A) mantenir les correccions defensives a `translation_service.go` i documentar les limitacions (actual) · B) pre-escalfar traduccions en background en ingerir esdeveniments de Gencat, afegir `singleflight` per `(eventID, lang)` i corregir els parèntesis de `map_events.sql` regenerant `sqlc`.
- **Provisionalment:** A (`TODO(DP-049)` a `internal/services/translation_service/translation_service.go`).
- **Qui decideix:** backend + equip
- **Resolució:**

### DP-050 · Notificacions push amb FCM (#275): contracte, outbox i preferència global
- **Estat:** oberta
- **Obert per:** 2026-11-20 · Claude Code (Opus 5.5) amb confirmació de l'usuari · branca `feature/push-notifications` (Taiga #275)
- **Context:** `push_handler`, `push_service`, `push_repository`, `firebase_client/push.go`, `queries/push_notifications.sql`, migració 000027, `cmd/app/main.go`. Decisions ja preses per l'usuari: totes les notificacions de la bústia (`Notifications`) s'envien també com a push; interruptor global `Settings.PushEnabled`; outbox cada 30 s amb caducitat de 24 h; títol segons el tipus. La part Flutter és d'un altre equip.
- **Dubte / supòsits:**
  1. **Contracte (pendent de validar amb el frontend):** `PUT /users/me/devices` amb `{"token", "platform": "android"|"ios"|"web"}` → `204` (upsert: un token ja registrat passa a l'usuari actual, p. ex. un mòbil compartit); `DELETE /users/me/devices/{token}` → `204` sempre (idempotent, per al tancament de sessió). Push: `notification.title`/`body` i `data` (tot cadenes) amb `notification-id`, `type` (nom del `NotificationType`), `event-id` i `friend-id` quan n'hi ha. `PATCH /users/me` accepta `push-enabled` i `GET /users/me` el retorna només al perfil propi.
  2. **Outbox:** `Notifications.PushedAt` marca el que ja s'ha enviat; un ticker (`PUSH_DISPATCH_INTERVAL`, per defecte 30 s) reclama lots de 100 amb `FOR UPDATE SKIP LOCKED` dins d'una transacció, envia i marca. No s'ha tocat cap servei que crea notificacions. La migració marca l'històric com a enviat. Es marquen sense enviar: usuaris amb `PushEnabled=false`, usuaris sense dispositius i les pendents de més de 24 h (`MaxPushAge`). Una fallada general de FCM o només errors transitoris deixen la notificació pendent per al següent tic (lliurament *at-least-once*: si falla el `MarkPushed` després d'enviar, es pot repetir un push).
  3. **Tokens no vàlids:** `UNREGISTERED`, `INVALID_ARGUMENT` i `SENDER_ID_MISMATCH` esborren el token. Per evitar que un payload invàlid esborri tokens bons, el cos es retalla a 1000 caràcters (`MaxBodyLength`).
  4. **Token o FID:** el SDK v4.22.0 declara obsolets els *registration tokens* en favor dels *Firebase Installation IDs*. Flutter encara obté tokens (`getToken()`) i FCM els accepta, així que el backend accepta tots dos: els que contenen `:` s'envien com a token (amb `//nolint:staticcheck`) i la resta com a FID. Quan l'app registri FIDs, es pot treure el camí dels tokens.
  5. **Títols:** Social → «Social», Recordatori → «Recordatori», Recomanacio → «Recomanació», Cancelacio → «Esdeveniment cancel·lat», altres → «AProp!». El cos és el `Text` de la notificació, que es desa en català: no es tradueix segons `Settings.Language` (relacionat amb DP-043).
  6. **Relació amb la PR #73 (US #19 Configurar les notificacions):** aquella PR filtra en crear les notificacions segons `AllowedNotifications`; com que el push replica la bústia, el filtre s'hi aplica sol. `PushEnabled` és independent (la notificació arriba a la bústia però sense push). Totes dues toquen `UpdateProfile`, `user_repository.UpdateSettings` i `openapi.yaml`: caldrà resoldre conflictes, i el `GET` de configuració de la #73 hauria d'incloure `push-enabled`.
  7. **Numeració de la migració:** inicialment era la 000024, però `develop` ja té de la 000023 a la 000026 (`allowed_notifications`, `correct_ratings`, `private_avatars` i `interest_test_progress`); s'ha renumerat a **000027** (`supabase/migrations/20261122000027_push_notifications.sql`) en fusionar `develop`.
  8. **`sqlc`:** `sqlc generate` falla al repositori (la 000020 fa `ALTER TYPE UnofficialEventState`, que sqlc no coneix) i `models.go` té ajustos manuals; s'ha generat en una còpia temporal i només s'ha copiat `sqlc/push_notifications.sql.go`. `PushEnabled` es llegeix i es desa amb consultes pròpies (com `Language`), i `UpdateSettings` ara fa les seves sentències en una transacció.
  9. **ADR:** si l'equip valida l'outbox, cal un ADR-0006.
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors, amb `TODO(DP-050)` a `push_service.go`, `firebase_client/push.go` i `user_repository.go`.
- **Qui decideix:** frontend (contracte i token/FID) + backend + equip (outbox, ADR)
- **Resolució:**

### DP-052 · Exportació a Google Calendar: calendari, dates i fallada parcial
- **Estat:** resolta 2026-12-03
- **Obert per:** 2026-12-02 · Cursor (Grok 4.7) · Taiga #200 (US #57)
- **Context:** `google_calendar_client`, `calendar_export_service`, `agenda_handler`, migració 000033 (`SignUp.ExportedGoogle` = exportadaGoogle). Contracte amb el frontend: `POST /users/me/agenda/export-google`, cos `{"access-token"}`, `200` `{"exported","skipped","failed"}`, `400`/`401`/`502`.
- **Dubte:**
  1. El calendari de destí és `primary`. L'US no diu si l'usuari en pot triar un altre.
  2. `Events.StartDate`/`EndDate` són `date`. S'envien com a esdeveniment de dia sencer. Google tracta `end.date` com a exclusiu, així que s'hi suma un dia (sense data de fi, dura un dia). No s'envia hora ni zona.
  3. `skipped` inclou els ja marcats, les activitats vençudes o sense data d'inici i les ja presents a Google (409); `exported` són les creades en aquesta petició.
  4. Una fallada de Google abans de qualsevol creació respon `502`; després d'una creació respon `200` amb `failed` igual al nombre d'activitats pendents del lot. Els IDs deterministes eviten duplicats en reintents/concurrència; un 409 es marca i compta com a `skipped`.
  5. Els 401/403 de Google responen `401 google token rejected`, diferenciat de l'error d'autenticació propi. El cos de petició té límit de 4 KiB. El token OAuth (`calendar.events`) viatja al cos i no es desa. El `WriteTimeout` del servidor és 15 s: una agenda llarga pot tallar la petició.
- **Opcions:** A) calendari `primary`, dia sencer i marcar el que ja s'ha creat abans de retornar `502` · B) calendari configurable i `dateTime` amb hora.
- **Provisionalment:** A. Continuen pendents la selecció del calendari de destí, el format d'esdeveniment (dia sencer o horari) i el límit de durada del lot. `TODO(DP-052)` a `calendar_export_service` i `google_calendar_client`.
- **Qui decideix:** equip + frontend
- **Resolució:** 2026-12-03 · s'adopta A: calendari `primary`, esdeveniments de dia sencer, `200` amb `failed` en fallades parcials i `502` només si no s'ha exportat res. El límit de 15 s del servidor es revisarà si apareixen agendes molt llargues.

### DP-053 · Perfil sense XP si falla el càlcul (#213)
- **Estat:** resolta 2026-12-03
- **Obert per:** 2026-12-02 · Antigravity (Gemini 4 Neon) · branca `feature/xp-profile-213` (Taiga #213)
- **Context:** `internal/services/user_service/user_service.go` (`GetUserProfile`, `xpSummary`). (DP-051 = valors d'XP; DP-052 reservada en una altra branca.)
- **Dubte:** si la consulta a `xp_service.GetUserXP` falla (p. ex. error de BD a `xp_gains`/`levels`), no està confirmat si `GET /users/me` i `GET /users/{id}` han de fallar (`500`) o servir igualment el perfil degradat.
- **Opcions:** A) registrar `slog.Warn` i retornar el perfil amb fallback `xp_model.CalculateLevel(0, nil)` (nivell 1, 0 XP i les 5 insígnies provisionals) · B) propagar l'error i retornar `500`.
- **Provisionalment:** A (`TODO(DP-053)` a `internal/services/user_service/user_service.go`), coherent amb el fallback dels avatars (`resolveAvatars`).
- **Qui decideix:** backend + frontend
- **Resolució:** 2026-12-03 · s'adopta A: si falla la consulta d'XP, el perfil es serveix amb nivell 1 i 0 XP i l'error es registra amb `slog.Warn`.

### DP-054 · El distintiu actiu guarda el número de nivell, no l'id de `levels` (#217)
- **Estat:** resolta 2026-12-03
- **Obert per:** 2026-12-02 · Cursor (Grok 4.7) · Taiga #217
- **Context:** migració `000030_user_active_badge`, `supabase/schemas/public/tables/users.sql`, `internal/services/user_service/active_badge.go`, `GetUserProfile`.
- **Dubte:** `Users.ActiveBadge` no pot ser FK a `levels(id)` perquè el nivell del perfil és el número de posició 1..5 (Tasca #213) i els id de `levels` poden no ser seqüencials. Tampoc està decidit què fer amb el distintiu si l'usuari baixa de nivell o es queda sense XP.
- **Opcions:** A) desar el número de posició (1..5) amb `CHECK`, sense FK; el distintiu seleccionat es conserva si el nivell baixa o l'XP es buida, i només es valida en seleccionar-lo contra `CurrentLevel.Number` · B) esborrar el distintiu quan el nivell actual queda per sota · C) FK a `levels(id)` i comparar amb `CurrentLevel.ID`.
- **Provisionalment:** A. El valor es conserva també si el càlcul d'XP falla i el perfil cau al nivell 1 (DP-053). `TODO(DP-054)` a la migració, l'esquema, `active_badge.go` i `GetUserProfile`.
- **Qui decideix:** backend + PO
- **Resolució:** 2026-12-03 · s'adopta A: es desa el número de posició 1..5 amb `CHECK` i sense FK. Un usuari només pot pujar de nivell: l'XP no es resta mai (`xp_gains.entity_id` no té FK en cascada a `events`), així que el distintiu triat sempre és d'un nivell assolit.

### DP-055 · Rol de moderador (`Users.IsAdmin`) i accés a la webapp d'administració (#333)
- **Estat:** oberta
- **Obert per:** 2026-12-06 · Claude Code (Opus 5.5) · branca `feature/admin-access-333` (Taiga #333, US #332)
- **Context:** migració `000034_admin_role`, `admin_middleware`, `admin_service`, `router.NewAdminGroup`, `cors_middleware`, `GET /admin/me`.
- **Dubte / supòsits:**
  1. **Rol:** columna booleana `Users.IsAdmin` (per defecte `false`) en lloc d'una taula `Administrators`: un moderador és un `Usuari` (el model de domini ho deixa com a `TODO(confirmar)`).
  2. **Designació segura:** no hi ha cap endpoint per donar o treure el rol. Ho fa algú de l'equip amb accés a Supabase: `UPDATE Users SET IsAdmin = true WHERE Email = '<correu>';`. La RLS de `Users` impedeix fer-ho des de clients externs.
  3. **Codis:** sense identitat o usuari no registrat → `401`; sense el rol → `403 admin role required`; moderador amb el compte no `Active` → `403 account is not active`. El rol es comprova primer, així un usuari normal no sap res més.
  4. **Grup `/admin/*`:** qualsevol ruta sota `/admin/` (fins i tot inexistent) passa per `RequireAdmin`; un no moderador rep `403` abans que `404`.
  5. **CORS:** nova variable `CORS_ADMIN_ORIGINS` (orígens de la webapp separats per comes) que s'afegeix a `CORS_ALLOWED_ORIGINS`. Amb el valor per defecte `*` no cal. El token va a la capçalera `Authorization`, no a galetes: no s'activen credencials CORS.
  6. **Mode local sense Firebase:** com a la resta de l'API, la capçalera `X-User-ID` identifica l'usuari; en aquest mode qualsevol pot fer-se passar per un moderador si en sap l'UUID. No afecta producció (amb credencials de Firebase el middleware no llegeix la capçalera).
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors (`TODO(DP-055)` a la migració 000034 i a `admin_middleware.go`).
- **Qui decideix:** backend + equip de la webapp (Tasca #334)
- **Resolució:**

### DP-056 · Denúncies: taula `Reports`, codis i límits (#173, #177)
- **Estat:** oberta
- **Obert per:** 2026-12-06 · Claude Code (Opus 5.5) · branca `feature/reports-173-177` (Taiga #173 i #177, US #41 i #44)
- **Context:** migració `000035_reports`, `report_service`, `report_handler`, `queries/reports.sql`.
- **Dubte / supòsits:**
  1. **Una sola taula** `Reports` amb `Type` (`User`/`Event`) i dues FK excloents (`ReportedUser`, `ReportedEvent` → `UnofficialEvents`) en lloc de dues taules: la llista de la webapp les barreja i les dues comparteixen estat i resolució.
  2. **Valors:** `State` `Pending`/`Accepted`/`Rejected` (el model de domini deixava `Rebutjada` per confirmar) i `Type` `User`/`Event`, en anglès com `UnofficialEventState`. Són `Varchar` amb `CHECK` (no `ENUM`) per evitar els blocs `DO $$` que sqlc no llegeix.
  3. **Moderador:** columna `ResolvedBy` (UUID d'un usuari amb `IsAdmin`, DP-055) i text lliure `Resolution`. `ExOfficio` marca les denúncies d'ofici (ja `Accepted`) de la moderació proactiva (#176, #339).
  4. **R15** amb `CHECK`: `DateResolved` existeix ⇔ `State ≠ Pending` i `DateResolved ≥ DateCreated`. `ResolvedBy` **no** és obligatori a la BD perquè passa a `NULL` si el moderador esborra el compte (RGPD); el backend sempre el desa en resoldre.
  5. **RGPD:** les denúncies s'esborren amb l'usuari o l'esdeveniment denunciat (`ON DELETE CASCADE`); el denunciant i el moderador passen a `NULL`.
  6. **Codis:** R14 (autodenúncia o esdeveniment propi) → `400`, com R2 al bloqueig; esdeveniment oficial/extern/retirat → `422`; denúncia pendent repetida del mateix denunciant → `409` (índexs únics parcials). Es poden denunciar esdeveniments cancel·lats i usuaris desactivats.
  7. **Límits:** motiu obligatori de com a molt 1000 caràcters; paginació `pageNum`/`pageSize` (20 per defecte, màx. 50) com `GET /users?q=`.
  8. **Filtre `user-id`** de `GET /admin/reports`: inclou les denúncies contra l'usuari i les dels esdeveniments que ha creat (historial de la fitxa d'usuari, US #338).
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors (`TODO(DP-056)` a la migració 000035 i a `report_service.go`).
- **Qui decideix:** backend + frontend (pantalles de denunciar) + webapp
- **Resolució:**

### DP-057 · Revisió i retirada d'esdeveniments no oficials des de la webapp (#336, #176)
- **Estat:** oberta
- **Obert per:** 2026-12-06 · Claude Code (Opus 5.5) · branca `feature/unofficial-review-336-176` (Taiga #336 i #176, US #335 i #43)
- **Context:** migració `000036_unofficial_event_review`, `moderation_service`, `moderation_repository`, `admin_handler/events.go`, `queries/moderation.sql`, `EventRepository.Update`/`UpdateImage`.
- **Dubte / supòsits:**
  1. **Estat de revisió** separat de l'estat del `NoOficial`: `UnofficialEvents.ReviewStatus` `Pending`/`Approved`/`Withdrawn` (`Varchar` amb `CHECK`), `ReviewedBy` i `ReviewedAt`. Retirar posa `Withdrawn` a `State` i a `ReviewStatus` alhora. Els esdeveniments existents comencen `Pending` (cap no s'havia revisat), excepte els ja retirats.
  2. **Tornar a `Pending`:** només si un esdeveniment `Approved` canvia de títol, descripció o imatge (també amb `POST /events/{id}/image`), comparant amb el valor desat dins la mateixa transacció. Canviar dates, lloc o categories no el torna al backlog.
  3. **Retirada d'ofici:** crea una denúncia `Event` `Accepted` amb `ExOfficio`, `Reporter` = moderador i `Resolution` «Esdeveniment retirat: <motiu>»; a més **accepta totes les denúncies pendents** sobre l'esdeveniment amb el mateix moderador. Es pot retirar un esdeveniment `Active` o `Cancelled`; ja `Withdrawn` → `409`.
  4. **Notificacions:** els inscrits (excepte el creador) reben una notificació de tipus `Cancelacio` («<títol> s'ha retirat.»), filtrada per `AllowedNotifications` com la cancel·lació. El creador rep sempre un avís amb el motiu de tipus nou `Administracio` (revisió de la PR #95): és un avís de moderació que no es pot desactivar, de manera que no surt a `GET /notificationtypes` ni a `allowed-notif-types` (`400` si s'hi envia) i no es filtra per `AllowedNotifications`. La migració 000036 l'insereix i `NumNotificationTypes` passa a 6.
  5. **Codis:** R14 (esdeveniment propi del moderador) → `403`; oficial o extern → `422`; inexistent → `404`. Aprovar un esdeveniment ja aprovat el torna a aprovar (actualitza revisor i data).
  6. **Regles dins la transacció:** el repositori bloqueja la fila (`FOR UPDATE`) i el servei hi aplica R14/R7 amb un *callback*, per evitar curses entre dos moderadors.
  7. **Paginació i ordre:** `pageNum`/`pageSize` (20, màx. 50); el backlog `Pending` va del més antic al més recent (FIFO), les altres llistes del més recent al més antic.
- **Opcions:** —
- **Provisionalment:** els supòsits anteriors (`TODO(DP-057)` a la migració 000036 i a `moderation_service.go`).
- **Qui decideix:** backend + webapp (Tasques web de #335 i #43) + PO
- **Resolució:**

### DP-058 · Alertes automàtiques de contingut il·lícit en text i imatge (#328, #330)
- **Estat:** oberta
- **Obert per:** 2026-12-06 · Claude Code (Opus 5.5) · branca `feature/content-moderation-328-330` (Taiga #328 i #330, US #306 i #307)
- **Context:** migració `000037_content_moderation`, `text_moderation_service`, `moderation_service/image_moderation.go`, `EventService.WithTextModerator`, `admin_handler/events.go`, `queries/moderation.sql`.
- **Dubte / supòsits:**
  1. **Text — filtre lèxic propi**, sense servei extern (cap clau ni cost, determinista i provable): llista de termes en català, castellà i anglès per categories amb pes (contingut sexual 0,9; violència o odi 0,9; drogues 0,8; armes 0,8; insults 0,6; estafa o spam 0,55). Normalitza minúscules, accents, `l·l`, *leetspeak* entre lletres (`p0rn0`) i lletres repetides (`merdaaa`). Puntuació = pes de la pitjor categoria + 0,05 per cada altre terme (màx. 1); avís a partir de **0,5**. Les paraules ambigües («coca», «porros», «crack», «matar», «speed») s'han deixat fora a consciència per evitar falsos positius. És darrere la interfície `Checker`: es pot canviar per un classificador (p. ex. un model de Groq) sense tocar la resta.
  2. **Quan es comprova el text:** en crear i en editar un `NoOficial` (de manera síncrona, amb un límit de 5 s), i a l'arrencada per als esdeveniments que encara no s'havien comprovat (*backfill*). Un error de la comprovació **mai no fa fallar** la petició: només es registra al log. `TEXT_MODERATION=off` la desactiva. Si una edició canvia el títol o la descripció, la mateixa transacció d'`EventRepository.Update` posa `TextCheckedAt = NULL` (revisió de la PR #96), de manera que si la comprovació posterior falla o està desactivada el *backfill* de la propera arrencada el torna a revisar; l'alerta anterior es manté fins llavors. Els termes del lèxic es normalitzen com el text (els números es conserven com a paraules per a «ak 47» i una paraula d'una sola lletra repetida en conserva tres, «xxx»), i un test comprova que cada terme coincideix amb si mateix.
  3. **Una alerta no bloqueja res:** l'esdeveniment es publica igual; l'alerta només el posa a la llista prioritària (`GET /admin/events/unofficial?flagged=true`, ordenada pel risc més alt de text o imatge). El moderador decideix amb `approve`/`withdraw` (DP-057). L'alerta no crea cap denúncia: la denúncia d'ofici només es crea en retirar.
  4. **Imatge — nsfwjs al navegador de la webapp** (com diu la tasca): el backend no descarrega ni analitza imatges. La webapp envia les prediccions a `POST /admin/events/{id}/image-scan` (`{"image": "<URL analitzada>", "predictions": [{"class-name": "Porn", "probability": 0.93}, ...]}`) i el backend en calcula l'alerta: la classe de risc (`Porn`, `Hentai`, `Sexy`) amb més probabilitat, avís a partir de **0,6**. Només es desa si `image` encara és la imatge de l'esdeveniment (si no, `409`); una imatge nova esborra l'anàlisi perquè es torni a fer (`image-scanned=false`).
  5. **CORS de les imatges:** nsfwjs ha de llegir els píxels, i per això la imatge ha d'arribar amb CORS. Les imatges pujades amb `POST /events/{id}/image` són al bucket públic de Supabase Storage, que ja respon amb `Access-Control-Allow-Origin: *`. **No s'ha fet cap proxy d'imatges al backend**, per no obrir un SSRF. Si una imatge externa no es pot llegir, la webapp no la pot analitzar i l'esdeveniment queda amb `image-scanned=false`.
  6. **R14 també aquí:** un moderador no pot desar l'anàlisi d'un esdeveniment propi (`403`), perquè no pugui treure's una alerta.
- **Opcions:** text amb un LLM (Groq) en lloc del filtre lèxic (més context, però cost, latència i no determinista); anàlisi d'imatge al backend (requereix TensorFlow o un servei extern).
- **Provisionalment:** els supòsits anteriors (`TODO(DP-058)` a la migració 000037, a `text_moderation.go` i a `image_moderation.go`).
- **Qui decideix:** backend + webapp (Tasques web de #306 i #307) + moderadors per als llindars i el lèxic
- **Resolució:**

### DP-059 · Desactivació d'usuaris i resolució de denúncies (#339, #175)
- **Estat:** oberta
- **Obert per:** 2026-12-06 · Claude Code (Opus 5.5) · branca `feature/user-moderation-339-175` (Taiga #339 i #175, US #338 i #42)
- **Context:** migració `000038_user_moderation`, `moderation_service/users.go`, `user_moderation_repository.go`, `queries/user_moderation.sql`, `admin_handler/users.go`, `auth_service.ResolveUserID`, `firebase_client.AccountDisabler`.
- **Dubte / supòsits:**
  1. **Estat `Deactivated`** a `AccountStates` (l'UML diu «Desactivat» sense el valor actiu: `Active`), amb `DeactivatedBy`, `DeactivatedAt` i `DeactivationReason` a `Users`.
  2. **R6:** desactivar sense denúncia crea una DenúnciaUsuari d'ofici `Accepted` amb el motiu (com la retirada d'ofici, DP-057) i accepta totes les pendents contra l'usuari. Acceptar una denúncia (`POST /admin/reports/{id}/resolve`) desactiva amb aquesta denúncia, sense crear-ne cap d'ofici.
  3. **R7:** es retiren tots els no oficials de l'usuari que no ho estiguessin (`Active` i `Cancelled`), marcats amb `WithdrawnByDeactivation` i el seu `PreviousState`. Només es notifiquen els inscrits dels que eren actius (els cancel·lats ja ho van ser). **No es resolen** les denúncies pendents sobre aquests esdeveniments: queden per als moderadors.
  4. **Reactivar** (`POST /admin/users/{id}/reactivate`, no demanat explícitament però necessari per desfer errors): el compte torna a `Active`, els esdeveniments retirats per la desactivació recuperen l'estat i tornen al backlog `Pending`; els retirats un per un continuen retirats. Les denúncies acceptades no es toquen (R6 només obliga mentre està desactivat).
  5. **R14:** un moderador no es desactiva ni es reactiva a si mateix (`403`) i no resol denúncies contra ell ni sobre els seus esdeveniments. **Supòsit afegit:** un moderador tampoc no pot desactivar un altre moderador (`403`; primer cal treure-li el rol `IsAdmin`), per evitar que dos moderadors es desactivin entre ells. Sí que pot rebutjar una denúncia contra un altre moderador.
  6. **Firebase:** després del commit es deshabilita el compte i se'n revoquen els *refresh tokens* (el middleware ja usa `VerifyIDTokenAndCheckRevoked`). És *best effort*: si falla, la resposta porta `firebase-synced: false` i l'API rebutja igualment l'usuari, perquè `ResolveUserID` comprova l'estat a la BD (`403 account deactivated`, també a `POST /auth/sync`). Sense credencials de Firebase (desenvolupament) només hi ha el bloqueig de la BD.
  7. **Bloquejos:** es bloqueja primer l'usuari o l'esdeveniment i després la denúncia, en el mateix ordre a totes les operacions, per evitar *deadlocks* entre dos moderadors.
  8. **Denúncia acceptada sobre un esdeveniment retirat per la desactivació** (revisió de la PR #97): l'esdeveniment ja és `Withdrawn` i no es torna a retirar, però s'esborren `WithdrawnByDeactivation` i `PreviousState`, de manera que una reactivació posterior del creador **no el restaura** (R7, R15).
  9. **`403 account deactivated` al contracte:** és a `components/responses/AccountDeactivated` de l'OpenAPI, a la descripció general i a totes les operacions autenticades que no tenien un `403` propi (les que ja en tenien, com `/admin/*`, el cobreixen amb la descripció general).
  10. **Dret de supressió (RGPD) d'un compte desactivat** (revisió de la PR #97): **provisionalment, un usuari desactivat no pot fer `DELETE /users/me`** (`403 account deactivated`). Motius: (a) normalment no pot ni obtenir un token, perquè la desactivació deshabilita el compte de Firebase; (b) esborrar el compte eliminaria les dades que justifiquen la desactivació (denúncies, esdeveniments retirats) mentre la decisió de moderació pot ser revisada. La supressió es pot sol·licitar per un altre canal (contacte de l'equip) i un moderador pot reactivar el compte perquè l'usuari l'esborri, o esborrar-lo des de la BD.
- **Opcions:** permetre desactivar moderadors (amb una confirmació a la webapp); resoldre també les denúncies d'esdeveniments en desactivar; permetre `DELETE /users/me` a un compte desactivat (caldria un camí d'autenticació que accepti els comptes desactivats només per a aquesta ruta, i decidir què es conserva de les denúncies) o un endpoint de moderador per esborrar-lo.
- **Provisionalment:** els supòsits anteriors (`TODO(DP-059)` a la migració 000038 i a `user_handler.DeleteMyAccount`).
- **Qui decideix:** backend + webapp (Tasques web de #338 i #42) + PO
### DP-060 · Límits de longitud dels camps d'esdeveniment que el formulari no limita
- **Estat:** oberta
- **Obert per:** 2026-12-07 · Cursor (Grok 4.7) · Taiga #291
- **Context:** `POST /events` i `PUT /events/{id}`, `event_service.validateUnofficialEvent`, formulari `create_activity_view_model.dart`.
- **Dubte:** el formulari limita títol (80), descripció (1000), indicacions (200, desades a `address`), nota d'horari (120; l'horari desat inclou l'hora i arriba a 140) i categories (3), i exigeix `http`/`https` a l'enllaç en línia. No hi ha `maxLength` per a `subtitle`, `municipality`, `tickets`, `url`, `tickets-url`, `related-urls`, `url-names`, `email`, `phone`, `postal-code`, `region`, `images` ni `videos`. `place` tampoc no és un camp del formulari: el client només el mostra junt amb `address`.
- **Opcions:** A) limitar només el que el formulari limita, i `place` amb el mateix màxim que les indicacions (200) · B) inventar un màxim comú per a la resta de textos.
- **Provisionalment:** A. `TODO(DP-060)` a `validateUnofficialEvent`. No s'ha inventat cap màxim per als camps sense límit al client.
- **Qui decideix:** backend + frontend
- **Resolució:**

### DP-061 · Traducció dels avisos d'Administració amb una cau en memòria (#355)
- **Estat:** oberta
- **Obert per:** 2026-12-08 · Claude Code (Opus 5.5) · branca `feature/fix-avisos-multiidioma-355` (Taiga #355, revisió de la PR #110)
- **Context:** `translation_service.TranslateNotifications`, `translateAdminNotificationTexts`, `textCache`.
- **Dubte:** el text dels avisos `Administracio` inclou el motiu lliure del moderador, que no depèn de cap esdeveniment, i per això no es pot desar a `EventTranslations` (clau per esdeveniment i `SourceHash`). Els altres tipus només tradueixen `event-title`; el seu `text` es queda en català.
- **Opcions:** A) cau en memòria per procés, clau (idioma, SHA-256 del text) · B) taula nova `NotificationTranslations` persistent.
- **Provisionalment:** A. Màxim 512 entrades (en arribar-hi es buida sencera) i 25 traduccions noves per petició dins el límit de 12 s; es perd en reiniciar, i cada instància té la seva. Si falla la traducció es retorna el text en català i no es desa. `TODO(DP-061)` a `translation_service.go`.
- **Qui decideix:** backend
- **Resolució:**

### DP-062 · Política de capçaleres de seguretat i de memòria cau de l'API
- **Estat:** oberta
- **Obert per:** 2026-12-09 · Claude Code (Opus 5.5) · branca `feature/capcaleres-seguretat` (Taiga #304)
- **Context:** `internal/middleware/security_headers_middleware`, `cmd/app/main.go` (`http.Server.Handler`).
- **Dubte:** quina política de memòria cau volem (totes les respostes porten dades d'un usuari autenticat, però el catàleg d'esdeveniments es podria guardar uns segons) i si l'API ha d'enviar `Strict-Transport-Security` o ho fa el proxy/plataforma que acaba el TLS.
- **Opcions:** A) `Cache-Control: no-store` a tot arreu, sense HSTS · B) `private, max-age=N` als `GET` del catàleg i `no-store` a la resta · C) afegir també `Strict-Transport-Security: max-age=63072000` des de l'API.
- **Provisionalment:** A. `no-store` per defecte a totes les respostes (un handler el pot sobreescriure posant el seu `Cache-Control` abans d'escriure) i sense HSTS. `TODO(DP-062)` a `security_headers_middleware.go`.
- **Qui decideix:** backend
- **Resolució:**

### DP-063 · Orígens CORS permesos (sense comodí `*`)
- **Estat:** oberta
- **Obert per:** 2026-12-09 · Claude Code (Opus 5.5) · branca `fix/cors-origens` (Taiga #295)
- **Context:** `cors_middleware.ParseOrigins` i `cors_middleware.New`, `cmd/app/main.go`, `.env.example`.
- **Problema:** l'API responia `Access-Control-Allow-Origin: *` (p. ex. al *preflight* `OPTIONS /events`). El risc és baix perquè l'autenticació va per `Authorization: Bearer` i no per galetes, però qualsevol origen podia llegir les respostes si tenia un token.
- **Canvi:** ja no hi ha valor per defecte `*`. Només es permeten els orígens de `CORS_ALLOWED_ORIGINS` i `CORS_ADMIN_ORIGINS` (comparació exacta, sense distingir majúscules). Si no n'hi ha cap, cap navegador pot cridar l'API (rs/cors interpretaria una llista buida com «qualsevol origen», per això es fa servir `AllowOriginFunc`). El comodí `*` s'ignora amb un avís al log. L'app mòbil i curl no envien `Origin` i no els afecta.
- **Dubte:** no consta al repositori el domini de producció del frontend web ni de la webapp d'administració (`admin.aprop.cat` només surt com a exemple).
- **Provisionalment:** els dominis es configuren al desplegament (Render, `api-aprop.onrender.com`). **Cal definir `CORS_ALLOWED_ORIGINS` i/o `CORS_ADMIN_ORIGINS` abans de desplegar**; si no, la webapp del navegador deixarà de poder cridar l'API. `TODO(DP-063)` a `cmd/app/main.go`.
- **Qui decideix:** backend + equip de la webapp/desplegament
- **Resolució:**

### DP-064 · Cartells d'esdeveniments en un bucket públic de Supabase Storage (#360)
- **Estat:** oberta
- **Obert per:** 2026-12-11 · Claude Code (Opus 5.5) · branca `feature/fix-imatges-esdeveniments-360` (Taiga issue #360)
- **Context:** `s3_client/event_image_storage.go`, `s3_client/s3_client.go`, `event_service.UploadEventImage`, `event_handler/error_mapper.go`, `cmd/app/main.go`, migració 000044. Fins ara `POST /events/{id}/image` no pujava res sense `S3_ENDPOINT` (no estava configurada) i desava una URL inventada (`https://media.s3.eu-west-1.amazonaws.com/events/<id>/poster-<s>.<ext>`, d'un bucket d'AWS que no és nostre): l'API responia `201` però la imatge no es veia enlloc. Amb `S3_ENDPOINT` tampoc funcionava, perquè feia un `PUT` sense signar. És el punt 8 de la DP-045.
- **Dubte / supòsits:**
  1. **Bucket públic:** els cartells es pugen amb l'API REST de Storage (la mateixa `SUPABASE_URL` i `SUPABASE_SECRET_KEY` que els avatars) al bucket **públic** `event-images` (`S3_EVENT_IMAGE_BUCKET`), i `Events.Images` desa la URL pública `<SUPABASE_URL>/storage/v1/object/public/event-images/events/<id>/poster-<ms>.<ext>`. Així el frontend i la webapp (nsfwjs) la carreguen sense clau ni URLs signades, igual que les imatges de la Generalitat. Contrapartida: qualsevol persona amb la URL veu el cartell, també d'un esdeveniment retirat o esborrat.
  2. **Creació del bucket:** la migració 000044 l'insereix a `storage.buckets` (públic, 5 MB, JPEG/PNG/WebP) només si existeix l'esquema `storage` (Supabase), i si l'usuari de la BD no hi té permís només deixa un `NOTICE` per no aturar l'arrencada. En aquest cas, o si es canvia `S3_EVENT_IMAGE_BUCKET`, s'ha de crear a mà (Storage > New bucket, *Public bucket* activat). `TODO(DP-064)` a la migració.
  3. **Errors:** sense `SUPABASE_URL`/`SUPABASE_SECRET_KEY` la pujada respon `503` (abans `201` amb la URL inventada); si Storage falla (p. ex. el bucket no existeix), `502`. En cap dels dos casos es toca `Events.Images`.
  4. **Dades existents:** la migració 000044 posa a `NULL` les URLs inventades `https://*.s3.*.amazonaws.com/events/...` i reinicia l'anàlisi nsfwjs d'aquells esdeveniments. Els fitxers no es van pujar mai: els creadors han de tornar a pujar el cartell.
  5. **Configuració eliminada:** `S3_BUCKET`, `S3_REGION`, `S3_ENDPOINT` i `S3_PUBLIC_URL` ja no es llegeixen.
  6. **Fora d'abast:** en substituir un cartell o esborrar l'esdeveniment, l'objecte anterior es queda al bucket (els avatars sí que s'esborren). `x-upsert: false` i el nom amb mil·lisegons eviten sobreescriure'n cap.
  7. **No provat contra Supabase real:** la pujada només està provada amb tests unitaris (servidor HTTP fals) i la migració no s'ha executat contra Supabase (falta verificar el permís sobre `storage.buckets` i les columnes `file_size_limit`/`allowed_mime_types`).
- **Opcions:** A) bucket públic amb URL fixa · B) bucket privat amb URLs signades com els avatars (cal signar a totes les respostes amb `images`).
- **Provisionalment:** A.
- **Qui decideix:** backend + frontend

### DP-065 · Sanitització dels camps de text i dels enllaços d'una activitat (#299)
- **Estat:** oberta
- **Obert per:** 2026-12-09 · Claude Code (Opus 5.5) · branca `feature/sanititzar-camps-299` (Taiga #299)
- **Context:** `event_service.validateUnofficialEventContent` (`text_sanitize.go`), `normalizeUnofficialEvent`, `response.WriteJSON`. `POST /events` i `PUT /events/{id}`.
- **Dubte:** com tractar a l'entrada el contingut que és perillós si es mostra fora de l'app Flutter (webapp de moderació, correus, exports): rebutjar-lo, netejar-lo (treure etiquetes) o desar-lo tal qual i escapar-lo només a la sortida. També quins caràcters es consideren perillosos.
- **Opcions:** A) rebutjar amb `400` l'HTML, els caràcters de control i els enllaços no `http(s)` · B) treure les etiquetes i desar el text net (canvia el que l'usuari ha escrit sense avisar) · C) desar-ho tot i escapar només a cada sortida HTML.
- **Provisionalment:** A, més l'escapament que ja fa la sortida:
  1. **Marques HTML:** es rebutja un `<` seguit d'una lletra ASCII, `/`, `!` o `?` (inici d'etiqueta, comentari o *doctype*) a tots els camps de text. `Nens <12 anys`, `< 5 €` i `x<3` (dígit, espai) s'accepten; `a<b` es rebutja.
  2. **Caràcters de control** (categoria Unicode `Cc`) i **controls bidireccionals** (U+202A–U+202E, U+2066–U+2069) i UTF-8 invàlid: rebutjats. La descripció i `tickets` admeten salt de línia i tabulació. Els salts de línia `\r\n` i `\r` es desen com a `\n`.
  3. **Emojis** i la resta d'Unicode imprimible (inclosos ZWJ i selectors de variació) **s'accepten**: no són perillosos per si mateixos i l'app els mostra bé.
  4. **Enllaços** (`url`, `tickets-url`, `related-urls`, `images`, `videos`; `related-urls`, `images` i `videos` separats per comes com a les Dades Obertes): han de ser `http`/`https` absoluts, sense espais, cometes, `<`, `>` ni accent greu. Això evita `javascript:` o `data:` en un `href` de la webapp.
  5. **Sortida:** `response.WriteJSON` ja escapa `<`, `>` i `&` com a seqüències `\u003c`, `\u003e` i `\u0026` (comportament per defecte d'`encoding/json`); un test ho fixa. Escapar el text en pintar-lo en HTML és responsabilitat de cada client (webapp, plantilles de correu) i **no** es fa al backend, que no genera HTML.
  6. **Fora d'abast:** les dades ja desades no es revisen (no hi ha migració de neteja); els esdeveniments oficials de la Generalitat no passen per aquesta validació; altres textos d'usuari (missatges del xat, noms i biografia, motius de denúncia) tampoc no es validen encara.
- **Qui decideix:** backend + webapp + PO
- **Resolució:**

### DP-066 · La cerca en castellà i anglès depèn de traduccions ja desades (#363)
- **Estat:** oberta
- **Obert per:** 2026-12-12 · Cursor (Grok 4.7) · Taiga #363
- **Context:** `internal/repositories/postgres/queries/search.sql` (`SearchEventsWithRelevance`, `CountSearchEvents`) i la taula `EventTranslations`.
- **Dubte:** amb `lang=es` o `lang=en`, el títol i la descripció traduïts només encaixen si ja existeix la fila de `EventTranslations` d'aquell idioma. Aquestes files es creen de manera mandrosa, quan algú demana la traducció de l'esdeveniment, així que un esdeveniment que encara no s'ha traduït no es troba pel text traduït (el títol, la descripció, el lloc i el municipi en català sí que es comparen sempre). La cerca tampoc mira `SourceHash`: una traducció obsoleta, amb el text en català ja canviat, continua encaixant.
- **Opcions:** A) deixar la cerca sobre la cau tal com està i documentar-ho · B) traduir sota demanda els candidats abans de cercar · C) ignorar les files amb `SourceHash` desfasat, o indexar el text traduït en crear o modificar l'esdeveniment.
- **Provisionalment:** A. `TODO(DP-066)` a `search.sql`.
- **Qui decideix:** backend
- **Resolució:**

### DP-067 · Deduplicació d'esdeveniments oficials multi-seu de Gencat i `excludeIds` a `GET /events/popular` (#362)
- **Estat:** oberta
- **Obert per:** 2026-12-12 · branca `fix/activitats-duplicades-362` (Taiga issue #362)
- **Context:** `migrations/000046_deduplicate_official_events`, `queries/events.sql`, `queries/recommendations.sql`, `queries/search.sql`, `event_repository.go` (`CreateOrReplace`, `GetPopular`), `event_handler.go` (`GetPopularEvents`), `gencat_client.go`.
- **Dubte / supòsits:**
  1. **Esdeveniments oficials multi-seu a Gencat:** el dataset `rhpv-yr4f` retorna diverses files amb el mateix `codi` i títol però diferent `espai`/`municipi` (p. ex. «9è Festival Reteena» en 5 cinemes, «Vesprades teatrals» en 4 municipis). A més, `EqualEventExists` comparava totes les 26 columnes i qualsevol actualització de Gencat inseria una fila nova.
  2. **Estratègia triada (relacionada amb DP-005):** `CreateOrReplace` fa upsert per `(code, place, municipality)` (amb fallback a `EqualEventExists` només si `code <= 0`), conservant una fila per seu perquè el mapa (`GET /events/map`) mostri totes les ubicacions, i els llistats/feeds (`GET /events`, `GET /events/popular`, `GET /events/recommended`, `GET /events/search` + `CountSearchEvents`) dedupliquen per `oe.code` (sense tocar no oficials ni astronòmics amb `code IS NULL`). La migració `000046` només elimina duplicats exactes de `(code, place, municipality)` sense referències d'usuari (conserva qualsevol fila amb inscripcions, valoracions, missatges o notificacions). Entre les còpies sense referències es conserva la de `id` més baix, que és la que torna a actualitzar `FindOfficialEventByCodeAndLocation`.
  3. **Solapament entre «Per a tu» i «Destacades»:** `GET /events/popular` no exclou automàticament les recomanacions de l'usuari perquè el backend no sap si el client mostra «Per a tu» ni quants elements hi mostra (i `GET /events/popular` també s'usa de manera independent). S'hi ha afegit el paràmetre opcional `excludeIds` (llista d'IDs positius separats per comes o repetits, màx. 100; exclou també altres seus oficials amb el mateix `code`) perquè el frontend pugui excloure les activitats de «Per a tu» sense trencar la paginació.
  4. **Clau d'upsert i dates d'inici (dades reals, consultades el 2026-12-12 a `rhpv-yr4f`):** entre els esdeveniments actius (`data_fi IS NULL OR data_fi >= avui`, 1.609 files) només 1 grup `(codi, espai, municipi)` té més d'una fila i cap té més d'una `data_inici`; per tant la clau no fusiona ara activitats actives amb dates diferents i no s'hi afegeix la data d'inici. Considerant tot l'històric (69.940 files), 646 grups tenen diverses `data_inici` (reedicions d'un mateix `codi`): amb l'upsert, la reedició sobreescriu la fila anterior (que ja ha acabat). Si Gencat comencés a publicar dues dates actives simultànies amb el mateix `codi`/espai, caldria afegir `start-date` a la clau.
  5. **La migració `000046` també conserva** les files referenciades per `PreferenceTestProgress` (té `ON DELETE CASCADE`). `num-signups` de `/events/popular` es calcula per la seu triada, no per tot el `code`.
  6. **No provat contra PostgreSQL/Supabase localment:** els tests unitaris i de sincronització/idempotència de migracions passen; els tests d'integració (`event_dedup_integration_test.go`) s'executen a la CI contra PostgreSQL 17 i Supabase local.
- **Opcions:** A) upsert per `(code, place, municipality)` + deduplicació per `code` als llistats + `excludeIds` opcional a `/events/popular` · B) col·lapsar tots els multi-seu a una única fila per `code` a la BD (es perden les altres seus al mapa) · C) excloure automàticament al backend els primers N recomanats dins `/events/popular`.
- **Provisionalment:** A (`TODO(DP-067)` a `000046_deduplicate_official_events.up.sql`, `event_repository.go` i `event_handler.go`).
- **Qui decideix:** backend + frontend
- **Resolució:**

### DP-068 · Traducció asíncrona no bloquejant i pre-escalfament en segon pla (#364)
- **Estat:** oberta
- **Obert per:** 2026-12-12 · branca `fix/traduccio-sincrona-364` (Taiga issue #364)
- **Context:** `internal/services/translation_service/translation_service.go`, `internal/services/event_service/event_service.go`, `cmd/app/main.go`. Relacionada amb DP-043, DP-047, DP-049 i DP-066.
- **Dubte:** la issue #364 demana no bloquejar les respostes de cerca, mapa i test d'interessos durant 12 s: retornar els textos ja caixejats immediatament o amb un timeout molt curt, i omplir la cau en segon pla. Queden per confirmar els llindars operatius: (1) 0 ms d'espera síncrona a llistats/cerca/mapa/test (retornen català/cau parcial al primer miss en fred i omplen en segon pla) vs esperar un pressupost curt (p. ex. 500–1000 ms); (2) timeout síncron de 2 s per a `TranslateEvent` (detall individual, amb fallback a cua de fons si expira) i `TranslateNotifications`; (3) paràmetres del pool de fons (`maxBGWorkers = 3`, `maxHighQueueSize = 512`, `maxLowQueueSize = 8192`, `maxEnqueuePerRequest = 50`, `bgTranslateTimeout = 30 s`) i pre-escalfament en ingerir Gencat i en crear/editar no oficials.
- **Abast addicional:** `TranslateEvents` també l'usen les llistes d'agenda i d'apuntats de `signup_handler` i `user_handler`; ara són cau-primer (retornen català a la primera petició en fred i s'omplen en segon pla). `TranslateNotifications` encua com a feina de fons els títols que no ha pogut traduir dins els 2 s. Els workers de fons fan backoff exponencial (1 s fins a 30 s, es reinicia amb èxit) davant errors del traductor i buiden la cua de baixa prioritat després de 5 fallades consecutives.
- **Seguiments possibles (no fets):** substituir una feina encuada quan l'esdeveniment canvia (hash) i fer l'upsert a nivell de BD en lloc de llegir i escriure sota `saveMu`.
- **Opcions:** A) 0 ms d'espera síncrona a `TranslateEvents`/`TranslateMapEvents`/`TranslateTestQuestions` + cua prioritzada de fons amb deduplicació `(lang, eventID)` + pre-escalfament a la ingesta i 2 s a `TranslateEvent`/`TranslateNotifications` · B) esperar un timeout curt (p. ex. 500–1000 ms) també als llistats i al test.
- **Provisionalment:** A (`TODO(DP-068)` a `internal/services/translation_service/translation_service.go`). Una escriptura parcial (pregunta del test o títol d'avís) no substitueix una fila que ja té camps que aquella escriptura deixaria en blanc.
- **Qui decideix:** backend + equip
- **Resolució:**

### DP-069 · Detecció de text il·lícit amb diccionari i model d'IA (#328)
- **Estat:** oberta
- **Obert per:** 2026-12-14 · Claude Code (Opus 5.5) · branca `fix/deteccio-contingut-illicit` (amplia el punt 1 de DP-058)
- **Context:** `text_moderation_service` (`ai_checker.go`, `text_moderation.go`, `moderator.go`), `TEXT_MODERATION`.
- **Dubte / supòsits:**
  1. **No s'usa `@bielgennaro/content-moderation`** (opció proposada, amb traducció prèvia amb Cloudflare Workers): és JavaScript, no té català i només compara paraules soltes. En una prova amb 28 textos va detectar 5 de 15 il·lícits i va avisar en 8 de 13 d'innocents («Fin de Año», «jota aragonesa», «María»). La prova es va fer sense traducció prèvia.
  2. **Diccionari ampliat i després IA:** si el diccionari troba un terme, hi ha avís sense cridar el model; si no, el text s'envia al model del xatbot (Groq amb Gemini de reserva), que entén català, castellà, anglès i altres idiomes sense traduir. La puntuació és el pes de la categoria; s'hi afegeix «altres» (0,7).
  3. **Si el model falla** (límit de 4 s, 429, resposta invàlida) no es desa cap resultat: l'esdeveniment queda sense comprovar i el *backfill* (arrencada i càrrega diària) ho torna a provar.
  4. **Privacitat:** el títol i la descripció dels esdeveniments no oficials s'envien a Groq o Gemini. Són textos públics; no s'envia l'autor.
  5. **Quota:** la clau de Groq provada admet 10 peticions per minut, compartides amb el xatbot si és la mateixa. Prova real (`eval_test.go`, `openai/gpt-oss-120b`): entre 0,2 i 1,7 s per text.
  6. **Els esdeveniments ja comprovats no es tornen a comprovar** fins que s'editen.
- **Opcions:** només diccionari (`TEXT_MODERATION=lexical`); comprovar en segon pla per no allargar `POST`/`PUT /events`; tornar a comprovar-ho tot posant `TextCheckedAt = NULL`.
- **Provisionalment:** els supòsits anteriors (`TODO(DP-069)` a `ai_checker.go`).
- **Qui decideix:** backend + moderadors
- **Resolució:**

### DP-070 · Idioma i format de l'horari generat dels esdeveniments no oficials (#390)
- **Estat:** resolta (2026-12-15)
- **Obert per:** 2026-12-15 · Antigravity (Gemini 4 Neon) · Taiga #390
- **Context:** `internal/services/event_service/event_service.go` (`CreateUnofficialEvent`, `UpdateUnofficialEvent`, `creatorLanguage`, `formatUnofficialSchedule`), `api/openapi.yaml`. Relacionada amb DP-043 i DP-060.
- **Dubte:** `Events` no té columna d'idioma d'origen i `TranslationService` assumeix que tots els textos originals dels esdeveniments són en català (`language_model.Default = "ca"`): per a `?lang=ca` no tradueix mai i per a `?lang=es`/`?lang=en` tradueix amb `source = "ca"`. Quan el client envia `schedule` no buit (p. ex. hora + nota «Més sobre l'horari»), el servidor el conserva tal qual; quan `schedule` arriba buit o omès, el servidor genera un horari per defecte a partir de `start-date`/`end-date` sense repetir l'hora si coincideixen o manca `end-date`. Cal decidir en quin format/idioma s'ha de desar aquest horari per defecte i com ha d'interaccionar amb les traduccions.
- **Opcions:** A) formatar l'horari per defecte en l'idioma de `Settings.Language` del creador (`ca`/`es`/`en`, amb fallback a `ca`), sabent que un lector en català veurà l'horari en `es`/`en` fins que els esdeveniments desin el seu idioma d'origen · B) usar un format numèric neutre d'idioma (`19:00`, `19:00–21:00`, `10/06/2027 18:00 – 12/06/2027 22:00`) · C) afegir `Events.Language` a la BD perquè `TranslationService` tradueixi des de l'idioma real de cada esdeveniment.
- **Provisionalment:** A (`TODO(DP-070)` a `event_service.go`). Quan el client envia `schedule` no buit es desa tal qual (normalitzat i validat); només quan arriba buit es genera el fallback en l'idioma de `Settings.Language` del creador (o `ca` si no es pot llegir).
- **Qui decideix:** backend + frontend
- **Resolució:** Opció A confirmada per l'equip: es mantenen els horaris de fallback localitzats segons l'idioma del creador.

### DP-071 · Límit de peticions de l'API: valors, IP del client i comptadors en memòria (#290)
- **Estat:** oberta
- **Obert per:** 2026-12-11 · Claude Code (Opus 5.5) · branca `feature/rate-limiting-290` (Taiga issue #290)
- **Context:** `internal/middleware/rate_limit_middleware`, `internal/router/router.go`, `cmd/app/main.go` (`rateLimits`), `cors_middleware` (`Retry-After` exposada), `.env.example`, `api/openapi.yaml`. Cap endpoint no tenia límit HTTP: 30 `GET /events` concurrents responien 30 × `200` i 10 `POST /assistant/messages` concurrents (cada un crida Groq) responien 9 × `201`, perquè l'únic límit era el del servei de l'assistent (20 per minut per usuari).
- **Canvi:** *token bucket* per clau (`golang.org/x/time/rate`, que ja era una dependència indirecta). En exhaurir-lo es respon `429` amb `Retry-After` en segons i `{"error": "too many requests, try again later"}`, sense arribar al handler ni a Groq. Les peticions rebutjades no es registren al log (una inundació no ha d'inundar també els logs).
- **Dubte / supòsits:**
  1. **Valors provisionals** (no mesurats amb el trànsit real de l'app i la webapp): per usuari 20 de cop i 120/min; `POST /assistant/messages` 3 de cop i 6/min; `POST /auth/sync` (el «login» del backend; l'inici de sessió el fa Firebase) 5 de cop i 5/min; `POST /events` i `PUT /events/{id}` junts (cada un revisa el text amb Groq, US #306 i DP-069) 5 de cop i 6/min; per IP a totes les peticions, abans de validar el token, 100 de cop i 300/min; `POST /auth/password-reset` per IP 5 de cop i 1/min. Si l'app en fa més de 20 de cop en obrir una pantalla, cal pujar el *burst* per usuari. El límit del servei de l'assistent (20/min) es manté.
  2. **IP del client:** per defecte la de la connexió TCP. Si l'API va darrere d'un proxy invers (Render, un balancejador o nginx a EC2) cal `RATE_LIMIT_TRUST_PROXY=true`, que agafa l'última entrada de `X-Forwarded-For` (només és fiable amb exactament un proxy i si l'API no és accessible sense passar-hi). **Sense aquesta variable darrere d'un proxy, tots els clients compartirien el límit per IP del proxy (300/min en total).** Les IPv6 s'agrupen per prefix /64.
  3. **Memòria:** els comptadors són en memòria de cada instància: es reinicien en reiniciar i, amb més d'una instància, cada una compta per separat. Els clients inactius s'esborren cada minut. Si l'API escala horitzontalment caldrà un magatzem compartit (p. ex. Redis).
  4. **Usuaris darrere d'un mateix NAT** (eduroam, operadors mòbils) comparteixen el límit per IP; per això és generós. El límit per usuari va pel UID de Firebase i no l'afecta.
  5. **429 del límit per IP sense CORS:** el límit per IP és fora del router, així que el seu `429` no porta `Access-Control-Allow-Origin` i el navegador el veu com un error de xarxa. El per usuari sí que el porta, amb `Access-Control-Expose-Headers: Retry-After`.
  6. **Desactivar:** `RATE_LIMIT=off` (proves de càrrega o emergència).
  7. **Quota de Groq compartida:** la clau de Groq provada admet 10 peticions per minut (DP-069) per a tot el servidor. Els límits per usuari no la protegeixen davant de molts usuaris alhora; quan s'esgota, l'assistent passa a Gemini (si està configurat) o respon `502`, i la moderació deixa l'activitat sense comprovar.
- **Opcions:** A) en memòria per instància (ara) · B) magatzem compartit (Redis) · C) límit al proxy o WAF del desplegament.
- **Provisionalment:** A, amb els valors del punt 1. `TODO(DP-071)` a `rate_limit_middleware/limiter.go`, `rate_limit_middleware.go` i `cmd/app/main.go`.
- **Qui decideix:** backend + desplegament (topologia de proxy a EC2/Render) + frontend (gestió del `429`)
- **Resolució:**

### DP-072 · Avisos en castellà i anglès: textos fixos, horari i traducció del push (#395)
- **Estat:** oberta
- **Obert per:** 2026-12-15 · Claude Code (Opus 5.5) · branca `feature/avisos-idioma-395` (Taiga issue #395)
- **Context:** `internal/models/notification_model/localize.go`, `internal/services/translation_service/translation_service.go` (`TranslateNotifications`, `TranslateNotificationsForPush`), `internal/services/push_service/push_service.go`, `push_notifications.sql` (`ClaimPendingPushes`) i `notifications.sql`. Relacionada amb DP-047, DP-050, DP-061 i DP-068.
- **Dubte / supòsits:**
  1. **Textos fixos en castellà i anglès i títols del push** (`localizedPhrases` i `titles`): els ha proposat el backend; cal que l'equip els revisi i que coincideixin amb els de l'app (`notifMessage*`).
  2. **El text es redacta en llegir o en enviar el push i es continua desant en català** (no hi ha migració). Així també es tradueixen els avisos que ja existeixen, i `DeriveAction` continua deduint l'acció del text desat. El català redactat és idèntic al desat, excepte que els recordatoris i les recomanacions hi afegeixen `Horari: …`.
  3. **L'horari només s'afegeix als recordatoris i a les recomanacions**, i el camp `event-schedule` es retorna a tots els avisos amb esdeveniment. L'app pinta el missatge a partir d'`action` i `event-title`: per mostrar-hi l'horari ha de fer servir `event-schedule` o `text`.
  4. **El nom del nivell** (`Nivell`) es manté en català i entre cometes: l'app el llegeix d'aquest text per saber el nivell.
  5. **Límit de traducció del push:** 10 s per lot (`pushTranslateTimeout`) i fins a 100 esdeveniments, dins la transacció que reclama el lot. Si el traductor no respon, el push surt amb el text fix traduït i el títol i l'horari originals; no es reintenta.
  6. **La bústia manté el límit de 2 s** (DP-068). Normalment la troba feta: Gencat es pre-escalfa a la ingesta i el push deixa la traducció a la cau. Si no hi és, només s'encua en segon pla un esdeveniment sense cap fila a la cau. Si n'hi ha alguna, se n'omple el títol o l'horari que falti sense tocar-ne la resta ni el `SourceHash`.
  7. **El títol i l'horari de la cau no es comproven contra el `SourceHash`** quan l'esdeveniment canvia (com ja passava amb el títol, DP-047).
- **Opcions:** desar el text ja traduït en crear l'avís (una columna per idioma o l'idioma del destinatari); reintentar el push uns minuts si el traductor falla; mostrar l'horari també en altres tipus d'avís.
- **Provisionalment:** els supòsits anteriors (`TODO(DP-072)` a `localize.go`, `translation_service.go` i `push_service.go`).
- **Qui decideix:** backend + frontend
- **Resolució:**

## Resoltes

(cap)
