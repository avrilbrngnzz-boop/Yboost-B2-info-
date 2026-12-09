# Yboost-B2-info-

Avril Ludivine Thibaud

## Configuration du serveur

Créer `.env` à la racine du projet et y définir l'adresse d'écoute :

```env
SERVER_ADDR=:8080
```

`SERVER_ADDR` attend une adresse réseau Go (`:8080`, `localhost:8080` ou `127.0.0.1:8080`), pas une URL avec `http://`. Si la variable est absente ou vide, le serveur utilise `:8080`.
