# Guide d’utilisation d’excad

[excad](README.md) permet d’explorer des journaux HTTP Caddy depuis un terminal.
Chaque groupe de requêtes peut être ouvert pour consulter les événements
qui le composent, jusqu’au JSON d’origine.

## Premier lancement

Depuis la racine du projet, compiler avec Go 1.26 ou plus récent et ouvrir
les [six requêtes fictives de démonstration](testdata/example.jsonl).

```sh
make build
./excad --lang fr testdata/example.jsonl
```

Sans Make, compiler avec `go build -buildvcs=false -o excad .`.
Dans l’interface, **Tab** ouvre le menu des actions, **Entrée** valide,
**Échap** revient à l’étape précédente et **q** quitte la vue principale.

## Langue de l’interface

L’anglais est la langue par défaut. Placer `--lang fr` ou `--lang en` avant
le chemin pour choisir la langue au démarrage. Ce guide utilise les libellés français.

Appuyer sur **F2** ou choisir **Tab → Switch to French** pour passer au français.
En français, l’action s’appelle **Passer en anglais**. Le changement vaut pour
la session en cours et conserve les filtres, le tri, la sélection et l’historique.
Les données des journaux et les libellés des règles personnalisées restent inchangés.

## Ouvrir ses journaux

```sh
./excad
./excad /chemin/vers/access.log
./excad /chemin/vers/les/journaux
./excad /chemin/vers/access.log.gz
```

Sans argument, excad lit les fichiers ordinaires `.log`, `.gz`, `.jsonl` et
`.ndjson` du répertoire courant, sans descendre dans les sous-répertoires.
Un chemin de fichier explicite fonctionne quelle que soit son extension.
Chaque ligne doit contenir un objet JSON d’accès Caddy avec un horodatage
Unix numérique, une méthode, une URI et un statut. Les lignes invalides
sont comptées et ignorées. La touche **v** affiche le bilan et les erreurs
de lecture, notamment celles des archives endommagées.

Les sources sont ouvertes en lecture seule. Les requêtes et leur JSON
restent en mémoire jusqu’à la fermeture. L’application lit les fichiers une
fois au démarrage et additionne les entrées, y compris si deux fichiers
contiennent les mêmes requêtes.

## Retrouver les requêtes à l’origine d’une erreur

Dans la démonstration, trois requêtes sur six ont échoué. Pour retrouver
les chemins concernés et vérifier si un nouvel essai a réussi, suivre ces étapes.

1. Sur l’accueil, sélectionner **Erreurs 4xx/5xx** et appuyer sur **Entrée**.
2. Ouvrir **Tab → Regrouper / statistiques**, puis **URI sans GET**.
3. Ouvrir `/search` pour voir les deux réponses 503 dans l’ordre chronologique. Les requêtes ont des paramètres différents.
4. Appuyer sur **i** pour suivre l’IP de la requête sélectionnée.
5. Appuyer sur **t** puis **Entrée** pour retirer le filtre des erreurs. Répéter pour retirer celui de l’URI. Il reste quatre requêtes de la même IP, dont une nouvelle tentative réussie sur `/search?q=maps`.
6. Ouvrir une requête avec **Entrée**. La première ligne mène au JSON original indenté. Sur une valeur, **Entrée** ajoute un filtre et **b** regroupe les requêtes par ce champ, y compris dans un tableau JSON.

**Échap** revient à l’étape précédente avec ses filtres, son tri et sa position.

## Commandes

