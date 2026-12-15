# ADR-0006 · Assistent amb Groq i *tool calling* directe, sense servidor MCP

- **Estat:** acceptada (substitueix [ADR-0005](ADR-0005-groq-ia-amb-mcp.md))
- **Data:** TODO(confirmar) · **Autoria:** FiveGuys · **Taiga:** #225

## Context

L'ADR-0005 va introduir un servidor MCP independent (`cmd/mcp`) perquè Groq consultés el catàleg. Avui el
repositori només té el binari `cmd/app`: no hi ha `cmd/mcp` ni `internal/clients/mcp_client`. L'assistent ha de
seguir recomanant només activitats del catàleg real i respondre dins del límit de temps (NFR < 10 s).

## Decisió

`assistant_service` crida directament el model (`groq_client`, API de *Chat Completions* amb *tool calling*) i
executa les eines dins del mateix procés. Les eines són `search_events`, `get_event` i `get_app_help`
(vegeu [assistant.md](../assistant.md)). No hi ha cap servidor ni protocol intermedi.

## Alternatives considerades

- **Mantenir el servidor MCP:** un binari i un protocol més per desplegar i vigilar, sense benefici perquè
  l'únic consumidor és l'API.
- **SQL generat pel model:** risc d'errors i d'accés a dades no autoritzades; les eines tipades ho eviten.

## Conseqüències

- (+) Un sol binari i una sola imatge Docker; menys punts de fallada.
- (+) Les cartes recomanades es carreguen del catàleg amb els IDs validats, així no es poden inventar esdeveniments.
- (−) Les eines queden acoblades al servei; si algun dia en cal una altra aplicació consumidora, caldrà extreure-les.
