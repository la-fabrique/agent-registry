---
paths:
  - "packages/**"
  - "scripts/**"
---

# Architecture du code : règles communes

Chaque dossier de `packages/` est déployé seul. Le registre (`packages/registry-api`) suit l'archétype `go-service`
(`go-service.md`) ; `packages/iam-keycloak` n'est qu'une configuration de développement (image et realm Keycloak) ;
`packages/landing` est le site public, archétype `static-site` (`static-site.md`).

## Vérifier

- `npm run check` : tous les packages Go ; `npm run check -- <package>` : un seul. Format, vet, tests unitaires,
  organisation des fichiers et taille (`scripts/check.sh`).
- `npm run stack:verify` : tests d'intégration contre la pile de développement.
- Les hooks Claude Code formatent et analysent chaque fichier Go modifié, puis lancent `npm run check` avant la fin
  d'une tâche. Une tâche n'est pas terminée tant que `npm run check` échoue.
- `npm run fix` applique le formatage (gofmt).

## Règles communes à tous les packages

- **Aucune dépendance circulaire**, aucun import d'un autre package : un package est déployé seul.
- **SQL paramétré** : une requête ne concatène aucune valeur, les valeurs passent en paramètres (`$1`, `$2`…) ; seule
  une constante du code (nom de table, fragment de filtre) peut y être insérée.
- **Taille des fichiers** : 300 lignes, 500 pour un fichier de test. Au-delà : découper par responsabilité.
- **Clean code** : nommage expressif, fonctions courtes à responsabilité unique, lisibilité, règle du boy-scout ;
  détail dans `clean-code.md`.

Quand une règle bloque, corriger le code ; si la règle paraît fausse, s'arrêter et le signaler.

## Nouveau package

1. Le créer sous `packages/<package>/`, avec son propre `go.mod` s'il est en Go (archétype `go-service`).
2. Ajouter `packages/<package>/**` aux `paths` de `.claude/rules/<archétype>.md`.
3. Le rattacher au modèle C4 : propriété `code` du container (`.claude/rules/c4-docs.md`, « Lien avec le code »).
4. `npm run check -- <package>` doit passer avant tout commit.
