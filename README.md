# NetCat — TCP Group Chat

Réimplémentation de NetCat en Go sous forme de chat TCP multi-clients.
Le serveur accepte jusqu'à 10 connexions simultanées et gère plusieurs salons de discussion.

```
         _nnnn_
        dGGGGMMb
       @p~qp~~qMb
       M|@||@) M|
       @,----.JM|
      JS^\__/  qKL
     dZP        qKRb
    dZP          qKKb
   fZP            SMMb
   HZM            MMMM
   FqM            MMMM
 __| ".        |\dS"qML
 |    `.       | `' \Zq
_)      \.___.,|     .'
\____   )MMMMMP|   .'
     `-'       `--'
```

---

## Prérequis

- Go 1.21 ou supérieur

---

## Installation

```bash
git clone https://github.com/sebastien1000/net-cat.git
cd net-cat
```

---

## Lancer le projet

```bash
# Port par défaut (8989)
go run .

# Port personnalisé
go run . 2525

# Mauvaise utilisation
go run . 2525 localhost
# → [USAGE]: ./TCPChat $port
```

## Se connecter en tant que client

```bash
nc localhost 2525
```

---

## Commandes disponibles

| Commande | Description |
|---|---|
| `/nick <nouveau_nom>` | Changer de pseudo |
| `/msg <user> <message>` | Envoyer un message privé |
| `/me <action>` | Afficher une action |
| `/users` | Lister tous les utilisateurs connectés |
| `/list` | Lister les users dans le salon actuel |
| `/whoami` | Afficher son pseudo et son salon |
| `/rooms` | Lister les salons disponibles |
| `/create <nom>` | Créer un nouveau salon |
| `/join <nom>` | Rejoindre un salon |
| `/leave` | Retourner dans le salon general |
| `/quit` | Quitter le chat |
| `/help` | Afficher l'aide |

---

## Structure du projet

```
net-cat/
├── main.go       # Point d'entrée, gestion du port
├── server.go     # Serveur TCP, structs Client/Room, logs, mutex
├── client.go     # Gestion des clients et des commandes
├── utils.go      # Fonction broadcast
├── .gitignore
└── README.md
```

---

## Fonctionnalités

- Connexion TCP entre le serveur et plusieurs clients
- Nom d'utilisateur obligatoire à la connexion (non vide, unique)
- Maximum 10 connexions simultanées
- Les messages vides ne sont pas diffusés
- Les nouveaux clients reçoivent l'historique complet à la connexion
- Notification quand un client rejoint ou quitte le chat
- Messages horodatés, par exemple :

```
[2026-03-02 09:12:01][Sebastien]:Hello world!
```

- Changement de pseudo en live
- Système de salons (créer, rejoindre, quitter)
- Messages privés entre clients
- Logs sauvegardés dans un fichier

---

## Auteur

Dépôt GitHub : https://github.com/sebastien1000/net-cat

Projet réalisé dans le cadre de la formation [Zone01 Normandie](https://zone01normandie.org).
