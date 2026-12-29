package driver

import (
	"database/sql" //Genel veritabanı arayüzü.
	"log"
	"os"

	"github.com/lib/pq" //PostgreSQL ile konuşmayı sağlayan sürücü.
)

var db *sql.DB //sql.DB, tek bir fiziksel bağlantıdan ziyade veritabanı bağlantı havuzunu (connection pool) temsil eder.
//Yani uygulama aynı veritabanına birden fazla sorgu gönderebilir ve bağlantıları yönetebilir.

func logFatal(err error) { //error, Go'nun yerleşik hata interfacedir.
	if err != nil {
		log.Fatal(err) //Hata mesajını loglar ve programı sonlandırır.
	}
}
func ConnectDB() *sql.DB {
	//pq.ParseURL, Bu fonksiyon PostgreSQL bağlantı URL'sini PostgreSQL sürücüsünün kullanabileceği bağlantı bilgilerine dönüştürür.
	pgURL, err := pq.ParseURL(os.Getenv("AIVENSQL_URL")) //os.Getenv, işletim sistemindeki ortam değişkenini okur.
	logFatal(err)

	db, err = sql.Open("postgres", pgURL) //sql.Open veritabanı sürücüsünü kullanarak bir sql.DB nesnesi oluşturur.
	logFatal(err)

	err = db.Ping()
	logFatal(err)
	return db
}
