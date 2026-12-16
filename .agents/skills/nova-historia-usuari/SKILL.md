---
name: nova-historia-usuari
description: Prepara l'inici d'una història d'usuari o tasca de Taiga - llegeix els criteris d'acceptació, crea la branca feature/ des de develop, descompon la feina en tasques amb hores i deixa la checklist de la DoD. Fes-la servir quan l'usuari digui que comença una història, una tasca o un número de Taiga.
metadata:
  repos: both
---

# Nova història d'usuari

Entrada: ID de Taiga (`#<n>`) i, si en té, el títol. Si no tens els criteris d'acceptació, **demana'ls**
(enganxats de Taiga). No te'ls inventis.

## 1. Context mínim

1. Llegeix `docs/README.md`.
2. Busca la història a `docs/requirements.md`.
3. Segons el tipus, carrega **només** el que calgui: UI → el client Flutter; dades o regles → `docs/data-model.md`;
   API → `docs/api.md`. Per a decisions prèvies, `docs/decisions/`.

## 2. Abast

Escriu-lo en ≤ 8 línies:

- Criteris d'acceptació numerats (`CA1…CAn`), copiats de Taiga.
- **Dins** de l'abast / **fora** de l'abast (controls que es mostraran desactivats).
- Dependències: contracte del backend existent o pendent, altres històries, serveis externs.
- Restriccions del UML afectades (`R<n>`).

Si un criteri és ambigu, pregunta abans de planificar.

## 3. Branca

```bash
git fetch origin && git switch develop && git pull --ff-only
git switch -c feature/<nom-curt-en-kebab-case>
```

Executa-ho només si l'usuari ho autoritza (la regla de límit d'acció de `AGENTS.md`). Nom: verb o substantiu
de la funcionalitat (p. ex. `feature/agenda-calendari`), sense el número.

## 4. Pla de tasques

Taula per crear a Taiga (l'usuari les crea; tu no tens accés a Taiga):

| # | Tasca | Repo | Hores est. | Criteri cobert | Prova |
|---|---|---|---|---|---|

- Les hores totals han de ser ≈ SP × 2. Si te'n surten > 1,5×, avisa'n (cal reestimar-la o partir-la).
- Les proves van dins de cada tasca, no en una tasca separada al final.
- Ordre: model i contracte → dades (demo o backend) → ViewModel i proves → pantalla i proves de widget →
  navegació → documentació.

## 5. Checklist DoD (copia-la a la descripció de la PR)

- [ ] CA1…CAn comprovats manualment
- [ ] Proves noves superades i suite completa en verd
- [ ] `dart format`, `flutter analyze` (o `go test`, `golangci-lint`, `govulncheck`)
- [ ] Revisió d'una persona que no l'ha implementada
- [ ] Documentació afectada actualitzada (`README.md`, `docs/architecture.md`)
- [ ] Taiga: estat i hores reals

## 6. Tancament del pas

Sortida a l'usuari: abast + taula de tasques + ordres de branca, en ≤ 40 línies.
