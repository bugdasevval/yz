package main

import (
	"fmt"
	"sync" //Eşzamanlı çalışan goroutineleri senkronize etmek için kullanılan standart bir Go paketidir.
	"time"
)

func main() {
	channel := make(chan string)

	var waitGroup sync.WaitGroup // WaitGroup, goroutinelerin tamamlanmasını beklememizi sağlar.
	waitGroup.Add(1)

	go func() {
		channel <- "hello"
		println("finishing")
		waitGroup.Done()
	}()
	time.Sleep(time.Second)

	message := <-channel
	fmt.Println(message)
	waitGroup.Wait() //
}

// import (
// 	"fmt"
// )

// func main() {

// 	messages := make(chan string)

// 	go fmt.Println("ping")

// 	go func() {
// 		messages <- "pong"
// 	}()

// 	fmt.Println("bekliyorum...")
// 	msg := <-messages
// 	fmt.Println("geldi:", msg)

// }

// import (
// 	"fmt"
// 	"log"
// )

// func main() {
// 	news, err := NewPublication("newspaper", "yaz", 12, "sw")
// 	if err != nil {
// 		log.Fatal(err) // "tür konusunda hata var" yazdırır ve çıkar
// 	}
// 	printPublicationDetails(news)
// }
// func printPublicationDetails(pub IPublication) {
// 	fmt.Printf("%s", pub)
// 	fmt.Printf("type:%T\n", pub)
// 	fmt.Printf("Name:%s\n", pub.GetName())
// 	fmt.Printf("Pages:%d\n", pub.GetPages())
// 	fmt.Printf("Publisher:%s\n", pub.GetPublisher())
// }

// import (
// 	"fmt"
// )

// func main() {
// 	var builder = newNotificationBuilder()

// 	builder.SetTitle("asmalı konak")
// 	builder.SetSubTitle("1.resim")
// 	builder.SetMessage("geçmişten bir görsel")
// 	builder.SetIcon("aler-icon.png")
// 	builder.SetImage("aler-image.png")
// 	builder.SetPriority(4)
// 	builder.SetType("alert")

// 	notif, err := builder.Build()
// 	if err != nil {
// 		fmt.Println("bu bildirmi oluştururken hata meydana geldi ", err)
// 	} else {
// 		fmt.Printf("notf:%+v", notif)
// 	}
// 	fmt.Println(" ")
// 	fmt.Println("title:", notif.title)
// }

// import (
// 	//	"go.mongodb.org/mongo-driver/v2/mongo"
// 	"context" //İşlemlere süre sınırı koymak ve iptal yönetimi
// 	"encoding/json"
// 	"log"
// 	"net/http"
// 	"os"
// 	"os/signal" //Ctrl+C gibi sinyalleri yakalamak
// 	"strings"
// 	"time"

// 	"github.com/go-chi/chi/v5"
// 	"github.com/go-chi/chi/v5/middleware"
// 	"github.com/thedevsaddam/renderer" //işleyici/oluşturucu . JSON ve HTML template yanıtları oluşturmak
// 	"gopkg.in/mgo.v2"
// 	"gopkg.in/mgo.v2/bson"
// )

// var rnd *renderer.Render //HTTP yanıtlarını JSON veya HTML olarak oluşturmak için kullanılıyor.
// var db *mgo.Database

// const ( //runtime boyunca değeri hiç değişmeyecek olan verileri tanımlamak için kullanılan anahtar kelimedir.
// 	hostName       string = "localhost:27017"
// 	dbName         string = "demo_todo"
// 	collectionName string = "todo"
// 	port           string = ":9000"
// )

// type (
// 	todoModel struct {
// 		ID        bson.ObjectId `bson:"_id,omitempty"`
// 		Title     string        `bson:"title"`
// 		Completed bool          `bson:"completed"`
// 		CreatedAt time.Time     `bson:"createdAt"`
// 	}

// 	todo struct {
// 		ID        string    `json:"id"`
// 		Title     string    `json:"title"`
// 		Completed bool      `json:"completed"`
// 		CreatedAt time.Time `json:"created_at"`
// 	}
// )

// func init() {
// 	rnd = renderer.New()
// 	sess, err := mgo.Dial(hostName) //MongoDB sunucusuna bağlanır ve bir oturum (*mgo.Session) döndürür.
// 	checkErr(err)
// 	sess.SetMode(mgo.Monotonic, true) //
// 	db = sess.DB(dbName)
// }
// func homeHandler(w http.ResponseWriter, r *http.Request) {
// 	err := rnd.Template(w, http.StatusOK, []string{"static/home.gohtml"}, nil)
// 	checkErr(err)
// }
// func fetchTodos(w http.ResponseWriter, r *http.Request) {
// 	todos := []todoModel{}

// 	if err := db.C(collectionName).
// 		Find(bson.M{}).
// 		All(&todos); err != nil {
// 		rnd.JSON(w, http.StatusProcessing, renderer.M{
// 			"message": "failed",
// 			"error":   err,
// 		})
// 		return
// 	}
// 	todoList := []todo{}
// 	for _, t := range todos {
// 		todoList = append(todoList, todo{
// 			ID:        t.ID.Hex(),
// 			Title:     t.Title,
// 			Completed: t.Completed,
// 			CreatedAt: t.CreatedAt,
// 		})
// 	}
// 	rnd.JSON(w, http.StatusOK, renderer.M{
// 		"data": todoList,
// 	})
// }
// func createTodo(w http.ResponseWriter, r *http.Request) {
// 	var t todo
// 	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
// 		rnd.JSON(w, http.StatusProcessing, err)
// 		return
// 	}
// 	if t.Title == "" {
// 		rnd.JSON(w, http.StatusBadRequest, renderer.M{
// 			"message": "title field is requried",
// 		})
// 		return
// 	}
// 	tm := todoModel{
// 		ID:        bson.NewObjectId(),
// 		Title:     t.Title,
// 		Completed: false,
// 		CreatedAt: time.Now(),
// 	}
// 	if err := db.C(collectionName).Insert(&tm); err != nil {
// 		rnd.JSON(w, http.StatusProcessing, renderer.M{
// 			"mesaage": "failed to save todo",
// 			"error":   err,
// 		})
// 		return
// 	}
// 	rnd.JSON(w, http.StatusCreated, renderer.M{
// 		"message": "created successfully",
// 		"todo_id": tm.ID.Hex(),
// 	})
// }
// func updateTodo(w http.ResponseWriter, r *http.Request) {
// 	id := strings.TrimSpace(chi.URLParam(r, "id"))
// 	if !bson.IsObjectIdHex(id) {
// 		rnd.JSON(w, http.StatusCreated, renderer.M{
// 			"message": "invalid id",
// 		})
// 		return
// 	}
// 	var t todo
// 	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
// 		rnd.JSON(w, http.StatusProcessing, err)
// 		return
// 	}

// 	if t.Title == "" {
// 		rnd.JSON(w, http.StatusBadRequest, renderer.M{
// 			"message": "title field is requried",
// 		})
// 		return
// 	}
// 	if err := db.C(collectionName).
// 		Update(
// 			bson.M{"_id": bson.ObjectIdHex(id)},
// 			bson.M{"title": t.Title, "completed": t.Completed},
// 		); err != nil {
// 		rnd.JSON(w, http.StatusProcessing, renderer.M{
// 			"mesaage": "failed to update todo",
// 			"error":   err,
// 		})
// 		return
// 	}
// 	rnd.JSON(w, http.StatusCreated, renderer.M{
// 		"message": "created successfully",
// 	})
// }
// func deleteTodo(w http.ResponseWriter, r *http.Request) {
// 	id := strings.TrimSpace(chi.URLParam(r, "id"))

// 	if !bson.IsObjectIdHex(id) {
// 		rnd.JSON(w, http.StatusCreated, renderer.M{
// 			"message": "invalid id",
// 		})
// 		return
// 	}
// 	if err := db.C(collectionName).RemoveId(bson.ObjectIdHex(id)); err != nil {
// 		rnd.JSON(w, http.StatusProcessing, renderer.M{
// 			"message": "delete todo",
// 			"error":   err,
// 		})
// 		return
// 	}
// 	rnd.JSON(w, http.StatusOK, renderer.M{
// 		"message": "delete successefully",
// 	})
// }

// func main() {
// 	StopChan := make(chan os.Signal)
// 	signal.Notify(StopChan, os.Interrupt)

// 	r := chi.NewRouter()
// 	r.Use(middleware.Logger)
// 	r.Get("/", homeHandler)
// 	r.Mount("/todo", todoHandlers())

