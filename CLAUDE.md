# Instructions

## Échanges

- Une question à la fois. Réponses honnêtes, esprit critique.
- Court : la réponse d'abord, rien qui n'ait été demandé. Vaut aussi pour les ADR et les règles.
- Mots simples ; termes techniques en anglais tels quels, aucun vocabulaire inventé.
- Explique un écart, une option ou une décision par un exemple concret déroulé pas à pas (« Jean prépare l'outil
  "Leave balances" pour les RH »), avec un schéma ASCII (`┌─┐│└┘`, `──▶`), 100 colonnes max, jamais de Mermaid.
  Diagramme à conserver : dans le modèle C4 (`design/architecture/workspace.json`, skill `c4-design`).

## Choix techniques

- Point d'entrée : `design/architecture/README.md`. Le registre est un catalogue d'agents et d'outils d'entreprise,
  lu par Agent Chat et écrit par Agent Factory, les agent deployers et l'IT ; un besoin qui le ferait sortir de ce
  rôle (exécuter un agent, garder une conversation…) se signale avant d'écrire.
- Produits tiers (agentregistry, Keycloak, PostgreSQL) : capacités natives d'abord, en citant la page de leur
  documentation ; version épinglée.
- Systèmes extérieurs par standards seulement : identité par OIDC, agents par AG-UI.
- Go, parce qu'agentregistry est une bibliothèque Go (archétype `go-service`), étendue seulement par ses points
  d'extension ; le fork passe par le `replace` de `go.mod`.
- Le registre reste compatible avec ses appelants (Agent Chat, Agent Factory, agent deployers) : variables
  d'environnement, routes, clés d'annotation et schéma de base ne changent que par une décision.

## Architecture (`design/architecture/`)

- Modèle C4 en JSON (`workspace.json`), écrit, validé et rendu en `workspace.html` par le skill `c4-design` (plugin `c4-architecture`, scope projet). Un ADR par fichier Markdown dans `decisions/`, au format du skill `c4-adr`. Modèle, ADR et rapports de drift s'écrivent en anglais, même si l'échange est en français.
- Une décision qui change ne se réécrit pas : un nouvel ADR remplace l'ancien (`superseded`), skill `c4-adr`. Seule exception, sur demande explicite de l'utilisateur : compacter les ADR (fusion des remplacés, renumérotation), skill `compact-adrs`. Écarts modèle ↔ code et ADR ↔ modèle : skill `c4-drift`.
- Aucun ADR pour le harnais (`.claude/`, `scripts/`, hooks, règles de vérification) : il se décrit dans ses règles.

## Code

- Tout en anglais (identifiants, fichiers, dossiers, scripts npm, services Docker, images, commits, commentaires), doc comprise (`README.md`, `docs/`) et `design/`. Nos échanges restent en français.
- `README.md` est la page de présentation du projet (marketing) ; la doc développeur est dans `docs/development.md`.
- Le code fait foi : un commentaire dit seulement le *pourquoi* (contrainte, choix non évident), jamais le *quoi* ni le *comment* que le code révèle. Il est autoportant : compréhensible sans ouvrir un autre document.
- Aucune référence aux ADR (ADR-…, H…, X…, R…, P…) ni dans les commentaires, ni dans les messages renvoyés (erreurs, logs, réponses d'API, sorties de scripts).
- Jamais de mention de Claude ni de Claude Code (`Co-Authored-By`, « Generated with ») dans les commits, PR, issues et commentaires.
- Commande récurrente : script dans `package.json` ; au-delà d'une ligne, logique dans `scripts/`. Un script utilisé par un seul skill va dans `.claude/skills/<skill>/scripts/`, un hook Claude Code dans `.claude/hooks/` ; un script obsolète (aucun appelant) se supprime.
- Non-régression : `npm run check` pendant le travail ; `npm run stack:verify -- -run <test>` pour le test en cours, puis `npm run stack:verify` en entier quand le comportement du registre a changé. La CI passe `npm run ci:check` et `npm run ci:stack`.
- Avant d'ajouter une fonction : chercher par intention dans le package (synonymes, couche équivalente, fichier hérité) si elle existe déjà. Annoncer les candidats trouvés.
