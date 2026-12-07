# AGENTS.md

Règles du dépôt. Source unique : `CLAUDE.md` importe ce fichier.

## Objet

CV de Paul Perigault en LaTeX, en trois versions qui partagent un seul jeu de contenu :

- entreprise (français) : CDI en Île-de-France, architecte solution, DevOps ou cloud ;
- école (français) : même fond, avec l'intervention en école d'ingénieurs présentée comme un objectif, jamais comme un fait ;
- anglais : traduction de la version entreprise.

Ce dépôt est public. Rien de confidentiel n'y entre.

## Structure

```
cv/preamble.tex          paquets, couleurs, styles (partagé)
cv/cv-entreprise.tex     point d'entrée, version entreprise
cv/cv-ecole.tex          point d'entrée, version école
cv/cv-en.tex             point d'entrée, version anglaise
cv/sections/contacts.tex coordonnées (partagé, sans langue)
cv/sections/fr/*.tex     une section par fichier, français
cv/sections/en/*.tex     une section par fichier, anglais
cv/sections/shared.tex   liens et listes identiques en français et en anglais
assets/                  photo
dev/                     outil Go : préparation, nettoyage et contrôle des PDF
out/                     PDF générés, hors Git
Taskfile.yml             commandes
```

Les versions ne diffèrent que par la sélection et l'ordre des briques. Pour changer un fait, on modifie une seule brique. `sections/fr/profile-ecole.tex` est la seule brique propre à la version école. Chaque autre brique française a son équivalent anglais de même nom.

## Commandes

Compilation avec `pdflatex` (deux passes), pilotée par Task :

```
task build         les trois versions
task entreprise    une version (aussi : task ecole, task en)
task check         contrôle les PDF de out/
task test          analyse et teste l'outil Go
task verify        test, compilation dans Docker, contrôle
task docker        compilation dans Docker, sans LaTeX local
task clean         supprime les fichiers auxiliaires
```

`task check` exige pour chaque version : une page, un journal sans Overfull, aucun texte sous 10 pt, aucun tiret cadratin, aucun « DevSecOps », aucun « Ingénieur » dans le titre d'en-tête.

Pas de script PowerShell. Une commande de plus va dans `Taskfile.yml` (ou en Go dans `dev/` si un outil est nécessaire), sans shell POSIX ni dépendance externe.

## Règles de contenu

- Le contenu vient de la matière et de la banque de faits de Paul, des fichiers privés tenus hors Git. Rien n'est inventé.
- Ce qui est marqué `[à confirmer]` ne sort jamais dans le CV.
- Les interdits sont listés dans la banque de faits. Ne pas les recopier ici ni dans un fichier suivi.
- Aucun chiffre sans source de Paul.
- Intitulé exact : « Apprenti DevOps ». Jamais « Ingénieur » avant le diplôme. Jamais DevSecOps.
- Séparer entreprise, école et projets personnels, dans les sections et dans les intitulés. Un projet d'école ou personnel ne passe jamais pour du travail en entreprise.
- Certifications : seulement celles obtenues, avec leur date réelle. Le nom de chacune est un lien `\href` vers sa page Credly, sans afficher l'URL.
- Style : simple, concret. Aucun tiret cadratin, aucun emoji, aucun mot creux (passionné, dynamique, force de proposition, expert, leader), aucune formule de brochure.
- Une page par version. Si le contenu déborde, couper d'abord ce qui sert le moins un poste d'architecte solution ou DevOps cloud. Ne jamais passer sous 10 pt pour le corps du texte.

## Git

- Commits en Conventional Commits : `<type>: <sujet>`, sujet en minuscules, 72 caractères au plus.
- Branche : `<type>/<n>-<slug>`.
- Aucune signature d'outil dans les commits ni dans les PR : pas de `Co-Authored-By`, pas de « Generated with ».
- Les PDF de `out/` ne sont jamais commités : `out/` est dans `.gitignore`. Ils sont produits par `task build` en local et par la CI (artefact du workflow, puis release `latest` à chaque push sur `main`). Ce qui entre sur `main` est donc publié.
- Les actions sont épinglées par SHA complet, version en commentaire.
- La matière et la banque de faits ne sont jamais commitées, copiées ni citées par leur chemin dans un fichier suivi.
