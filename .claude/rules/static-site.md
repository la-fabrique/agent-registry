---
paths:
  - "packages/landing/**"
---

# Archétype static-site : site statique sans build

Le package est servi tel quel (HTML, CSS, images) : aucun framework, aucune dépendance, aucune étape de build.

## Règles

- Contenu en anglais. Une seule URL publique, celle de `canonical`, reprise dans les balises Open Graph, le JSON-LD, `robots.txt` et `sitemap.xml`.
- Couleurs et polices : celles des sites d'Agent Chat et d'Agent Factory (palette, Inter, Rajdhani, IBM Plex Mono), recopiées dans `styles.css` et les SVG (aucun import, aucune police externe).
- Toute promesse du site correspond à ce que le code fait aujourd'hui.
- `assets/social-preview.png` est le rendu de `assets/social-preview.svg` en 1280×640 : on modifie le SVG, puis on régénère le PNG.
- Aperçu local : `npm run landing:serve` ; publication par GitHub Pages à chaque push sur `main` (`.github/workflows/landing.yml`), qui ajoute `?v=<commit>` au lien de `styles.css` (cache de 10 min de GitHub Pages) : dans `index.html`, le lien reste `href="styles.css"`.