// 	srv := &http.Server{
// 		Addr:         port,
// 		Handler:      r,
// 		ReadTimeout:  60 * time.Second,
// 		WriteTimeout: 60 * time.Second,
// 		IdleTimeout:  60 * time.Second,
// 	}

// 	go func() {
// 		log.Panicln("listening on port", port)
// 		if err := srv.ListenAndServe(); err != nil {
// 			log.Panicf("listen:%s\n", err)
// 		}
// 	}()
// 	<-StopChan
// 	log.Panicln("shutting down server")
// 	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 	srv.Shutdown(ctx)
// 	defer cancel()
// 	log.Println("server gracefully")
// }

// func todoHandlers() http.Handler {
// 	rg := chi.NewRouter()
// 	rg.Group(func(r chi.Router) {
// 		r.Get("/", fetchTodos)
// 		r.Post("/", createTodo)
// 		r.Put("/{id}", updateTodo)
// 		r.Delete("/{id}", deleteTodo)
// 	})
// 	return rg
// }

// func checkErr(err error) {
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// }

// import (
// 	"net/http"
// 	"text/template"
// 	"uuid"

// 	"golang.org/x/crypto/bcrypt"
// )

// type User struct { //Burada bir User nesnesi oluşturduk.
// 	Firstname string
// 	Lastname  string
// 	Username  string
// 	Password  string
// }

// var databaseUsers = map[string]User{} // USER ID, USER OBJECT
// var databaseSession = map[string]string{}
// var tpl *template.Template

// func init() {
// 	tpl = template.Must(template.ParseGlob("templates/*"))
// }
// func main() {
// 	http.HandleFunc("/", index)
// 	http.HandleFunc("/signup", signup)
// 	http.HandleFunc("/xyz", xyz)
// 	http.HandleFunc("/login", login)
// 	// http.HandleFunc("/set", set)
// 	// http.HandleFunc("/get", get)
// 	// http.HandleFunc("/expire", expire)

// 	http.ListenAndServe(":8080", nil)

// }
// func login(w http.ResponseWriter, r *http.Request) {
// 	if loggedIn(r) {
// 		http.Redirect(w, r, "/", http.StatusSeeOther)
// 		return
// 	}
// 	if r.Method == http.MethodPost {
// 		uname := r.FormValue("username")
// 		pwd := r.FormValue("password")

// 		u, ok := databaseUsers[uname]
// 		if !ok {
// 			http.Error(w, "hata", http.StatusForbidden)
// 			return
// 		}

// 		err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(pwd))
// 		if err != nil {
// 			http.Error(w, "not match", http.StatusForbidden)
// 			return
// 		}
// 		sID := uuid.NewV7()
// 		c := &http.Cookie{
// 			Name:  "user",
// 			Value: sID.String(),
// 		}
// 		http.SetCookie(w, c)
// 		databaseSession[c.Value] = uname
// 		http.Redirect(w, r, "/", http.StatusSeeOther)
// 		return
// 	}
// 	tpl.ExecuteTemplate(w, "login.gohtml", nil)
// }
// func index(w http.ResponseWriter, r *http.Request) {
// 	user := getUser(r)
// 	tpl.ExecuteTemplate(w, "index.gohtml", user)

// 	// fmt.Fprintln(w, `<h1><a href= "/set">Cookie Example</a></h1>`)
// 	// cookie, err := r.Cookie("session")
// 	// if err != nil {
// 	// 	sessionid := uuid.NewV7()
// 	// 	cookie = &http.Cookie{
// 	// 		Name:  "session",
// 	// 		Value: sessionid.String(),
// 	// 		//Secure: true,
// 	// 		HttpOnly: true,
// 	// 		Path:     "/",
// 	// 	}
// 	// 	http.SetCookie(w, cookie)
// 	// }
// 	// fmt.Println(cookie)
// }
// func signup(w http.ResponseWriter, r *http.Request) {
// 	if loggedIn(r) {
// 		http.Redirect(w, r, "/", http.StatusSeeOther)
// 		return
// 	}
// 	if r.Method == http.MethodPost {
// 		uname := r.FormValue("username")
// 		pwd := r.FormValue("password")
// 		fname := r.FormValue("firstname")
// 		lname := r.FormValue("lastname")

// 		if _, ok := databaseUsers[uname]; ok {
// 			http.Error(w, "bu kullanıcı adı alındı", http.StatusForbidden)
// 			return
// 		}
// 		sID := uuid.NewV7()
// 		c := &http.Cookie{
// 			Name:  "user",
// 			Value: sID.String(),
// 		}
// 		http.SetCookie(w, c)
// 		databaseSession[c.Value] = uname

// 		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
// 		if err != nil {
// 			http.Error(w, "Şifre hashlenirken hata oluştu", http.StatusInternalServerError)
// 			return
// 		}

// 		u := User{fname, lname, uname, string(hashedPassword)}
// 		databaseUsers[uname] = u

// 		http.Redirect(w, r, "/", http.StatusSeeOther)
// 		return

// 	}
// 	tpl.ExecuteTemplate(w, "signup.gohtml", nil)
// }
// func xyz(w http.ResponseWriter, r *http.Request) {
// 	user := getUser(r)
// 	if !loggedIn(r) {
// 		http.Redirect(w, r, "/login", http.StatusSeeOther)
// 	}
// 	tpl.ExecuteTemplate(w, "xyz.gohtml", user)
// }

// func set(w http.ResponseWriter, r *http.Request) {
// 	http.SetCookie(w, &http.Cookie{
// 		Name:  "cerez",
// 		Value: "Cerezin Degeri",
// 		Path:  "/",
// 	})
// 	fmt.Fprintln(w, `<h1><a href= "/get">Cookie Get</a></h1>`)
// }
// func get(w http.ResponseWriter, r *http.Request) {
// 	c, err := r.Cookie("cerez")
// 	if err != nil {
// 		http.Redirect(w, r, "/set", http.StatusSeeOther)
// 		return
// 	}
// 	fmt.Fprintln(w, `<h1>Cookie Value: `+c.Value+`</h1><br><a href= "/expire">Cookie Expire</a></h1>`)
// }

// func expire(w http.ResponseWriter, r *http.Request) {
// 	c, err := r.Cookie("cerez")
// 	if err != nil {
// 		http.Redirect(w, r, "/set", http.StatusSeeOther)
// 		return
// 	}
// 	c.MaxAge = -1
// 	http.SetCookie(w, c)
// 	http.Redirect(w, r, "/", http.StatusSeeOther)
// }

// import (
// 	"io"
// 	"log"
// 	"net/http"
// 	"strconv"
// )

// func main() {
// 	http.HandleFunc("/", index)
// 	http.ListenAndServe(":8080", nil)
// }
// func index(w http.ResponseWriter, r *http.Request) {
// 	cookie, err := r.Cookie("countercookies")
// 	if err == http.ErrNoCookie {
// 		cookie = &http.Cookie{
// 			Name:  "countercookies",
// 			Value: "1",
// 			Path:  "/",
// 		}
// 	}
// 	//Burada &http.Cookie{...} ile yeni bir Cookie nesnesi oluşturuyoruz. Ancak bu nesneyi cookie değişkenine atamıyoruz. http.SetCookie() yalnızca HTTP yanıtına Cookie ekliyor. Dolayısıyla cookie değişkeni hâlâ nil.
// 	// 	if err == http.ErrNoCookie {
// 	//     http.SetCookie(w, &http.Cookie{
// 	//         Name:  "countercookies",
// 	//         Value: "1",
// 	//         Path:  "/",
// 	//     })
// 	// }
// 	counter, err := strconv.Atoi(cookie.Value)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	counter++
// 	cookie.Value = strconv.Itoa(counter)

// 	http.SetCookie(w, cookie)
// 	io.WriteString(w, cookie.Value)

// }

// import (
// 	"fmt"
// 	"net/http"
// )

// func main() {
// 	http.HandleFunc("/", setCerez)
// 	http.HandleFunc("/multiple", multipleCookie)
// 	http.HandleFunc("/control", cerezKontrol)
// 	http.HandleFunc("/read", read)
// 	http.HandleFunc("/multiple/read", multipleRead)
// 	http.ListenAndServe(":8080", nil)
// }

// func multipleCookie(w http.ResponseWriter, r *http.Request) {
// 	http.SetCookie(w, &http.Cookie{
// 		Name:  "kullanicibilgisi1",
// 		Value: "bu ozel bilgi cookiesi",
// 		Path:  "/multiple",
// 	})
// 	http.SetCookie(w, &http.Cookie{
// 		Name:  "kullanicibilgisi2",
// 		Value: "bu ozel bilgi cookiesi",
// 		Path:  "/multiple",
// 	})
// 	fmt.Fprintln(w, "Cookie set edildi.")
// }

