# Assistent virtual

> Codi: `internal/services/assistant_service/`, `internal/handlers/assistant_handler/`, `internal/clients/groq_client/`.
> Decisions: [ADR-0006](decisions/ADR-0006-groq-tool-calling-directe.md) (sense MCP) i
> [ADR-0007](decisions/ADR-0007-gemini-de-reserva.md) (Gemini de reserva).

## Endpoints

| Ruta | Descripció |
|---|---|
| `POST /assistant/messages` | Cos `{"text": "...", "by-voice": false}` (text d'1 a 1000 caràcters). Retorna `{conversation-started-at, user-message, assistant-message}`. El missatge de l'assistent pot dur `recommended-events`, `interpretation` i `action`. |
| `GET /assistant/conversation` | Historial de la conversa activa: `{started-at, messages}`. `404` si no n'hi ha cap. |
| `POST /assistant/feedback` | Cos `{"conversation-started-at", "sent-at", "helpful"}`: `sent-at` és el del missatge de l'assistent que es valora. `404` si el missatge no existeix. |
| `GET /assistant/suggestions?lang=ca\|es\|en` | Llista fixa de preguntes d'exemple per a respostes ràpides: `{"suggestions": [...]}` (català per defecte). No crida el model. |

Errors: `400` usuari o missatge invàlid, `404` missatge o conversa inexistents, `429` massa missatges,
`504` l'assistent triga massa, `502` assistent no disponible, `500` error intern.

### Camps de la resposta

- `interpretation`: com ha entès la cerca (`category`, `municipality`, `date-from`, `date-to` i `date-range`, una
  etiqueta en català com «del 24/10/2026 al 25/10/2026»). Només surt si hi ha algun valor.
- `action`: objecte `{"screen": "..."}` amb la pantalla que se suggereix obrir. **Només** surt a la resposta
  que s'acaba d'enviar, no a una conversa carregada. Valors: `settings`, `discover`, `agenda`, `notifications`,
  `profile`, `interest-test`, `home`; el client els ha de relacionar amb pantalles reals (DP-028).

## Funcionament

Sense servidor MCP: `assistant_service` crida el model amb *tool calling* i executa les eines al mateix procés.

1. **Límit de ritme:** 20 missatges per usuari i minut (finestra lliscant, en memòria: es reinicia amb l'API i
   no es comparteix entre instàncies).
2. **Filtre de tema:** una crida sense eines classifica si el missatge és sobre l'app; si no, respon un text fix
   i no arriba a les eines.
3. **Bucle d'agent:** el model decideix quines eines crida (màx. 4 rondes) fins que respon amb text. Es reenvien
   els últims 10 missatges.
4. **Dates:** les dates de la resposta es validen (`dates.go`); si en conté d'invàlides, es demana una correcció
   al model una sola vegada i, si falla, es conserva l'esborrany.
5. **Targetes:** els esdeveniments recomanats es carreguen del catàleg amb els IDs validats que ha triat el
   model; no se'n poden inventar.
6. **Persistència:** només es desen els dos missatges si el model ha respost, així el client pot reintentar el
   mateix missatge.
7. **Temps:** límit de 8 s per resposta (NFR < 10 s). Les dates relatives («demà») es resolen a `Europe/Madrid`.

Una conversa no acaba mai: tots els missatges van a la darrera (DP-017).

## Eines del model

| Eina | Ús |
|---|---|
| `search_events` | Cerca al catàleg real per `category`, `municipality`, `from`, `to` i `limit` (1–10, 6 per defecte). Exclou els ja mostrats a la conversa i els acabats. |
| `get_event` | Un esdeveniment per `id`. |
| `get_app_help` | Guia d'ús de l'app per tema (`help_guide.md`, un apartat `##` per tema). En el tema `interest-test` indica si l'usuari ja ha fet el test. |

L'assistent **no** tradueix (DP-043).

## Models i claus

`GROQ_API_KEYS` admet diverses claus separades per comes: es reparteixen en rotació i, si una falla, es prova la
següent. Si totes fallen i hi ha `GEMINI_API_KEY`, la petició es repeteix contra Gemini. El mateix client serveix
per a la comprovació de text amb IA dels esdeveniments no oficials ([moderation-admin.md](moderation-admin.md)).
