package yboost

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const (
	dbPath         = "yboost.db"
	backupFilePath = "backup_data.sql"
)

var db *sql.DB

func OpenDB() (*sql.DB, error) {
	if db == nil {
		return nil, fmt.Errorf("DB non initialisée")
	}
	return db, nil
}

func InitDB() {
	// var err error
	// db, err = sql.Open("sqlite3", "yboost.db")
	// if err != nil {
	// 	panic(err)
	// }

	//Verification explicite de l'existence du fichier .db
	const dbPath = "yboost.db"
	_, err := os.Stat(dbPath)
	dbExists := !errors.Is(err, os.ErrNotExist)
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		ErrorLogger.Fatalf("Erreur de l'ouverture SQLite: %v", err)
	}
	//Verification que la connexion répond réellement
	if err = db.Ping(); err != nil {
		ErrorLogger.Fatalf("Impossible de joindre la DB: %v", err)
	}
	//Activation du ON DELETE CASCADE defini dans la table de Session
	if _, err = db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		ErrorLogger.Fatalf("Impossible d'activer les foreign_keys: %v", err)
	}
	if !dbExists {
		InfoLogger.Printf("Fichier %s introuvable: creation automatique effecuée.", dbPath)
	} else {
		InfoLogger.Printf("Connexion reussie a la base de donnees %s.", dbPath)
	}
}

func CreateDB() {
	InitDB()

	schema := `
	CREATE TABLE IF NOT EXISTS Users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		photo_profil TEXT 
	);

	CREATE TABLE IF NOT EXISTS Session (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		token TEXT NOT NULL,
		FOREIGN KEY(user_id) REFERENCES Users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS Recipes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		description TEXT,
		ingredients TEXT NOT NULL,
		country_of_origin TEXT,
		dish_type TEXT, /*exemple: entree, plat, dessert, boisson, etc.*/
		diet_type TEXT, /*exemple: vegan, vegetarien, sans gluten, etc.*/
		instructions TEXT NOT NULL,
		photo_url TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(user_id) REFERENCES Users(id) ON DELETE CASCADE
	);
	CREATE TABLE IF NOT EXISTS Comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		recipe_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(user_id) REFERENCES Users(id) ON DELETE CASCADE,
		FOREIGN KEY(recipe_id) REFERENCES Recipes(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS Favorites (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		recipe_id INTEGER NOT NULL,
		UNIQUE(user_id, recipe_id),
		FOREIGN KEY(user_id) REFERENCES Users(id) ON DELETE CASCADE,
		FOREIGN KEY(recipe_id) REFERENCES Recipes(id) ON DELETE CASCADE
	);

	`
	if _, err := db.Exec(schema); err != nil {
		ErrorLogger.Fatalf("Erreur lors de la création des tables: %v", err)
	}
	InfoLogger.Println("Verification/creation des tables terminee.")

	restoreFromBackupFile()
	if err := saveBackupToFile(); err != nil {
		ErrorLogger.Printf("Erreur sauvegarde initiale: %v", err)
	}
}

func sqlQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// Sauvegarde les données actuelles dans backup_data.sql (sans écraser si la base est vide)
func saveBackupToFile() error {
	if db == nil {
		return fmt.Errorf("DB non initialisée")
	}

	var userCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM Users").Scan(&userCount); err != nil {
		return err
	}
	if userCount == 0 {
		return nil
	}

	var b strings.Builder

	rowsU, err := db.Query(`SELECT id, username, email, password_hash, COALESCE(photo_profil, '') FROM Users ORDER BY id ASC`)
	if err != nil {
		return err
	}
	defer rowsU.Close()
	for rowsU.Next() {
		var id int
		var u, e, h, pp string
		if err := rowsU.Scan(&id, &u, &e, &h, &pp); err == nil {
			fmt.Fprintf(&b, "INSERT OR IGNORE INTO Users (id, username, email, password_hash, photo_profil) VALUES (%d, %s, %s, %s, %s);\n",
				id, sqlQuote(u), sqlQuote(e), sqlQuote(h), sqlQuote(pp))
		}
	}

	rowsR, err := db.Query(`SELECT id, user_id, title, COALESCE(description, ''), ingredients, COALESCE(country_of_origin, ''), COALESCE(dish_type, ''), COALESCE(diet_type, ''), instructions, COALESCE(photo_url, '') FROM Recipes ORDER BY id ASC`)
	if err != nil {
		return err
	}
	defer rowsR.Close()
	for rowsR.Next() {
		var id, uid int
		var title, desc, ing, country, dish, diet, instr, photo string
		if err := rowsR.Scan(&id, &uid, &title, &desc, &ing, &country, &dish, &diet, &instr, &photo); err == nil {
			fmt.Fprintf(&b, "INSERT OR IGNORE INTO Recipes (id, user_id, title, description, ingredients, country_of_origin, dish_type, diet_type, instructions, photo_url) VALUES (%d, %d, %s, %s, %s, %s, %s, %s, %s, %s);\n",
				id, uid, sqlQuote(title), sqlQuote(desc), sqlQuote(ing), sqlQuote(country), sqlQuote(dish), sqlQuote(diet), sqlQuote(instr), sqlQuote(photo))
		}
	}

	rowsC, err := db.Query(`SELECT id, user_id, recipe_id, content FROM Comments ORDER BY id ASC`)
	if err != nil {
		return err
	}
	defer rowsC.Close()
	for rowsC.Next() {
		var id, uid, rid int
		var content string
		if err := rowsC.Scan(&id, &uid, &rid, &content); err == nil {
			fmt.Fprintf(&b, "INSERT OR IGNORE INTO Comments (id, user_id, recipe_id, content) VALUES (%d, %d, %d, %s);\n",
				id, uid, rid, sqlQuote(content))
		}
	}

	rowsF, err := db.Query(`SELECT id, user_id, recipe_id FROM Favorites ORDER BY id ASC`)
	if err != nil {
		return err
	}
	defer rowsF.Close()
	for rowsF.Next() {
		var id, uid, rid int
		if err := rowsF.Scan(&id, &uid, &rid); err == nil {
			fmt.Fprintf(&b, "INSERT OR IGNORE INTO Favorites (id, user_id, recipe_id) VALUES (%d, %d, %d);\n",
				id, uid, rid)
		}
	}
	if err := os.MkdirAll("backup", 0750); err != nil {
		return err
	}
	return os.WriteFile(backupFilePath, []byte(b.String()), 0600)
}

// Réinjecte automatiquement backup_data.sql si la table Users est vide
func restoreFromBackupFile() {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM Users").Scan(&count); err != nil || count > 0 {
		return
	}

	content, err := os.ReadFile(backupFilePath)
	if err != nil || strings.TrimSpace(string(content)) == "" {
		return
	}

	if _, err := db.Exec(string(content)); err != nil {
		ErrorLogger.Printf("Erreur restauration depuis %s: %v", backupFilePath, err)
		return
	}
	InfoLogger.Printf("Données restaurées depuis %s.", backupFilePath)
}

// À appeler après une création/modification de donnée (inscription, recette, etc.)
func AutoBackupAsync() {
	go func() {
		if err := saveBackupToFile(); err != nil {
			ErrorLogger.Printf("Sauvegarde auto échouée: %v", err)
		}
	}()
}

// À appeler au démarrage du serveur
func StartAutoBackup(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			if err := saveBackupToFile(); err != nil {
				ErrorLogger.Printf("Sauvegarde périodique échouée: %v", err)
			}
		}
	}()
}

func getUserPP(email string) (string, error) {
	var pp string
	//Ajout de COALESCE pour transformer le NULL de SQLite en chaine vide ""
	err := db.QueryRow("SELECT COALESCE(photo_profil, '') FROM Users WHERE email = ?", email).Scan(&pp)
	if err != nil && err != sql.ErrNoRows {
		ErrorLogger.Printf("Erreur récupération photo_profil pour %s: %v", email, err)
	}
	return pp, err
}