// func setCerez(w http.ResponseWriter, r *http.Request) {
// 	http.SetCookie(w, &http.Cookie{
// 		Name:  "kullanicibilgisi1",
// 		Value: "cookie degeri",
// 		Path:  "/",
// 	})
// 	fmt.Fprintln(w, "Cookie set edildi.")
// }
// func cerezKontrol(w http.ResponseWriter, r *http.Request) {
// 	c, _ := r.Cookie("kullanicibilgisi1")
// 	if c == nil {
// 		http.Error(w, "Cookie bulunamadı", http.StatusBadRequest)
// 		return
// 	}
// 	if c.Value != "" {
// 		fmt.Fprintln(w, "cookie değeri: ", c.Value)
// 	} else {
// 		fmt.Fprintln(w, "cookie değeri boş")
// 	}
// }
// func read(w http.ResponseWriter, r *http.Request) {
// 	c, err := r.Cookie("kullanicibilgisi1")
// 	if err != nil {
// 		http.Error(w, http.StatusText(400), http.StatusBadRequest)
// 	}
// 	fmt.Fprintln(w, "cookie: ", c)
// }

// func multipleRead(w http.ResponseWriter, r *http.Request) {
// 	c1, err := r.Cookie("kullanicibilgisi1")
// 	if err != nil {
// 		http.Error(w, "Birinci Cookie bulunamadı", http.StatusBadRequest)
// 		return
// 	}

// 	c2, err := r.Cookie("kullanicibilgisi2")
// 	if err != nil {
// 		http.Error(w, "İkinci Cookie bulunamadı", http.StatusBadRequest)
// 		return
// 	}

// 	fmt.Fprintln(w, "cookie1:", c1.Value)
// 	fmt.Fprintln(w, "cookie2:", c2.Value)
// }

// func cookie(w http.ResponseWriter, r *http.Request) {
// 	http.SetCookie(w, &http.Cookie{
// 		Name:  "kullanicibilgisi1",
// 		Value: "bu özel bilgi cookiesi",
// 		Path:  "/cookie",
// 	})
// 	fmt.Fprintln(w, "Cookie set edildi.")
// }

// import (
// 	"database/sql"
// 	"fmt"
// 	"gocode/controllers"
// 	"gocode/driver"
// 	"gocode/models"
// 	"log"
// 	"net/http"
// 	"os"

// 	"github.com/gorilla/mux"
// 	"github.com/subosito/gotenv"
// )

// var db *sql.DB
// var books []models.Book

// func init() {
// 	gotenv.Load() //projenin .env dosyasındaki değişkenleri yükler.
// }
// func main() {
// 	db = driver.ConnectDB()
// 	router := mux.NewRouter() //Router'ın görevi, gelen HTTP isteğinin URL'sine ve HTTP metoduna bakarak hangi handler fonksiyonunun çalışacağını belirlemektir.
// 	controller := controllers.Controller{}

// 	router.HandleFunc("/books", controller.GetBooks(db)).Methods("GET")
// 	router.HandleFunc("/books/{id}", controller.GetBook(db)).Methods("GET")
// 	router.HandleFunc("/books", controller.AddBook(db)).Methods("POST")
// 	router.HandleFunc("/books", controller.UpdateBook(db)).Methods("PUT")
// 	router.HandleFunc("/books/{id}", controller.RemoveBook(db)).Methods("DELETE")

// 	port := os.Getenv("PORT")

// 	if port == "" {
// 		log.Fatal("$PORT must be set")
// 	}
// 	fmt.Println("Server has started on port", port)
// 	log.Fatal(http.ListenAndServe(":"+port, router)) //Bu satır çalıştığında Go HTTP sunucusu gelen istekleri dinlemeye başlar. İstek geldiğinde router, tanımladığın endpoint'lere göre ilgili handler'ı çalıştırır.
// }
// func logFatal(err error) {
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// }

// import (
// 	"encoding/json"
// 	"log"
// 	"net/http"

// 	"github.com/gorilla/mux"
// )

// type Book struct {
// 	ID     string `json:id`
// 	Title  string `json:title`
// 	Author string `json:author`
// 	Year   string `json:year`
// }

// var books []Book

// func main() {
// 	router := mux.NewRouter()

// 	books = append(books,
// 		Book{ID: "1", Title: "C pro", Author: "Dennis Ritchie", Year: "1978"},
// 		Book{ID: "2", Title: "GO pro", Author: "brian kernighan", Year: "2015"},
// 		Book{ID: "3", Title: "C# pro", Author: "anders hejlsberg", Year: "2004"},
// 		Book{ID: "4", Title: "C# pro", Author: "mark lutz", Year: "1996"},
// 	)

// 	router.HandleFunc("/books", getBooks).Methods("GET")
// 	router.HandleFunc("/books/{id}", getBook).Methods("GET")
// 	router.HandleFunc("/books", addBook).Methods("POST")
// 	router.HandleFunc("/books", updateBook).Methods("PUT")
// 	router.HandleFunc("/books/{id}", removeBook).Methods("DELETE")
// 	log.Fatal(http.ListenAndServe(":8080", router))
// }

// func getBooks(w http.ResponseWriter, r *http.Request) {
// 	json.NewEncoder(w).Encode(books)
// }

// func getBook(w http.ResponseWriter, r *http.Request) {
// 	params := mux.Vars(r) //params, URL içindeki değişken parametreleri tutan bir map'tir (anahtar-değer yapısı). mux.Vars(r) fonksiyonu, r HTTP isteğinin URL yolundaki parametreleri alır.
// 	for _, book := range books {
// 		if book.ID == params["id"] {
// 			json.NewEncoder(w).Encode(&book)
// 		}
// 	}
// }

// func addBook(w http.ResponseWriter, r *http.Request) {
// 	var book Book
// 	_ = json.NewDecoder(r.Body).Decode(&book)
// 	books = append(books, book)
// 	json.NewEncoder(w).Encode(books)
// }
// func updateBook(w http.ResponseWriter, r *http.Request) {
// 	var book Book
// 	_ = json.NewDecoder(r.Body).Decode(&book)

// 	for i, item := range books {
// 		if item.ID == book.ID {
// 			books[i] = book
// 		}
// 	}
// 	json.NewEncoder(w).Encode(books)
// }
// func removeBook(w http.ResponseWriter, r *http.Request) {
// 	params := mux.Vars(r)
// 	var book Book

// 	book.ID = params["id"]
// 	for i, item := range books {
// 		if item.ID == book.ID {
// 			books = append(books[:i], books[i+1:]...) // i den öncekler ve i den sonrakileri birleştir.
// 		}
// 	}
// 	json.NewEncoder(w).Encode(books)
// }

// import (
// 	"bufio"
// 	"fmt"
// 	"log"
// 	"net"
// 	"strings"
// )

// // multiplexer
// func main() {
// 	li, err := net.Listen("tcp", ":8080")
// 	if err != nil {
// 		log.Fatal(err.Error())
// 	}
// 	defer li.Close()
// 	for {
// 		conn, err := li.Accept()
// 		if err != nil {
// 			log.Fatal(err.Error())
// 			continue
// 		}
// 		go handle(conn)
// 	}
// }

// func handle(conn net.Conn) {
// 	defer conn.Close()
// 	request(conn)

// }
// func request(conn net.Conn) {
// 	i := 0
// 	scanner := bufio.NewScanner(conn)
// 	for scanner.Scan() {
// 		ln := scanner.Text()
// 		fmt.Println(ln)
// 		if i == 0 {
// 			mux(conn, ln)
// 		} else {
// 			if ln == "" {
// 				break
// 			}
// 		}
// 		i++
// 	}
// }
// func mux(conn net.Conn, ln string) {
// 	method := strings.Fields(ln)[0]
// 	uri := strings.Fields(ln)[1]
// 	fmt.Println("method  ", method)
// 	fmt.Println("method", uri)

// 	if method == "GET" && uri == "/" {
// 		index(conn)
// 	}