| Touches | Action |
| --- | --- |
| F2 | Basculer entre le français et l’anglais |
| ↑ ↓, Page précédente / suivante, Début / Fin | Parcourir les lignes |
| ← → | Choisir une colonne ou faire défiler le détail |
| Entrée | Ouvrir un groupe, une requête ou filtrer sur un champ |
| g, l | Regrouper la sélection filtrée ou revenir à sa liste chronologique |
| u | Regrouper par URI, puis basculer avec ou sans paramètres |
| e, i, j | Isoler les erreurs, explorer par IP, afficher le JSON |
| b | Dans le JSON, regrouper les requêtes par le champ sélectionné |
| f | Filtrer sur la cellule sélectionnée dans les requêtes, ou sur la valeur la plus fréquente à l’accueil |
| t | Sélectionner un filtre, puis Entrée pour le retirer |
| p | Restreindre la période en heure locale |
| /, r | Rechercher dans le JSON source en texte sans distinction de casse ou avec une expression régulière Go |
| s | Trier par la colonne active, puis inverser le sens |
| c | Choisir les colonnes avec Espace et activer une colonne avec Entrée |
| +, - | Élargir ou réduire la colonne active |
| [ et ] | Faire défiler une valeur longue |
| v | Consulter le bilan de lecture |
| q | Quitter depuis une vue principale |

## Période et filtres

Les filtres se cumulent par intersection. Pour la période, saisir une date
comme `2025-01-15`, un instant à la minute ou à la seconde, ou un intervalle
comme `2025-01-15 09:00 .. 2025-01-16 18:30`. La dernière minute indiquée
est incluse. Une borne peut rester vide, par exemple `..2025-01-16`.
Les heures sont celles du fuseau local de la machine.

La recherche porte sur le JSON source. Par exemple, **/** suivi de
`/search` retrouve les trois recherches de la démonstration. Avec **r**,
l’expression `"status"\s*:\s*5[0-9]{2}` sélectionne les réponses 5xx.

## Lecture des chiffres

À l’accueil, **Valeurs** indique le nombre de valeurs distinctes. Les colonnes
suivantes donnent la valeur la plus fréquente, son nombre de requêtes et sa
part. **Entrée** sur le nom d’une dimension ouvre sa distribution complète.
Dans une distribution, **Entrée** sur la colonne **IP** regroupe les requêtes
du groupe par adresse. Sur **Erreurs** ou **% err.**, cette touche ouvre les
réponses 4xx et 5xx du groupe.

- Le domaine est normalisé en minuscules sans le port. Le champ **Hôte original** reste disponible.
- Les IP distinctes proviennent de `client_ip`, avec repli sur `remote_ip`. Plusieurs personnes peuvent partager une IP et une personne peut en utiliser plusieurs.
- Les volumes envoyés et reçus correspondent à `size` et `bytes_read`. La latence vient de `duration` en secondes. Un P95 de 200 ms signifie qu’au moins 95 % des requêtes ont pris 200 ms ou moins.
- Le symbole ∅ indique une valeur absente ou vide. Les regroupements JSON conservent les indices des tableaux et distinguent une clé absente, la valeur `null` et la chaîne `"null"`.

## Classification

Les [règles intégrées](internal/traffic/rules.json) s’appliquent à chaque requête.
Les champs **Trafic** et **Motif du trafic** donnent la catégorie estimée
et sa justification. La catégorie reste une hypothèse, y compris quand un
robot se déclare dans son User-Agent.

Pour personnaliser les règles, copier le fichier intégré, modifier la copie,
puis la passer à excad avec `-rules`.

```sh
cp internal/traffic/rules.json mes-regles.json
./excad -rules mes-regles.json /chemin/vers/les/journaux
```

Le fichier fourni remplace toutes les règles intégrées. La première règle
dont toutes les conditions correspondent est retenue. Sans correspondance,
la requête est classée **Non identifié**.

Chaque règle contient `class`, `reason` et une ou plusieurs expressions
régulières Go sur `agent`, `path`, `ip`, `domain`, `status`, `method`, `referer`,
`accept` ou `fetch`. Exemple de règle pour une sonde interne avec un chemin dédié.

```json
[
  {
    "class": "Monitoring",
    "reason": "Sonde interne sur le chemin de santé",
    "path": "^/health$",
    "ip": "^192[.]0[.]2[.]",
    "method": "^(GET|HEAD)$"
  }
]
```

## Vérification

```sh
make test
```

Sans Make, lancer `go test -buildvcs=false ./...`. Les tests utilisent les
données fictives de la démonstration et des fichiers temporaires. Aucun
serveur Caddy ni journal personnel n’est nécessaire.
