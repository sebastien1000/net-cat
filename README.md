Net-Cat

net-Cat est un serveur TCP simple écrit en Go.
Il écoute sur le port 8989, affiche un message de bienvenue avec un ASCII art, puis demande le nom du client lors de la connexion.

Fonctionnement :

Le serveur démarre et écoute sur le port 8989.
Le client va se connecter, le message de bienvenue va s’afficher pour le confirmer.

Le client entre son nom et il ressortira côté serveur.

Pour lancer le serveur il faut avoir Go d'installer.

Dans le dossier du projet taper :

go run main.go

Le serveur affichera :

Listening on the port : 8989
Se connecter en tant que client

Depuis un autre terminal il faudra écrire :
nc localhost 8989
