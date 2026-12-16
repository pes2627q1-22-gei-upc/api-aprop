# Glossari català ↔ codi

> La UI és en català; el codi i els identificadors, en anglès. Si un terme ja existeix al codi, mana el codi.
> Els noms de Dart són al repositori `frontend-aprop`.

| Domini (ca) | Backend (Go / BD) | Notes |
|---|---|---|
| Activitat / Esdeveniment | `event_model.Event`, taula `Events` | La UI diu «activitat». |
| Oficial | `OfficialEvents` (`Code`) | De Dades Obertes; el `Code` no és únic. |
| No oficial | `UnofficialEvents` | Creat per un usuari; amb estat, revisió i alertes. |
| Astronòmic (Talaia) | `AstronomicalEvents` | Importat de Talaia. |
| Categoria | `Categories`, `EventCategories` | Un esdeveniment oficial en té ≥ 1 en la pràctica; un no oficial n'exigeix ≥ 1. |
| Espai | `Place`, `Address`, `Municipality`, `Latitude`, `Longitude` | |
| Inscripció («M'hi apunto») | `SignUp`, rutes `/signup` i `/enroll` | Intenció d'assistir; no és una compra ni una reserva. |
| Assistència | `SignUp.Attendance`, `/enrollment/attendance` | `null` = desconeguda. |
| Agenda | `GET /users/{id}/signups`, `/attended` | Exportable a Google Calendar. |
| Valoració d'un esdeveniment | `EventRatings`, `/events/{id}/ratings` | 1–5; exigeix assistència. |
| Valoració de l'organitzador / fiabilitat | `UserRatings`, `creator-reliability` | Derivada. |
| Xat de l'esdeveniment | `Messages`, `/events/{id}/messages` | Exigeix inscripció. |
| Test d'interessos | `PreferenceTests`, `/preferences/test` | 25 esdeveniments. |
| Interès | `UserPreferences` (`Weight`) | |
| Assistent / Xatbot | `assistant_service`, `Chatbot*` | Groq amb *tool calling*, sense MCP. |
| Notificació / Avís | `Notifications`, `notification_model` | Bústia + push. |
| Sol·licitud d'amistat | `FriendRequests` | `Pending`, `Accepted`, `Rejected`. |
| Amistat | `Friendships` | |
| Bloquejar | `Blocked` | |
| Denúncia | `Reports` (`Type` `User` o `Event`) | |
| Moderador / Administrador | `Users.IsAdmin`, `/admin/*` | Rol assignat des de la BD. |
| Retirar | `UnofficialEvents.State = Withdrawn` | Només no oficials. |
| Cancel·lar | `UnofficialEvents.State = Cancelled` | Pel creador. |
| Desactivar compte | `AccountStates` `Deactivated` | Per un moderador. |
| Experiència (XP) | `xp_gains`, `xp_model` | Suma de punts. |
| Nivell | `Levels`, `xp_model.Level` | Curiós/a, Explorador/a, Aventurer/a cultural, Descobridor/a cultural, Ambaixador/a cultural. |
| Dispositiu (push) | `DeviceTokens`, `/users/me/devices` | Token FCM. |
| Idioma | `Settings.Language`, `?lang=` | `ca`, `es`, `en`. |
| Congestió (Mobilicat) | `congestion_service` | Fórmula amb la constant `K`. |

Quan creïs un nom nou, afegeix-lo aquí en el mateix canvi.
