package controllers

import (
	"database/sql"
	"encoding/json"
	"gocode/models"
	repository "gocode/repository/book"
	"gocode/utils"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

var books []models.Book

type Controller struct{}

func logFatal(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func (c Controller) GetBooks(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var book models.Book
		var error models.Error

		books = []models.Book{}
		bookRepo := repository.BookRepository{}
		books, err := bookRepo.GetBooks(db, book, books)

		if err != nil {
			error.Message = "server error"
			utils.SendError(w, http.StatusInternalServerError, error)
			return
		}
		w.Header().Set("content-type", "app json")
		utils.SendSuccess(w, books)
	}
}

func (c Controller) GetBook(db *sql.DB) http.HandlerFunc { //Geriye, HTTP isteklerini karşılayan bir fonksiyon döndürüyor. http.HandleFunc("/books", ctrl.AddBook(db)) şeklinde route'a bağlanabilir.
	return func(w http.ResponseWriter, r *http.Request) {
		var book models.Book
		var error models.Error

		params := mux.Vars(r) // mux.Vars(r) URL içerisindeki değişken parametreleri alır.
		books = []models.Book{}
		bookRepo := repository.BookRepository{}

		id, err := strconv.Atoi(params["id"])

		if err != nil {
			error.Message = "incorrect ıd error"
			utils.SendError(w, http.StatusBadRequest, error)
			return
		}

		book, err = bookRepo.GetBook(db, book, id)
		if err != nil {
			error.Message = "server error"
			utils.SendError(w, http.StatusInternalServerError, error)
			return
		}
		w.Header().Set("content-type", "app json")
		utils.SendSuccess(w, book)
	}
}

func (C Controller) AddBook(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var book models.Book
		var error models.Error

		json.NewDecoder(r.Body).Decode(&book) //gelen isteğin gövdesindeki veriyi temsil eder. Ancak bu veri henüz models.Book türünde değildir. Okunması ve dönüştürülmesi gerekir.
		if book.Author == "" || book.Title == "" || book.Year == "" {
			error.Message = "enter missing file"
			utils.SendError(w, http.StatusBadRequest, error)
			return
		}

		bookRepo := repository.BookRepository{} //Burada repository paketinin içerisindeki BookRepository struct'ından yeni bir değer oluşturuyoruz.
		bookID, err := bookRepo.AddBook(db, book)

		if err != nil {
			error.Message = "server error"
			utils.SendError(w, http.StatusInternalServerError, error)
			return
		}
		w.Header().Set("Content-Type", "Text/Plain") //Bu satır, HTTP yanıtının hangi formatta ve nasıl yorumlanacağını istemciye bildirir.
		utils.SendSuccess(w, bookID)
	}
}

func (c Controller) UpdateBook(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var book models.Book
		var error models.Error

		json.NewDecoder(r.Body).Decode(&book) //gelen isteğin gövdesindeki veriyi temsil eder. Ancak bu veri henüz models.Book türünde değildir. Okunması ve dönüştürülmesi gerekir.

		if book.Author == "" || book.Title == "" || book.Year == "" {
			error.Message = "enter missing file"
			utils.SendError(w, http.StatusBadRequest, error)
			return
		}

		bookRepo := repository.BookRepository{} //Burada repository paketinin içerisindeki BookRepository struct'ından yeni bir değer oluşturuyoruz.
		rowsAffected, err := bookRepo.UpdateBook(db, book)

		if err != nil {
			error.Message = "server error"
			utils.SendError(w, http.StatusInternalServerError, error)
			return
		}
		w.Header().Set("Content-Type", "Text/Plain") //Bu satır, HTTP yanıtının hangi formatta ve nasıl yorumlanacağını istemciye bildirir.
		utils.SendSuccess(w, rowsAffected)
	}
}

func (c Controller) RemoveBook(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var error models.Error
		// mux.Vars(r) URL içerisindeki değişken parametreleri alır.
		params := mux.Vars(r) //Öncelikle mux, Go'da HTTP yönlendirmesi (routing) için kullanılan gorilla/mux paketidir.

		bookRepo := repository.BookRepository{} //Burada repository paketinin içerisindeki BookRepository struct'ından yeni bir değer oluşturuyoruz.

		id, err := strconv.Atoi(params["id"])
		if err != nil {
			error.Message = "incorrect id"
			utils.SendError(w, http.StatusBadRequest, error)
			return
		}

		rowsAffected, err := bookRepo.RemoveBook(db, id)
		if err != nil {
			error.Message = "server error"
			utils.SendError(w, http.StatusInternalServerError, error)
			return
		}

		w.Header().Set("Content-Type", "Text/Plain")
		utils.SendSuccess(w, rowsAffected)
	}
}