// 	if method == "GET" && uri == "/about" {
// 		about(conn)
// 	}
// 	if method == "GET" && uri == "/register" {
// 		register(conn)
// 	}
// 	if method == "POST" && uri == "/register" {
// 		registerPost(conn)
// 	}
// 	if method == "GET" && uri == "/contact" {
// 		contact(conn)
// 	}
// }
// func index(conn net.Conn) {
// 	body := `<!DOCTYPE html><html lang="en><head><meta charset="UTF-8"><title>CO Website!</title></head>
// 	<body>
// 	<strong>INDEX</strong><br>
// 	<a href="/">index</a><br>
// 	<a href="/about">about</a><br>
// 	<a href="/contact">contact</a><br>
// 	<a href="/register">register</a><br>
// 	</body>
// 	</html>`
// 	fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\n")
// 	fmt.Fprintf(conn, "Content-Lenght: %d\r\n", len(body))
// 	fmt.Fprintf(conn, "Content-Type: text/html\r\n")
// 	fmt.Fprintf(conn, "\r\n")
// 	fmt.Fprintf(conn, body)
// }
// func about(conn net.Conn) {
// 	body := `<!DOCTYPE html><html lang="en><head><meta charset="UTF-8"><title>CO Website!</title></head>
// 	<body>
// 	<strong>ABOUT</strong><br>
// 	<a href="/">index</a><br>
// 	<a href="/about">about</a><br>
// 	<a href="/contact">contact</a><br>
// 	<a href="/register">register</a><br>
// 	</body>
// 	</html>`
// 	fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\n")
// 	fmt.Fprintf(conn, "Content-Lenght: %d\r\n", len(body))
// 	fmt.Fprintf(conn, "Content-Type: text/html\r\n")
// 	fmt.Fprintf(conn, "\r\n")
// 	fmt.Fprintf(conn, body)
// }
// func contact(conn net.Conn) {
// 	body := `<!DOCTYPE html><html lang="en><head><meta charset="UTF-8"><title>CO Website!</title></head>
// 	<body>
// 	<strong>CONTACT</strong><br>
// 	<a href="/">index</a><br>
// 	<a href="/about">about</a><br>
// 	<a href="/contactt">contact</a><br>
// 	<a href="/register">register</a><br>
// 	</body>
// 	</html>`
// 	fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\n")
// 	fmt.Fprintf(conn, "Content-Lenght: %d\r\n", len(body))
// 	fmt.Fprintf(conn, "Content-Type: text/html\r\n")
// 	fmt.Fprintf(conn, "\r\n")
// 	fmt.Fprintf(conn, body)
// }
// func register(conn net.Conn) {
// 	body := `<!DOCTYPE html><html lang="en><head><meta charset="UTF-8"><title>CO Website!</title></head>
// 	<body>
// 	<strong>REGISTER</strong><br>
// 	<a href="/">index</a><br>
// 	<a href="/about">about</a><br>
// 	<a href="/contact">contact</a><br>
// 	<a href="/register">register</a><br>
// 	</body>
// 	</html>`
// 	fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\n")
// 	fmt.Fprintf(conn, "Content-Lenght: %d\r\n", len(body))
// 	fmt.Fprintf(conn, "Content-Type: text/html\r\n")
// 	fmt.Fprintf(conn, "\r\n")
// 	fmt.Fprintf(conn, body)
// }
// func registerPost(conn net.Conn) {
// 	body := `<!DOCTYPE html><html lang="en><head><meta charset="UTF-8"><title>CO Website!</title></head>
// 	<body>
// 	<strong>REGISTER POST</strong><br>
// 	<a href="/">index</a><br>
// 	<a href="/about">about</a><br>
// 	<a href="/contact">contact</a><br>
// 	<a href="/register">register</a><br>
// 	</body>
// 	</html>`
// 	fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\n")
// 	fmt.Fprintf(conn, "Content-Lenght: %d\r\n", len(body))
// 	fmt.Fprintf(conn, "Content-Type: text/html\r\n")
// 	fmt.Fprintf(conn, "\r\n")
// 	fmt.Fprintf(conn, body)
// }

// import (
// 	"bufio"
// 	"fmt"
// 	"log"
// 	"net"
// 	"strings"
// )

// TCP- SERVER- HTTP
// func main() {
// 	TCP protokolünü kullanarak 8080 portunu dinlemeye başlar. :8080, tüm yerel ağ arayüzlerinde bu portu dinlemek anlamına gelir.
// 	li, err := net.Listen("tcp", ":8080")
// 	if err != nil {
// 		log.Panic(err)
// 	}
// 	defer li.Close()

// 	for {
// 		conn, err := li.Accept() // Sunucu burada bekler. Bir istemci bağlandığında bağlantıyı kabul eder ve conn üzerinden iletişim kurar.
// 		if err != nil {
// 			log.Panicln(err.Error())
// 			continue
// 		}
// 		go handle(conn)
// 	}
// }

// func handle(conn net.Conn) {
// 	defer conn.Close()
// 	request(conn)
// 	response(conn)
// }

// func request(conn net.Conn) {
// 	i := 0
// 	scanner := bufio.NewScanner(conn)
// 	for scanner.Scan() {
// 		ln := scanner.Text()
// 		fmt.Println(ln)
// 		if i == 0 {
// 			m := strings.Fields(ln)[0]
// 			u := strings.Fields(ln)[1]
// 			fmt.Println("method ->", m)
// 			fmt.Println("data ->", u)
// 		} else {
// 			if ln == "" {
// 				break
// 			}
// 		}
// 		i++
// 	}
// }

// func response(conn net.Conn) {
// 	body := `<!DOCTYPE html><html lang="en><head><meta charset="UTF-8"><title>CO Website!</title></head><body><string>Merhaba gofirst</strong></body>`
// 	fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\n")
// 	fmt.Fprintf(conn, "Content-Lenght: %d\r\n", len(body))
// 	fmt.Fprintf(conn, "Content-Type: text/html\r\n")
// 	fmt.Fprintf(conn, "\r\n")
// 	fmt.Fprintf(conn, body)

// }

// import (
// 	"bufio"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net"
// 	"strings"
// )

// // TCP üzerinden istemcilerden komut alan basit bir bellek içi veritabanı oluşturma
// func main() {
// 	//TCP protokolünü kullanarak 8080 portunu dinlemeye başlar. :8080, tüm yerel ağ arayüzlerinde bu portu dinlemek anlamına gelir.
// 	li, err := net.Listen("tcp", ":8080")
// 	if err != nil {
// 		log.Panic(err)
// 	}
// 	defer li.Close()

// 	for {
// 		conn, err := li.Accept() // Sunucu burada bekler. Bir istemci bağlandığında bağlantıyı kabul eder ve conn üzerinden iletişim kurar.
// 		if err != nil {
// 			log.Panicln(err)
// 			continue
// 		}
// 		go handle(conn)
// 	}
// }

// func handle(conn net.Conn) {
// 	defer conn.Close()
// 	//io.WriteString, belirtilen metni conn üzerinden istemciye gönderir.
// 	io.WriteString(conn, "\n im-memory database\r\n\r\n"+
// 		"use:\r\n"+
// 		"\tSET key value\r\n"+
// 		"\tGET key \r\n"+
// 		"\tDEL key \r\n\r\n"+
// 		"Example: \r\n"+
// 		"\tSET variable value \r\n"+
// 		"\tGET variable \r\n\r\n\r\n")
//     //Programın veri sakladığı temel yapı budur.
// 	data := make(map[string]string)//map[string]string şu anlama gelir: Anahtar (key) bir string.  Değer (value) de bir string.
// 	scanner := bufio.NewScanner(conn)
// 	for scanner.Scan() {
// 		ln := scanner.Text()//Az önce okunan satırı string olarak döndürür.
// 		fs := strings.Fields(ln)//Metni boşluk karakterlerine göre ayırır. her boşluk sonraki indeksin başlangıcı
// 		if len(fs) < 1 {
// 			continue
// 		}
// 		switch fs[0] {
// 		case "GET":
// 			k := fs[1]// örneğin key için name diyelim
// 			v := data[k]//Map'te "name" anahtarına karşılık gelen değeri alır.
// 			fmt.Fprintf(conn, "%s\r\n", v)
// 		case "SET":
// 			if len(fs) != 3 {
// 				fmt.Fprintln(conn, "Unexpected value\r\n")
// 				continue
// 			}
// 			k := fs[1]
// 			v := fs[2]
// 			data[k] = v
// 		case "DEL":
// 			k := fs[1]
// 			delete(data, k)
// 		default:
// 			fmt.Fprintf(conn, "Invalid Command : "+fs[0])
// 		}
// 	}
// }

// scanner := bufio.NewScanner(conn)
// for scanner.Scan() {
// 	// //scanner tarafından okunan mevcut satırı metin (string) olarak verir.
// 	// ln := strings.ToLower(scanner.Text()) // metindeki büyük harfleri küçük harfe dönüştürür.
// 	// bs := []byte(ln)
// 	// r := rot13(bs) // ROT13, İngiliz alfabesindeki harfleri 13 harf ileri kaydıran bir dönüşümdür.
// 	// fmt.Fprintf(conn, "%s - %s \n\n", ln, r)

