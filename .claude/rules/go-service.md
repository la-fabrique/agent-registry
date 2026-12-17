---
paths:
  - "packages/registry-api/**"
---

# Archétype go-service : binaire Go

Go parce qu'agentregistry est une bibliothèque Go : le registre l'embarque et n'y ajoute que ses extensions.

```
cmd/<package>/main.go     racine de composition : lit la configuration, assemble les dossiers de internal/
internal/<dossier>/       une extension (authentification, visibilité, kind ajouté, runtime…), avec ses tests
internal/integration/     tests d'intégration (build tag integration) contre le registre en marche
go.mod, go.sum            versions de Go et des dépendances épinglées, tous deux commités
```

## Règles

- La bibliothèque s'étend par ses points d'extension (pour agentregistry : `types.AppOptions`), jamais par une copie
  ou un patch de sa source dans le package.
- Une dépendance tirée d'un fork passe par un `replace` épinglé sur un commit, retiré dès que le changement est
  publié en amont.
- `gofmt`, `go vet` (avec et sans `-tags=integration`) et `go test ./...` passent sans erreur.
- Une règle qui ne tient qu'avec le registre en marche (jeton Keycloak, base, hooks ensemble) se teste dans
  `internal/integration` ; le reste en test unitaire, à côté du code.
- Un test d'intégration crée ses propres ressources sous un nom unique et n'en suppose aucune autre : la pile
  peut avoir servi à un autre passage.
- Une erreur se renvoie avec son contexte (`fmt.Errorf("…: %w", err)`), jamais ignorée ; pas de `panic` hors de
  `main`.
- Taille des fichiers : 300 lignes, 500 pour un fichier de test.
