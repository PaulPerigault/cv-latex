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
cv/sections/contacts.tex coordonnées (partagé)
cv/sections/shared.tex   liens et listes identiques en français et en anglais
cv/sections/fr/*.tex     une section par fichier, français
cv/sections/en/*.tex     une section par fichier, anglais
assets/                  photo
dev/                     outil Go : préparation, nettoyage et contrôle des PDF
out/                     PDF générés, hors Git
Taskfile.yml             commandes
```

Les versions ne diffèrent que par la sélection et l'ordre des sections. Pour changer un fait, on modifie un seul fichier par langue.

## Prérequis

| Outil | Nécessaire pour |
|-------|-----------------|
| [Task](https://taskfile.dev) | toutes les commandes |
| [Go](https://go.dev) 1.26 ou plus récent | `test`, `check`, `clean`, `build` |
| [Docker](https://docs.docker.com/get-docker/) | `docker`, `verify` |
| `pdflatex` (TeX Live complet) | `build`, `entreprise`, `ecole`, `en` |

Les commandes fonctionnent sous Windows, Linux et macOS.

## Commandes

```
task build         les trois versions
task entreprise    une version (aussi : task ecole, task en)
task check         contrôle les PDF de out/ (après une compilation)
task test          analyse et teste l'outil Go
task verify        test, compilation dans Docker, contrôle
task docker        compilation dans Docker
task clean         supprime les fichiers auxiliaires
```

`task check` échoue si une version dépasse une page, si son journal est absent ou signale un Overfull, si un texte est imprimé sous 10 pt, ou si le PDF contient un tiret cadratin, « DevSecOps », ou « Ingénieur » dans le titre d'en-tête.

La référence est l'image TeX Live du `Dockerfile`, épinglée par tag et par digest : `pdflatex`, deux passes, police Roboto de TeX Live. La CI compile avec ce même `Dockerfile`. `task build` utilise le TeX Live local, dont le rendu peut différer.

Les PDF sortent dans `out/`.

## Télécharger les CV

| Version    | URL stable |
|------------|------------|
| Entreprise | https://github.com/PaulPerigault/cv-latex/releases/download/latest/cv-entreprise.pdf |
| École      | https://github.com/PaulPerigault/cv-latex/releases/download/latest/cv-ecole.pdf |
| Anglais    | https://github.com/PaulPerigault/cv-latex/releases/download/latest/cv-en.pdf |

## PDF produits par la CI, jamais commités

`out/` reste hors Git. Le workflow `Build CV` teste l'outil Go sous Linux, Windows et macOS, compile les trois versions et les contrôle à chaque pull request vers `main` et à chaque push sur `main`, puis les place dans l'artefact `CV_Paul_Perigault`, conservé 30 jours.

À chaque push sur `main`, si les tests et le contrôle passent, il met aussi à jour la release `latest` : le tag `latest` est déplacé sur le commit courant et les trois PDF sont remplacés. Le corps de la release contient la date et le SHA de ce commit.