// }
//}

// // ASCII> 97-122 arası
// func rot13(bs []byte) []byte {
// 	var r13 = make([]byte, len(bs))
// 	for i, v := range bs {
// 		if v <= 189 {
// 			r13[i] = v + 13
// 		} else {
// 			r13[i] = v - 13
// 		}

// 	}
// 	return r13

// }

// import (
// 	//	"bufio"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net"
// 	// "time"
// )

// // stream
// func main() {
// 	li, err := net.Listen("tcp", ":8080")
// 		log.Panic(err)
// 	}
// 	defer li.Close()

// 	for {
// 		conn, err := li.Accept()
// 		if err != nil {
// 			log.Println(err)
// 			continue //hata olsa bile devam et
// 		}
// 		//go handle(conn)
// 		io.WriteString(conn, "\nHello from tcp server\n")
// 		fmt.Fprintf(conn, "go hazır\n")

// 		conn.Close()
// 	}

// }

// func handle(conn net.Conn) { //net.Conn bir class değildir. Go'da bir interface tanımıdır. Ağ bağlantısında ihtiyaç duyulan metotları tanımlar.
// 	err := conn.SetDeadline(time.Now().Add(10 * time.Second))
// 	if err != nil {
// 		log.Fatalln("timeout")
// 	}
// 	scanner := bufio.NewScanner(conn)
// 	for scanner.Scan() {
// 		ln := scanner.Text()
// 		fmt.Println(ln)
// 		fmt.Fprintf(conn, "sen bana dedinki: %s \n", ln)

// 	}
// 	defer conn.Close()
// }

// import (
// 	"encoding/json"
// 	. "gocode/models"
// 	"html/template"
// 	"log"
// 	"net/http"
// 	"os"
// )

// func main() {
// 	http.HandleFunc("/", handler)
// 	http.ListenAndServe(":8080", nil)
// }
// func handler(w http.ResponseWriter, r *http.Request) {
// 	page := Page{ID: 3, Name: "users", Description: "user-list", URI: "/users"}
// 	users := loadUsers()
// 	Interest := loadInterests()
// 	InterestMappings := loadInterestMapping()

// 	var usersResult []User

// 	for _, user := range users {
// 		for _, InterestMapping := range InterestMappings {
// 			if user.ID == InterestMapping.UserID {
// 				for _, Interest := range Interest {
// 					if InterestMapping.InterestID == Interest.ID {
// 						user.Interest = append(user.Interest, Interest)
// 					}
// 				}
// 			}
// 		}
// 		usersResult = append(usersResult, user)
// 	}
// 	viewModel := UserViewModel{Page: page, Users: usersResult}

// 	t, err := template.ParseFiles("templates/page.html")
// 	if err != nil {
// 		log.Println(err)
// 	}
// 	t.Execute(w, viewModel)
// }
// func loadFile(fileName string) (string, error) {
// 	bytes, err := os.ReadFile(fileName)
// 	if err != nil {
// 		return "", err
// 	}
// 	return string(bytes), nil
// }

// func loadUsers() []User {
// 	bytes, _ := os.ReadFile("data/users.json")
// 	var data []User
// 	json.Unmarshal(bytes, &data)
// 	return data
// }

// func loadInterests() []Interest {
// 	bytes, _ := os.ReadFile("data/interests.json")
// 	var data []Interest
// 	json.Unmarshal(bytes, &data)
// 	return data
// }

// func loadInterestMapping() []InterestMapping {
// 	bytes, _ := os.ReadFile("data/userInterestMappings.json")
// 	var data []InterestMapping
// 	json.Unmarshal(bytes, &data)
// 	return data
// }

// /////////////////////
// import (
// 	"fmt"

// 	"github.com/jinzhu/gorm"
// 	_ "github.com/lib/pq"
// 	//Driver paketini doğrudan bir değişken veya fonksiyon aracılığıyla kullanmayacağız. Ancak paketin başlatılmasını istiyoruz. Paket başlatılırken driver, "mysql" adıyla database/sql sistemine kaydolur.
// )

// func main() {
// 	db, err := gorm.Open("postgres", "host=127.0.0.1 port=5430 user=postgres password=mizgin.12 dbname=postgres sslmode=disable")
// 	if err != nil {
// 		panic(err.Error())
// 	}
// 	defer db.Close()

// 	//app
// 	db.DropTable(&User{})
// 	db.CreateTable(&User{})
// 	//reflection
// 	for _, f := range db.NewScope(&User{}).Fields() {
// 		fmt.Println(f.Name)
// 	}
// 	db.CreateTable(&Calender{})
// 	fmt.Println("islem tamam.")

// 	db.Model(&User{}).AddIndex("idx_first_name", "first_name")

// 	calender := Calender{
// 		Name: "Kişisel Takvim",
// 	}
// 	db.Save(&calender)

// 	fmt.Println("islem tmm.")
// }

// type Calender struct {
// 	gorm.Model
// 	Name string
// }

// type User struct {
// 	gorm.Model
// 	UserName   string
// 	FirstName  string
// 	LastName   string
// 	Calender   Calender
// 	CalenderID uint // Bu kullanıcı hangi takvime bağlı? sorusunun cevabıdır. Değeri 2 ise bu kullanıcı calenders tablosundaki id = 2 olan kayda bağlıdır.
// }

// user := User{
// 	UserName:  "ayabozan",
// 	FirstName: "aya ",
// 	LastName:  "bozan",
// }
// db.Create(&user)
// save user list
// for _, user := range users {
// 	db.Create(&user)

// }
// u := User{}
// db.First(&u)
// fmt.Println(u)

// x := User{}
// db.Last(&x)
// fmt.Println(x)

// u := User{UserName: "ayabozan"}
// db.Where(&u).First(&u)
// // SELECT * FROM users WHERE UserName= "ayabozan";
// //SELECT * FROM users WHERE username = 'ahmet' OR username LIKE '%ahmet%';
// u.LastName = "bgd"
// db.Save(&u)

// user := User{}
// db.Where(&user).First(&user)
// fmt.Println(user)

// db.Where(&User{UserName: "ma"}).Delete(&User{})
// db.Model(&User{}).Where("id = ?", 1).Update("is_active", false)
// u := User{}
// db.First(&u)
// fmt.Println(u)
// //////////////////////////

// type User struct {
// 	ID        uint
// 	UserID    int    `gorm:"primary_key"`
// 	UserName  string `sql:"type:VARCHAR(15); not null"`
// 	FirstName string `sql:"size:100; not null" gorm:"column:FirstName"`
// 	LastName  string `sql:"unique;unique_index;not null;DEFAULT:'Unknown'" gorm:"column:LastName"`
// 	IsActive  bool   `gorm:"default:true"`
// 	Count     int    `gorm:"AUTO_INCREMENT"`
// 	TempField bool   `sql:"-"` //ignore a field
// }

// func (u User) TableName() string {
// 	return "Userlar"
// }

// var users []User = []User{
// 	{UserName: "ma", FirstName: "ad", LastName: "lellison"},
// 	{UserName: "madf", FirstName: "adas", LastName: "leldfclison"},
// 	{UserName: "aqaa", FirstName: "asdwd", LastName: "lellsawison"},
// }

// 	db := conn()
// 	defer db.Close()
// 	select_all_rows(db)
// 	insert_row(db)
// 	DeleteCity(db, 6)
// }

// func conn() *sql.DB {
// 	db, err := sql.Open("mysql", "root:mizgin.12@tcp(localhost:3306)/employes_data")
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	return db

// }
// func check_version() {

// }

// func DeleteCity(db *sql.DB, id int) error {
// 	result, err := db.Exec(
// 		"DELETE FROM cities WHERE id = ?",
// 		id,
// 	)
// 	if err != nil {
// 		return err
// 	}

// 	affected, err := result.RowsAffected()
// 	if err != nil {
// 		return err
// 	}

// 	fmt.Println("Silinen kayıt sayısı:", affected)
// 	return nil
// }

// func deletecity(db *sql.DB) error {
// 	ids := []int{2, 3, 5}

// 	if len(ids) == 0 {
// 		return nil
// 	}

// 	placeholders := strings.TrimRight( //strings.TrimRight(), metnin sağ tarafındaki belirtilen karakterleri kaldırır.
// 		strings.Repeat("?,", len(ids)), //strings.Repeat verdiğin metni belirttiğin sayıda tekrarlar.
// 		",",
// 	)

// 	query := "DELETE FROM cities WHERE id IN (" +
// 		placeholders + ")"

