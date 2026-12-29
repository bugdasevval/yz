package middleware

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"gocode/models"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type response struct {
	ID      int64  `json:"id,omitempty"`
	Message string `json:"message,omitempty"`
}

func createConnection() *sql.DB {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("error loading", err)
	}
	db, err := sql.Open("postgres", os.Getenv("POSTGRES_URL"))
	if err != nil {
		panic(err)
	}
	err = db.Ping()
	if err != nil {
		panic(err)
	}
	fmt.Println("successfully connected")
	return db
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		log.Fatalf("decode hatası: %v", err)
	}
	insertedID := insertUser(user)
	res := response{
		ID:      insertedID,
		Message: "user creared",
	}
	json.NewEncoder(w).Encode(res)

}

func insertUser(user models.User) int64 {
	db := createConnection()
	defer db.Close()

	sql := `INSERT INTO users (name, location, age) VALUES ($1, $2, $3) RETURNING id`
	var id int64
	// Sorguyu ve parametreleri Exec'e veriyoruz.
	err := db.QueryRow(sql, user.Name, user.Location, user.Age)
	if err != nil {
		log.Fatalf("unable to execute the query : %v", id)
	}
	return id
}
