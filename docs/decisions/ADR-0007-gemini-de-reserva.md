# ADR-0007 · Gemini com a model de reserva oficial de Groq

- **Estat:** acceptada
- **Data:** TODO(confirmar) · **Autoria:** FiveGuys · **Taiga:** TODO(confirmar)

## Context

L'assistent i la comprovació automàtica del text dels esdeveniments no oficials depenen d'un model de llenguatge.
Si Groq falla (quota, caiguda o totes les claus de `GROQ_API_KEYS` rebutjades), l'assistent deixaria de respondre
(`502`/`504`). L'equip vol una segona via.

## Decisió

`cmd/app/main.go` envolta el client de Groq amb `groq_client.NewFallbackClient` quan hi ha `GEMINI_API_KEY`:
si totes les claus de Groq fallen, la petició es repeteix contra Gemini (endpoint compatible amb OpenAI,
`groq_client.GeminiBaseURL`). El model es tria amb `GEMINI_MODEL`. El mateix client (amb el model de reserva)
també s'usa per a la comprovació de text amb IA (`TEXT_MODERATION=ai`).

El model de reserva és **oficial**, però **opcional**: sense `GEMINI_API_KEY` només hi ha Groq.

## Alternatives considerades

- **Només Groq:** una caiguda o una quota esgotada tomba l'assistent.
- **Cua de reintents:** no resol una indisponibilitat llarga i trenca el límit de resposta (8 s).

## Conseqüències

- (+) L'assistent segueix responent si Groq falla.
- (−) El model per defecte (`gemini-3.8-flash`) no s'ha verificat amb una crida real: vegeu `TODO(DP-027)` a
  `cmd/app/main.go`. Cal confirmar-lo abans de dependre'n.
- (−) Dos proveïdors a qui s'envia el text dels usuaris: cal tenir-ho en compte en privacitat.