// 	args := make([]any, len(ids)) //[]any: Farklı türlerde değerler tutabilen bir slice türüdür
// 	for i, id := range ids {
// 		args[i] = id
// 	}

// 	result, err := db.Exec(query, args...) //Buradaki args..., slice'ın elemanlarını fonksiyona ayrı argümanlar olarak aktarır.
// 	if err != nil {
// 		return err
// 	}

// 	affected, err := result.RowsAffected()
// 	if err != nil {
// 		return err
// 	}

// 	fmt.Println("Silinen kayıt sayısı:", affected)

// 	return nil
// }

// func insert_row(db *sql.DB) {
// 	result, err := db.Exec(
// 		"INSERT INTO employes (name, age) VALUES (?, ?)",
// 		"Zeynep", 26,
// 	)
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	rowsAffected, err := result.RowsAffected()
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}

// 	fmt.Println("Eklenen satır sayısı:", rowsAffected)

// }

// func select_all_rows(db *sql.DB) {
// 	rows, err := db.Query("SELECT * FROM employes")
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	defer rows.Close()

// 	for rows.Next() {
// 		// 	var name, age string

// 		// 	err := rows.Scan(&name, &age)
// 		// 	if err != nil {
// 		// 		fmt.Println(err)
// 		// 		return
// 		// 	}

// 		// 	fmt.Println(name, age)
// 		// }
// 		var city models.City

// 		err := rows.Scan(&city.Name, &city.Age)
// 		if err != nil {
// 			fmt.Println(err)
// 			return
// 		}

// 		fmt.Printf("%s %v\n", city.Name, city.Age)
// 	}

// 	if err := rows.Err(); err != nil {
// 		fmt.Println(err)
// 	}
// }

// import (
// 	"database/sql"
// 	"fmt"

// 		"time"

// 	_ "github.com/go-sql-driver/mysql"
// )

// 	fmt.Println(sql.Drivers())
// 	db.SetConnMaxLifetime(time.Minute * 3)//connectionın ne kadar ayakta kalacağının süresini belirleme
// 	db.SetMaxOpenConns(10)//açabileceğim max connection sayısını belirleriz
// 	// db yazılımcıdan açtığı connectionu kapatmasını ister çünkü belirli bir sayıda olan connectionların bir kısmı sürekli açık kalıyor.
// 	db.SetMaxIdleConns(10)//o connectşonu kullanan herhangi bir sorgu yoksa o connection o an idle durumuna düşer

// import (
// 	"fmt"
// 	"gocode/models"

// 	//	"io"
// 	"os"

// 	"go.yaml.in/yaml/v3"
// )

// func main() {

// 	fileName := "config.yaml"
// 	source, err := os.ReadFile(fileName)
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	//fmt.Println(string(source))

// 	var config models.Config
// 	yaml.Unmarshal(source, &config) //&config: config değişkeninin bellekteki adresi. Fonksiyon, verileri bu değişkene yazabilsin diye adresini gönderiyoruz.
// 	//yaml.Unmarshal(): Veriyi ayrıştırıp uygun alanlara yerleştirir.
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	//fmt.Println(config)

// 	for _, v := range config.Settings {//_ indeks numarasını verir.
// 		fmt.Println(v)
// 	}

// }

// import (
// 	"fmt"
// 	"strings"
// 	"encoding/yaml"

// 	"go.yaml.in/yaml/v3"
// )

// func main() {
// 	x := Person("ali","vw", 12)
// 	y, err := yaml.Marshal(x)
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	fmt.Println(string(y))
// }

// type Person struct {
// 	FirstName string `json:"first_name" yaml:"first_name"`
// 	LastName  string `json:"last_name" yaml:"last_name"`
// 	Age       int    `json:"age" yaml:"age"`
// }

// import (
// 	"encoding/json"
// 	"fmt"
// 	"os" //Dosya oluşturma, dosya kapatma ve programı sonlandırma gibi işletim sistemi işlemlerini gerçekleştirir.
// )

// func main() {
// 	person := Person{
// 		ID:        7,
// 		FirstName: "Cihan",
// 		LastName:  "Özhan",
// 		UserName:  "cihanozhan",
// 		Gender:    "Erkek",
// 		Name:      Name{Family: "xyz", Personal: "Cihan"},
// 		Email: []Email{
// 			{ID: 1, Kind: "work", Address: "cihan@deepLab.co"},
// 			{ID: 2, Kind: "home", Address: "cihan.ozhan@hotmail.com"},
// 		},
// 		Interest: []Interest{
// 			{ID: 1, Name: "C#"},
// 			{ID: 2, Name: "Go"},
// 			{ID: 3, Name: "Python"},
// 			{ID: 4, Name: "SQL Server"},
// 			{ID: 5, Name: "PostgreSQL"},
// 		},
// 	}

// 	// Reading Operations
// 	WriteMessage("Reading Operation Started.")

// 	WriteMessage("Personal Fullname")
// 	WriteStarLine()
// 	res := GetPerson(&person)
// 	WriteMessage(res)
// 	WriteStarLine()

// 	WriteMessage("\n")

// 	WriteMessage("Personal Email with Index")
// 	WriteStarLine()
// 	resEmail := GetPersonEmailAddress(&person, 0)
// 	WriteMessage(resEmail)
// 	WriteStarLine()

// 	WriteMessage("\n")

// 	WriteMessage("Personal Email Object with Index")
// 	WriteStarLine()
// 	resEmail2 := GetPersonEmail(&person, 0)
// 	fmt.Println(resEmail2)
// 	WriteStarLine()

// 	WriteMessage("Reading Operation Ended.")
// 	WriteMessage("\n")

// 	// Writing Operations
// 	WriteMessage("Writing Operation Started.")
// 	SaveJSON("person.json", person)
// 	WriteMessage("Writing operation ended.")
// }

// // Struct Nesnelerimiz (Modeller)
// type Person struct {
// 	ID        int
// 	FirstName string
// 	LastName  string
// 	UserName  string
// 	Gender    string
// 	Name      Name
// 	Email     []Email
// 	Interest  []Interest
// }

// type Name struct {
// 	Family   string
// 	Personal string
// }

// type Email struct {
// 	ID      int
// 	Kind    string
// 	Address string
// }

// type Interest struct {
// 	ID   int
// 	Name string
// }

// // Function ve Method'lar
// func GetPerson(p *Person) string {
// 	return p.FirstName + " " + p.LastName
// }

// func GetPersonEmailAddress(p *Person, ind int) string {
// 	return p.Email[ind].Address
// }

// func GetPersonEmail(p *Person, ind int) Email {
// 	return p.Email[ind]
// }

// func WriteMessage(msg string) {
// 	fmt.Println(msg)
// }

// func WriteStarLine() {
// 	fmt.Println("*****************")
// }

// func SaveJSON(fileName string, key interface{}) { //key interface{}: Farklı türlerde değerleri kabul edebilen parametre.
// 	outfile, err := os.Create(fileName)
// 	checkError(err)

// 	encoder := json.NewEncoder(outfile) //
// 	err = encoder.Encode(key)           //encoder, Bir veriyi, bir formattan başka bir formata dönüştüren araç
// 	checkError(err)

// 	outfile.Close()
// }

// func checkError(err error) {
// 	if err != nil {
// 		fmt.Println("Fatal Error : ", err.Error())
// 		os.Exit(1)
// 	}
// }

// import (
// 	"encoding/json"
// 	"encoding/xml"
// 	"fmt"
// 	"io"
// 	"os"
// )

// func main() {
// 	xmlFile, err := os.Open("Employees.xml")
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	defer xmlFile.Close()
// 	xmlData, _ := io.ReadAll(xmlFile)

// 	//marshalling Bir nesneyi / veri yapısını, saklanabilir veya ağ üzerinden gönderilebilir bir formata dönüştürmek. Örnek formatlar:JSON, XML
// 	var c Company
// 	xml.Unmarshal(xmlData, &c)

// 	fmt.Println(c.Persons)

// 	// var person JsonPerson
// 	// var person []JsonPerson

// 	// for _, value := range c.Persons {
// 	// 	person.ID = value.ID
// 	// 	person.FirstName = value.FirstName
// 	// 	person.LastName = value.LastName
// 	// 	person.UserName = value.UserName

// 	// 	person = append(persons, person)
// 	// }

// 	jsonData, err := json.Marshal(c)
// 	fmt.Println(string(jsonData))
// }

