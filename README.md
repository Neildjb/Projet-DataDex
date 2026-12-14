# Nova Tracker (Projet DataDex)

Site web en Go pour consulter le profil d'un joueur de **League of Legends**, avec les données de l'API officielle de Riot Games.

Projet réalisé par **Théo** et **Neil**, étudiants en B1 Informatique à Ynov.

## Fonctionnalités

- **Recherche** d'un joueur avec son Riot ID au format `Nom#Tag`.
- **Page profil** avec :
  - l'icône, le niveau et le pseudo#tag ;
  - le rang classé (Solo/Duo et Flex), les LP et le % de victoires ;
  - le KDA moyen sur les dernières parties ;
  - les 3 champions les plus joués ;
  - la liste des 10 dernières parties : champion, victoire ou défaite, durée, KDA, CS et objets.
- **Page d'erreur** si le joueur n'existe pas ou si l'API Riot ne répond pas.

## Installation

### 1. Prérequis

- [Go](https://go.dev/dl/) installé.
- Une clé d'API Riot, à récupérer sur [developer.riotgames.com](https://developer.riotgames.com/). Une clé de développement expire au bout de **24 h**.

### 2. Ajouter la clé d'API

À la racine du projet, crée un fichier `.env` en t'aidant du modèle `.env.example` :

```
RIOT_API_KEY=RGAPI-ta-cle-ici
```

Le fichier `.env` est ignoré par git : ta clé ne part pas sur GitHub.

### 3. Lancer le site

```
go run .
```

Puis ouvre [http://localhost:8080](http://localhost:8080).

## Pages du site

| Adresse | Page |
|---|---|
| `/` | Accueil, avec la barre de recherche |
| `/search?riotid=Nom%23Tag` | Recherche : redirige vers le profil du joueur |
| `/player/{nom}/{tag}` | Profil du joueur |
| `/about` | À propos |

## Organisation du code

```
main.go         démarrage du serveur, routes, lecture du .env
api/            appels à l'API Riot (compte, rang, parties) et images (Data Dragon)
handlers/       une fonction par page : récupère les données et affiche le HTML
logic/          calculs : résumé d'une partie, stats du profil, filtres, pagination
model/          structures des données (compte, partie, joueur…)
storage/        sauvegarde des parties favorites (data/favorites.json)
html/           pages HTML (templates Go)
css/            style et images
```

## Limites connues

- Seuls les joueurs du serveur **EUW** sont pris en charge.
- La clé de développement Riot est limitée à 100 requêtes toutes les 2 minutes. C'est pour ça que le profil charge seulement 10 parties.
- Les favoris et la page de détail d'un match ne sont pas encore terminés.
