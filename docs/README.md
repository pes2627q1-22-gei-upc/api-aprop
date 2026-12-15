# Documentació de `api-aprop`

Tota la documentació és en català. Si un document i el codi discrepen, mana el codi.

| Document | Contingut |
|---|---|
| [architecture.md](architecture.md) | Capes, paquets, middleware, tasques en segon pla, regles d'enginyeria i CI. |
| [api.md](api.md) | Endpoints per domini, convencions, idioma, fotos de perfil i integració amb Mobilicat. |
| [data-model.md](data-model.md) | Taules, estats, nivells d'XP i regles de negoci R1–R15. |
| [assistant.md](assistant.md) | Assistent virtual: endpoints, funcionament, eines, models i claus. |
| [moderation-admin.md](moderation-admin.md) | Denúncies, webapp d'administració i comprovació automàtica de text i imatge. |
| [notifications-push.md](notifications-push.md) | Bústia, tipus i accions, generació i push amb FCM. |
| [configuration.md](configuration.md) | Variables d'entorn, ordres, migracions i desplegament. |
| [requirements.md](requirements.md) | Històries d'usuari i abast del producte. |
| [glossary.md](glossary.md) | Glossari català ↔ codi. |
| [decisions/](decisions/) | ADR: decisions d'arquitectura (el 0005 està substituït pel 0006). |
| [decisions-pendents.md](decisions-pendents.md) | Registre de decisions pendents (`DP-NNN`) referenciades al codi amb `TODO(DP-NNN)`. |

El contracte per als clients és [`../api/openapi.yaml`](../api/openapi.yaml).
