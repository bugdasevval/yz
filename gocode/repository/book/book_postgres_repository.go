package repository

import (
	"database/sql"
	"gocode/models"
	"log"
)

type BookRepository struct{}

func logFatal(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func (b BookRepository) GetBooks(db *sql.DB, book models.Book, books []models.Book) ([]models.Book, error) {
	rows, err := db.Query("SELECT *FROM Books")
	if err != nil {
		return []models.Book{}, err
	}
	defer rows.Close()
	for rows.Next() {
		err = rows.Scan(&book.ID, &book.Title, &book.Author, &book.Year)
		books = append(books, book)
	}
	if err != nil {
		return []models.Book{}, err
	}
	return books, nil
}
func (b BookRepository) GetBook(db *sql.DB, book models.Book, id int) (models.Book, error) {
	rows := db.QueryRow("SELECT *FROM Books WHERE id = $1", id)

	err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.Year)
	if err != nil {
		return models.Book{}, err
	}
	return book, nil
}

func (b BookRepository) AddBook(db *sql.DB, book models.Book) (int, error) {
	err := db.QueryRow("INSERT INTO Books(title,author,year) VALUES($1, $2, $3) RETURNING id;",
		book.Title, book.Author, book.Year).Scan(&book.ID)

	if err != nil {
		return 0, err
	}
	return book.ID, nil
}

func (b BookRepository) UpdateBook(db *sql.DB, book models.Book) (int64, error) {
	result, err := db.Exec("UPDATE Books SET title=$1, author=$2, year=$3 WHERE id=$4 ",
		&book.Title, &book.Author, &book.Year, &book.ID)
	if err != nil {
		return 0, err
	}

	rowsUpdated, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	return rowsUpdated, nil
}

func (b BookRepository) RemoveBook(db *sql.DB, id int) (int64, error) {
	result, err := db.Exec("DELETE FROM Books WHERE id = $1", id)
	if err != nil {
		return 0, err
	}
	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return 0, err
	}
	return rowsAffected, nil

}
