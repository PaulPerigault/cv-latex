# cv-latex

CV de Paul Perigault en LaTeX, en trois versions qui partagent un seul jeu de contenu.

| Version    | Langue   | Point d'entrée         | PDF produit             |
|------------|----------|------------------------|-------------------------|
| Entreprise | français | `cv/cv-entreprise.tex` | `out/cv-entreprise.pdf` |
| École      | français | `cv/cv-ecole.tex`      | `out/cv-ecole.pdf`      |
| Anglais    | anglais  | `cv/cv-en.tex`         | `out/cv-en.pdf`         |

## Structure

```
cv/preamble.tex          paquets, couleurs, styles (partagé)
cv/cv-*.tex              un point d'entrée par version
cv/sections/contacts.tex coordonnées et photo (partagé)
cv/sections/fr/*.tex     une section par fichier, français
cv/sections/en/*.tex     une section par fichier, anglais
assets/                  photo
out/                     PDF générés, hors Git
Taskfile.yml             commandes
```

Les versions ne diffèrent que par la sélection et l'ordre des sections. Pour changer un fait, on modifie un seul fichier par langue.

## Commandes

Il faut [Task](https://taskfile.dev). `task build` demande aussi `pdflatex`, et `task check` demande `pdftotext`. Sans LaTeX local, `task docker` compile dans Docker.

```
task build         les trois versions
task entreprise    une version (aussi : task ecole, task en)
task check         une page par PDF, aucun overfull hbox (après task build)
task docker        compilation dans Docker
task clean         supprime les fichiers auxiliaires
```

Les PDF sortent dans `out/`.

## Télécharger les CV

| Version    | URL stable |
|------------|------------|
| Entreprise | https://github.com/PaulPerigault/cv-latex/releases/download/latest/cv-entreprise.pdf |
| École      | https://github.com/PaulPerigault/cv-latex/releases/download/latest/cv-ecole.pdf |
| Anglais    | https://github.com/PaulPerigault/cv-latex/releases/download/latest/cv-en.pdf |

## PDF produits par la CI, jamais commités

`out/` reste hors Git. Le workflow `Build CV` compile les trois versions à chaque pull request vers `main` et à chaque push sur `main`, puis les place dans l'artefact `CV_Paul_Perigault`, conservé 30 jours.

À chaque push sur `main`, il met aussi à jour la release `latest` : le tag `latest` est déplacé sur le commit courant et les trois PDF sont remplacés. Le corps de la release contient la date et le SHA de ce commit.