// // Tek bir kullanıcıyı temsil eden yapı
// type Person struct {
// 	XMLName   xml.Name `xml:"person" json: "_"` //Buna struct tag denir. Go'nun encoding/xml paketi, struct alanıyla XML'deki eleman arasında eşleştirme yaparken bu etiketten yararlanır.
// 	ID        int      `xml:"id" json:"id"`
// 	FirstName string   `xml:"firstname" json:"firstname"` //FirstName dışarıya açıktır. encoding/xml gibi standart kütüphane paketlerinin struct alanlarına erişebilmesi için alanların dışarıya açık olması gerekir. Bu nedenle XML'den veri aktarırken alanları genellikle büyük harfle başlatırız.
// 	LastName  string   `xml:"lastname" json:"lastname"`
// 	UserName  string   `xml:"username" json:"username"`
// }

// // XML'deki kök <company> etiketini temsil eden yapı
// type Company struct {
// 	XMLName xml.Name `xml:"company"`
// 	Persons []Person `xml:"person"` // // Birden fazla <person> etiketini slice olarak alır
// }

// func (p Person) String() string {
// 	return fmt.Sprintf("\t ID: %d -firstname: %s -username: %s",
// 		p.ID, p.FirstName, p.UserName)
// }

// import (
// 	"encoding/csv"
// 	"fmt"
// 	"log"

// 	//	"os/user"
// 	//	"encoding/json"
// 	//	"fmt"
// 	"os"
// )

