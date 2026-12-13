# DataDex — catalogue MangaDex

Projet Ynov B1 Info « DataDex : fetch & show », réalisé en binôme par Arthur et jawad.

## Présentation

DataDex est un site web qui présente un catalogue de mangas. Les données viennent de l'**API REST MangaDex**, au format JSON.

Le serveur est écrit en **Go**, les pages en **HTML** (`html/template`) et le design en **CSS**. Il n'y a aucun JavaScript : la recherche, les filtres, la pagination et les favoris sont calculés en Go, sans utiliser les fonctions de recherche ou de filtre de l'API.

### Fonctionnalités

- **Recherche** sur 3 propriétés : titre, description et auteur (sans tenir compte des majuscules).
- **Filtres cumulables** sur 3 propriétés : statut, démographie et classification.
- **Pagination** avec 10, 20 ou 30 mangas par page, au choix de l'utilisateur.
- **Favoris** : ajout et suppression, enregistrés dans `data/favorites.json` (communs à tous les visiteurs).
- **Page détail** : auteur, année, nombre de volumes et de chapitres, statistiques du forum.
- **Proxy des couvertures** : les images passent par notre serveur, car MangaDex bloque l'affichage direct depuis un autre site.
- **Gestion des erreurs** : pages d'erreur avec le bon code HTTP (404, 400, 405, 502). Le site ne plante pas si l'API est hors ligne.
- **Design** : mode sombre automatique, site responsive (téléphone), navigation au clavier.

## Installation et lancement

### Prérequis

- [Go](https://go.dev/dl/) version 1.27 ou plus récente
- Git
- Une connexion internet (le site interroge l'API MangaDex)

### Lancer le projet

```bash
git clone https://github.com/jawad191/Projet-Data-dex-.git
cd Projet-Data-dex-
go run .
```

Puis ouvrir **http://localhost:8080** dans un navigateur.

## Routes

| Méthode | Route | Description |
|---|---|---|
| GET | `/` | Accueil : présentation du site et 6 mangas à la une |
| GET | `/collection` | Collection avec filtres (`status`, `demographic`, `rating`) et pagination (`page`, `size`) |
| GET | `/search?q=...` | Résultats de recherche sur le titre, la description et l'auteur |
| GET | `/manga/{id}` | Détail d'un manga |
| GET | `/favorites` | Liste des favoris |
| POST | `/favorites/add` | Ajoute un manga aux favoris (champ `id`) |
| POST | `/favorites/remove` | Retire un manga des favoris (champ `id`) |
| GET | `/about` | À propos du projet et FAQ |
| GET | `/cover?id=...&file=...` | Proxy : renvoie l'image de couverture depuis MangaDex |
| GET | `/static/...` | Fichiers statiques (CSS) |

Toute autre adresse affiche une page d'erreur 404.

## API utilisée : MangaDex

- Documentation : https://api.mangadex.org/docs/
- API REST publique, au format JSON, sans clé d'accès
- Limite d'environ 5 requêtes par seconde : la collection est gardée en cache 2 minutes pour la respecter.

| Endpoint | Utilisation dans le site |
|---|---|
| `GET /manga?limit=60&includes[]=cover_art&includes[]=author&includes[]=artist` | La collection de 60 mangas, avec couvertures et auteurs inclus |
| `GET /manga/{id}` | Les informations d'un manga pour la page détail |
| `GET /manga/{id}/aggregate` | Le nombre de volumes et de chapitres |
| `GET /statistics/manga/{id}` | Les statistiques du forum (nombre de commentaires) |
| `uploads.mangadex.org/covers/{id}/{fichier}.256.jpg` | Les images de couverture (miniature de 256 px) |

## Organisation du code

```
main.go                  serveur : routes, rendu des pages, erreurs
internal/api/            appels à l'API MangaDex, décodage JSON, cache, proxy d'images
internal/service/        recherche, filtres et pagination
internal/store/          lecture et écriture des favoris
web/templates/           pages HTML
web/static/style.css     design du site
data/favorites.json      liste des favoris
```
