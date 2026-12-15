# Model de dades

> Esquema: `migrations/` (45 fitxers; la numeració salta de la 000044 a la 000046) i `supabase/migrations/`. Si hi ha discrepància, mana l'SQL.
> Regles `R1`–`R15` al final: els noms de les proves les citen (p. ex. `TestR3_...`).

## Taules

| Domini | Taules |
|---|---|
| Esdeveniments | `Events`, `OfficialEvents` (`Code`, no és únic a Gencat), `UnofficialEvents`, `Places`, `Categories`, `EventCategories`, `AstronomicalEvents`, `EventTranslations` |
| Usuaris | `Users`, `AccountStates`, `UserState`, `Settings`, `AllowedNotifications`, `Blocked`, `Friendships`, `FriendRequests`, `DeviceTokens` |
| Inscripcions i participació | `SignUp`, `Messages` (xat d'esdeveniment, text comprimit amb DEFLATE si ocupa menys), `EventRatings`, `UserRatings` |
| Preferències | `PreferenceTests`, `PreferenceTestChoices`, `PreferenceTestProgress`, `UserPreferences` |
| Notificacions | `Notifications`, `NotificationTypes` |
| Assistent | `ChatbotConversations`, `ChatbotMessages`, `ChatbotRecommendations`, `ChatbotFeedback` |
| Gamificació | `xp_gains`, `Levels`, `UserLevels` |
| Moderació | `Reports` |

RLS està activat a les taules públiques (ADR-0004); només el backend hi accedeix.

## Enumeracions i estats

| Concepte | Valors |
|---|---|
| Compte (`AccountStates`) | `Active`, `Deactivated` (el posa un moderador; amb `DeactivatedBy`, `DeactivatedAt`, `DeactivationReason`) |
| No oficial (`UnofficialEvents.State`) | `Active`, `Withdrawn` (retirat per un moderador), `Cancelled` (pel creador) |
| Desactivació | `WithdrawnByDeactivation` i `PreviousState` permeten restaurar els esdeveniments en reactivar el compte |
| Revisió (`ReviewStatus`) | `Pending`, `Approved`, `Withdrawn`, amb `ReviewedBy`/`ReviewedAt` |
| Alertes de moderació | Text: `TextWarning`, `TextWarningReason`, `TextRiskScore` (0–1), `TextCheckedAt`. Imatge: `ImageScanned`, `ImageWarning`, `ImageWarningLabel`, `ImageRiskScore`, `ImageScannedAt`/`By`. Només prioritzen; no bloquegen. |
| Denúncia (`Reports.State`) | `Pending`, `Accepted`, `Rejected`; `Type` `User` o `Event`; `ExOfficio` per a les d'ofici |
| Sol·licitud d'amistat | `Pending`, `Accepted`, `Rejected` |
| Tipus de notificació | `Social`, `Recordatori`, `Recomanacio`, `Cancelacio`, `Valoracio`, `Nivell`, `SolicitudAmistat` (no configurable, segueix `Social`), `Administracio` (no configurable) |
| Modalitat | `Online`, `Face-to-Face`, `Online and Face-to-Face` |
| Idioma | `ca`, `es`, `en` |

## Experiència i nivells

Accions que donen XP (`xp_model`): test d'interessos 10, assistència confirmada 20, esdeveniment valorat 20,
esdeveniment creat 30. Nivells (llindar d'XP): Curiós/a 0, Explorador/a 100, Aventurer/a cultural 340,
Descobridor/a cultural 500, Ambaixador/a cultural 1000. L'XP és la suma de `xp_gains`.

## Informació derivada

- **Fiabilitat de l'organitzador:** mitjana de les valoracions dels seus no oficials; nul·la si no en té.
- **Valoració mitjana** d'un esdeveniment: nul·la sense valoracions. Es recalculen amb *triggers* d'`EventRatings`/`UserRatings`.
- **Amistat:** sol·licitud `Accepted` entre dos usuaris.

## Regles de negoci verificables

- **R1 Unicitat:** usuari (nom i correu), esdeveniment, categoria, configuració per usuari, test per usuari, entre d'altres.
- **R2** Ningú no s'envia sol·licitud ni es bloqueja a si mateix.
- **R3** Màxim una sol·licitud `Pending`/`Accepted` entre dos usuaris, i cap si un ha bloquejat l'altre.
- **R4** `DateResolved` existeix si i només si l'estat no és `Pending`, i no és anterior a l'enviament.
- **R5** `EndDate ≥ StartDate`; en un no oficial, l'inici no és anterior a la creació (per dia UTC).
- **R6** Compte `Deactivated` implica ≥ 1 denúncia d'usuari `Accepted`.
- **R7** No oficial `Withdrawn` implica denúncia acceptada o creador desactivat. Els oficials mai es retiren.
- **R8** L'assistència només té valor si l'esdeveniment ja ha començat.
- **R9** Valoració entre 1 i 5; els punts d'XP són positius.
- **R10** Valorar exigeix assistència confirmada.
- **R11** Escriure al xat exigeix estar inscrit.
- **R12** Només l'assistent recomana esdeveniments; només l'usuari pot enviar per veu.
- **R13** Una notificació d'esdeveniment té amic si i només si és de tipus «amic inscrit». El receptor d'una notificació social és el receptor de la sol·licitud d'amistat, o l'emissor si ha estat acceptada.
- **R14** Ningú no es denuncia a si mateix ni denuncia un esdeveniment propi; un moderador no resol denúncies que el toquen.
- **R15** Moderador i data de resolució existeixen si i només si la denúncia no és `Pending`.

Es fan complir amb restriccions de BD (`UNIQUE`, `CHECK`, FK) quan és possible; la resta al servei, dins d'una transacció.
