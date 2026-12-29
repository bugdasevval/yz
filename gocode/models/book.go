package models

type Book struct {
	ID int `json:"id"` //Backtick (`) içerisinde yazılan kısım struct tag olarak adlandırılır.
	//Go'ya, bu alanın JSON'a dönüştürülürken hangi isimle temsil edileceğini söyler.
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   string `json:"year"`
}