// func main() {
// 	records, err := ReadData("data.csv")
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	for _, record := range records {
// 		user := User{
// 			FirstName: record[0],
// 			LastName:  record[1],
// 			job:       record[2],
// 		}
// 		fmt.Printf("%s %s is a %s\n", user.FirstName, user.LastName, user.job)
// 	}

// }

// type User struct {
// 	FirstName string
// 	LastName  string
// 	job       string
// }

// func ReadData(fileName string) ([][]string, error) {
// 	f, err := os.Open(fileName)
// 	if err != nil {
// 		return [][]string{}, err //[][]string → tip: string slice'larından oluşan slice (iki boyutlu), {} → bu tipte boş bir slice oluşturur.
// 	}
// 	defer f.Close()

// 	r := csv.NewReader(f)

// 	// if _,err := r.Read(); err !=nil{
// 	// 	return [][]string{}, err
// 	// }

// 	records, err := r.ReadAll()
// 	if _, err := r.ReadAll(); err != nil {
// 		return [][]string{}, err
// 	}
// 	return records, nil
// }

// type Employee struct {
// 	FirstName string
// 	LastName  string
// 	Age       int
// }

// func main() {
// 	csvFile, err := os.Open("./data.csv")
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	defer csvFile.Close()
// 	reader := csv.NewReader(csvFile)

// 	csvData, err := reader.ReadAll()
// 	if err != nil {
// 		fmt.Println(err)
// 		os.Exit(1)
// 	}

// 	var emp Employee
// 	var employees []Employee

// 	for _, each := range csvData {
// 		emp.FirstName = each[0]
// 		emp.LastName = each[1]
// 		emp.Age, _ = strconv.Atoi(each[2]) //emp.Age, _ = strconv.Atoi(strings.TrimSpace(each[2]))
// 		employees = append(employees, emp)
// 	}

// 	jsonData, err := json.Marshal(employees) //Go'daki veriyi JSON biçiminde temsil eden byte dizisine dönüştürür.
// 	if err != nil {
// 		fmt.Println(err)
// 		os.Exit(1)
// 	}

// 	//Bu örnekte dosyayı kapatmak için ayrıca Close() çağırmıyoruz çünkü os.WriteFile() yazma işlemini kendi içinde tamamlayıp dosyayı kapatır.
// 	err = os.WriteFile("employee.json", jsonData, 0644) //Buradaki 0644, dosyanın izinlerini belirten bir değerdir. os.WriteFile, dosya yoksa oluşturur; dosya varsa içeriğini yeniden yazar.
// 	if err != nil {
// 		fmt.Println(err)
// 		os.Exit(1)
// 	}

// 	fmt.Println(string(jsonData))
// }

// Dosyaları bir bütün olarak okumak yerine satır satır okuma
// file, err := os.Open("employees.csv")
// if err != nil {
//     log.Fatal(err)
// }
// defer file.Close()
// reader := csv.NewReader(file)
// for {
//     record, err := reader.Read()
//     if err == io.EOF {
//         break
//     }
//     if err != nil {
//         log.Fatal(err)
//     }
//     // Bu satırı işle.
//     fmt.Println(record) }

// "encoding/csv"
// "log"
// "os"
// 	f, err := os.Open("scrap.csv")
// 	checkError(err)

// 	r := csv.NewReader(f)
// 	r.Read()

// 	records, err := r.ReadAll()
// 	checkError(err)

// 	for _, row := range records {
// 		printRow(row)
// 	}
// }

// func printRow(row []string) {
// 	log.Printf("len (row) %d\n", len(row))
// 	for i, col := range row {
// 		log.Printf("[%d]: %s\n", i, col)
// 	}

// }

// func checkError(err error) {
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// file, err := os.Create("demo.txt")
// if err != nil {
// 	log.Fatal(err) //Bir hata varsa hatayı loglar ve programı sonlandırır.
// }

// defer file.Close() //içinde bulunduğu fonksiyon tamamlanırken dosyanın kapatılmasını sağlar. Bunu bir dosyayı açtıktan sonra kapatma işini unutmamak gibi düşünebilirsin.

// err := os.Truncate("demo.txt", 100)
// if err != nil{
// 	log.Fatal(err)
// }

// info, err := os.Stat("demo.txt")
// if err != nil {
// 	log.Fatal(err)
// }

// fmt.Println("Name: ", info.Name())
// fmt.Println("Size", info.Size())
// fmt.Println("Mode:", info.Mode())
// fmt.Println("Modified:", info.ModTime())
// fmt.Println("Is directory:", info.IsDir())

// 	file, err := os.Create("demo.txt")
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer file.Close()

// import (
// 	"gocode/models"
// 	"time"
// )

// func main() {
// 	Developer := models.Developer{
// 		Employyee: models.Employyee{
// 			FirstName: "Ayşe",
// 			LastName:  "Demir",
// 			Dob:       time.Date(2000, time.August, 15, 0, 0, 0, 0, time.UTC),
// 			JobTitle:  "Developer",
// 			Location:  "İstanbul",
// 		},
// 		Skills: []string{
// 			"Go",
// 			"Python",
// 			"Docker",
// 		},
// 	}

// 	sevval := models.Developer{
// 		Employyee: models.Employyee{
// 			FirstName: "sevval",
// 			LastName:  "mir",
// 			Dob:       time.Date(2000, time.August, 15, 0, 0, 0, 0, time.UTC),
// 			JobTitle:  "Go Developer",
// 			Location:  "İzmir",
// 		},
// 		Skills: []string{
// 			"Go",
// 			"Python",
// 			"Docker",
// 		},
// 	}

// 	mslogic := models.Manager{
// 		Employyee: models.Employyee{
// 			FirstName: "baya",
// 			LastName:  "er",
// 			Dob:       time.Date(2000, time.August, 15, 0, 0, 0, 0, time.UTC),
// 			JobTitle:  "menager",
// 			Location:  "nsu",
// 		},
// 		Projects:  []string{"face", "edevler"},
// 		Locations: []string{"mus", "yozsga"},
// 	}

// 	team := models.Team{
// 		Name:        "Go",
// 		Description: "Engineering",
// 		TeamMembers: []models.TeamMember{
// 			Developer,
// 			sevval,
// 			mslogic,
// 		},
// 	}

// 	team.PrintDetails()
// }

// p := Person{
// 	FirstName: "ali",
// 	LastName:  "as",
// 	Dob:       time.Date(2000, time.February, 20, 0, 0, 0, 0, time.UTC),
// 	Email:     "sevvalbugda@gmail.com",
// 	Location:  "istanbul",
// }
// fmt.Println(p.PrintName())
// p.PrintDetails()
// type Person struct {
// 	FirstName, LastName string
// 	Dob                 time.Time
// 	Email, Location     string
// }

// func (p Person) PrintName() string {
// 	return p.FirstName + " " + p.LastName
// }

// func (p Person) PrintDetails() {
// 	fmt.Printf("Date of Birth: %s, Email: %s\n, Location: %s\n", p.Dob.String(), p.Email, p.Location)
// }

// x :=new(Account)
// x.AvailableFunds()
// x.ProcessPaymet(20)

// y := new(CreditAccount)
// y.ID = 1

// 	x := &CreditAccount{}
// 	x.AvailableFunds()
// }

// type Account struct{
// 	ID int
// }

// func (a * Account ) AvailableFunds() float32 {
// 	fmt.Println("listining")
// 	return 0
// }

// func (a *Account) ProcessPaymet(amount float32) bool{
// 	fmt.Println("listining")
// 	return true
// }

// type CreditAccount struct{
// 	ID int}

// import "fmt"

// type Car struct {
// 	Brand string
// 	Model string
// 	Speed int
// }
// type Ferrari struct {
// 	Car
// 	SpecialProduction bool
// }

// type Mercedes struct {
// 	Car
// }
// type CarFace interface {
// 	Information() string
// 	Run() bool
// 	Stop() bool
// }

// func (f *Ferrari) Information() string {
// 	info := f.Car.Information()

// 	if f.SpecialProduction {
// 		info += " (Special Production)"
// 	}

// 	return info
// }
// func ExecuteCar(c CarFace) {
// 	fmt.Println(c.Information())
// 	fmt.Println("Çalıştı:", c.Run())
// 	fmt.Println("Durduruldu:", c.Stop())
// }

// func (c *Car) Run() bool {
// 	c.Speed = 100
// 	return true
// }

// func (c *Car) Stop() bool {
// 	c.Speed = 0
// 	return true
// }

// func (c *Car) Information() string {
// 	return c.Brand + " " + c.Model
// }
// func main() {
// 	e := Car{"ferrari", "i20", 0}
// 	fmt.Println(e)
// 	fmt.Println(e.Run())
// 	fmt.Println(e.Speed)
// 	ferrari := &Ferrari{
// 		Car: Car{
// 			Brand: "Ferrari",
// 			Model: "296 GTB",
// 		},
// 		SpecialProduction: true,
// 	}

// 	mercedes := &Mercedes{
// 		Car: Car{
// 			Brand: "Mercedes",
// 			Model: "AMG GT",
// 		},
// 	}

// 	ExecuteCar(ferrari)
// 	ExecuteCar(mercedes)
// }

// type Car struct {
// 	Brand string
// 	Model string
// 	Color string
// 	Price float64
// 	Speed int
// }

// type Ferrari struct {
// 	Car Car
// }

// type Ferrari1 struct {
// 	Car
// 	SpecialProduction bool //Type embedding kullanmak
// }

// func main() {
// 	f := Ferrari{
// 		Car: Car{
// 			Brand: "Ferrari",
// 			Model: "296 GTB",
// 			Color: "Red",
// 			Price: 300000,
// 			Speed: 0,
// 		},
// 	}
// 	fe := Ferrari1{
// 		Car: Car{
// 			Brand: "Frrari",
// 			Model: "296 GTB",
// 			Color: "Red",
// 			Price: 300000,
// 			Speed: 0,
// 		},
// 		SpecialProduction: true,
// 	}
// 	fmt.Println(f.Car.Brand)
// 	fmt.Println(fe.Brand)
// }

// import (
// 	"fmt"
// 	"gocode/utils"
// )

// func main() {
// 	number := utils.RandomNumber()
// 	fmt.Println(number)
// }

// import "fmt"

// type User struct {
// 	ID        int
// 	FirstName string
// 	LastName  string
// 	Username  string
// 	Payment   *Payment
// }

// type Payment struct {
// 	ID       int
// 	Salary   float64
// 	Bonus    float64
// 	Currency string
// }

// func NewPayment(salary, bonus float64) *Payment {
// 	return &Payment{
// 		Salary: salary,
// 		Bonus:  bonus,
// 	}
// }
// func NewUser(firstName string, salary, bonus float64) *User {
// 	return &User{
// 		FirstName: firstName,
// 		Payment:   NewPayment(salary, bonus),
// 	}
// }
// func (u *User) GetPayment() float64 {
// 	if u.Payment == nil {
// 		return 0
// 	}

// 	return u.Payment.Salary + u.Payment.Bonus
// }

// func main() {
// 	user := NewUser("Ali", 500, 25)

// 	fmt.Println(user.FirstName)
// 	fmt.Println(user.Payment.Salary)
// 	fmt.Println(user.Payment.Bonus)
// 	fmt.Println(user.GetPayment())
// }

// type User struct {
// 	ID        int
// 	FirstName string
// 	LastName  string
// 	Username  string
// 	Payments  []Payment
// }

// type Payment struct {
// 	ID       int
// 	Salary   float64
// 	Bonus    float64
// 	Currency string
// }
// func main() {
// 	user := User{
// 		ID:        1,
// 		FirstName: "Ali",
// 		LastName:  "Veli",
// 		Username:  "aliveli",
// 		Payments: []Payment{ //Burada ikinci bir Payment değişkeni oluşturup sonra user içine atamak zorunda değiliz. İç içe yazdığımız Payment: Payment{...} ifadesi, ödeme değerini doğrudan oluşturup User alanına yerleştirir.
// 			{ID: 10,
// 				Salary:   500.80,
// 				Bonus:    25.05,
// 				Currency: "TRY"},
// 		},
// 	}
// 	fmt.Println(user.FirstName)
// 	fmt.Println(user.Payments[0].Salary) //user değişkenine git. İçindeki Payment alanına eriş. Bu alanın içindeki Salary değerini al.
// 	fmt.Println(user.Payments[0].Bonus)
// 	for _, payment := range user.Payments {
// 		fmt.Println(payment.ID, payment.Salary)
// 	}

// }

// func (u *User) SetName(name string) { // u Userda metot user'ın kopyası üzerinde çalışır. Kod hatasız derlenir ama çıktı değişmez:
// 	u.FirstName = name
// }

// func SetFirstName(u *User, name string) {
// 	u.FirstName = name
// }

// func main() {
// 	user := User{
// 		FirstName: "ali",
// 		LastName:  "veli",
// 	}

// 	fmt.Println(user)
// 	user.SetName("mehmet")
// 	fmt.Println(user)

// 	SetFirstName(&user, "ahmet")
// 	fmt.Println(user.FirstName)
// }

// import "fmt"

// type Human struct {
// 	FirstName string
// 	LastName  string
// 	Age       int
// }

// func newHuman(firstName, lastName string, age int) (*Human, error) {
// 	if firstName == "" {
// 		return nil, fmt.Errorf("isim boş olamaz")
// 	}
// 	return &Human{
// 		FirstName: firstName,
// 		LastName:  lastName,
// 		Age:       age,
// 	}, nil
// }

// func GetFullName(h *Human) string {
// 	return h.FirstName + " " + h.LastName
// }

// func (h *Human) FullName() string {
// 	return h.FirstName + " " + h.LastName
// }

// func main() {
// 	p1 := Human{
// 		FirstName: "sevval",
// 		LastName:  "bugda",
// 		Age:       24,
// 	}
// 	fmt.Println(p1)
// 	p1.Age++
// 	fmt.Println(p1.Age)

// 	p2 := Human{

// 		FirstName: "ali",
// 		LastName:  "sam",
// 		Age:       12,
// 	}

// 	fmt.Println(p2)
// 	fmt.Println(p2.FirstName)

// 	// human := new(Human)//new(Human), Human türü için bellekte yer ayırır, alanlarını sıfır değerleriyle başlatır ve *Human türünde bir pointer döndürür.
// 	// human.FirstName = "ayse"
// 	// human.LastName = "sdf"
// 	// human.Age = 19

// 	// human := &Human{
// 	// 	FirstName: "Ayşe",
// 	// 	LastName:  "Demir",
// 	// 	Age:       22,
// 	// }
// 	// fmt.Println(*human) //&human pointer değerini verir

// 	human, err := newHuman("Ayşe", "Demir", 56)
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	fmt.Println(human.FirstName)
// 	fmt.Println(human.LastName)
// 	fmt.Println(human.Age)

// 	human2, err := newHuman("jh", "ir", 12)
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	fmt.Println(human2.FirstName)
// 	fmt.Println(human2.LastName)
// 	fmt.Println(human2.Age)

// 	human3, err := newHuman("Ayşe", "Demir", 67)
// 	fmt.Println(GetFullName(human3))

// 	human4, err := newHuman("sevval", "bugda", 23)
// 	fmt.Println(human4.FullName())

// 	human5, err := newHuman("asdf", "ddf", 12)
// 	fmt.Println(game(human5))

// 	human6, err := newHuman("we", "rt", 12)
// 	human8, err := newHuman("totoro", "punya", 2)
// 	fmt.Println(human6.TamName())
// 	fmt.Println(human8.TamName())

// }

// func game(g *Human) string {
// 	return g.FirstName + " " + g.LastName
// }

// func (a *Human) TamName() string {
// 	return a.FirstName + " " + a.LastName
// }
