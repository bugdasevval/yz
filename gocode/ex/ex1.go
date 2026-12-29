package main

import (
	"fmt"
)

var X = 44 // tıpkı methodlarda olduğu gibi değişkenlerde büyük harf ile başlarsa public olur ve diğer paketlerden erişilebilir.

func main2() {
	var xx int = 55 //iki aynı değişken varsa scope ve globalde, scope olan değişken kullanılır.
	foo()
	fmt.Println(xx)
	fmt.Println(X)

	Simple()
	fmt.Println(message)
}
func foo() {
	fmt.Println(X) // fonksiyonun çalışması için main içinde çağrılması gerekir.
} // her parantez açılışı size scope (alan) verir.

// import "fmt"
// var isConnected bool = false
// defer sayesinde o scoptaki son sotura kadar çalışıldıktan sonra en son başında defer olan satır çalışır.
// func main() {
// 	fmt.Printf("connection open: %v\n", isConnected)
// 	databaseProcessing()
// 	fmt.Println("2. İşlem")
// }
// func databaseProcessing() {
// 	connect()
// 	fmt.Println("deferring disconnect")
// }
// func connect() {
// 	isConnected = true
// 	fmt.Println("connected to database")
// }
// func disconnect() {
// 	isConnected = false
// 	fmt.Println("database not connect")
// }

// import (
// 	"fmt"
// 	"net/http"
// )

// func main() {
// 	handler := http.HandlerFunc(writeResponse) //http.HandlerFunc, uygun imzaya sahip bir fonksiyonu http.Handler arayüzünün gerektirdiği ServeHTTP metodunu sağlayan bir handler'a dönüştürür.
// 	//Yani writeResponse fonksiyonunu HTTP isteklerini işleyebilen bir nesne gibi kullanabiliriz.
// 	http.Handle("/", addHeader(newStatusCode(handler))) //newStatusCode ile HTTP durum kodunu ayarlayan bir katman ekle.addHeader ile HTTP yanıtına header ekleyen bir katman daha ekle.Oluşan handler'ı / yolu için kaydet.
// 	http.Handle("/onlyX", addHeader(handler))
// 	http.Handle("/onlyY", newStatusCode(handler))
// 	http.Handle("/admin", adminCheck(handler))
// 	http.ListenAndServe(":1234", nil)
// }
// func adminCheck(h http.Handler) http.HandlerFunc {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		if r.Header.Get("user") != "admin" { //Burada r, istemciden gelen HTTP isteğidir.
// 			http.Error(w, "not authorized", 401)
// 			return
// 		}
// 		fmt.Println(w, "admin page")
// 		h.ServeHTTP(w, r) //h üzerinden hello go yazılır.
// 	})
// }

// func newStatusCode(h http.Handler) http.HandlerFunc {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		w.WriteHeader(http.StatusTeapot) // İçine handler'ı alır. Geriye yeni bir fonksiyon döndürür. Bu yeni fonksiyon, çalıştığında önce HTTP durum kodunu (örneğin 200 OK) ayarlar, sonra içindeki handler'ı çalıştırır. Diyelim ki buna statusHandler dedik.
// 		h.ServeHTTP(w, r)

// 	})
// }

// func addHeader(h http.Handler) http.HandlerFunc {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		w.Header().Add("FOO", "BAR")
// 		h.ServeHTTP(w, r)
// 	})
// }

// // r *http.Request: İstemciden gelen HTTP isteğini temsil eder.
// func writeResponse(w http.ResponseWriter, r *http.Request) { //w http.ResponseWriter: İstemciye HTTP yanıtı yazmamızı sağlar.
// 	fmt.Fprintln(w, "hello go")
//}

// func adminCheck(next http.HandlerFunc) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		if r.URL.Query().Get("user") != "admin" {
// 			w.WriteHeader(http.StatusUnauthorized) // 401
// 			fmt.Fprintln(w, "yetkisiz")
// 			return
// 		}
// 		next(w, r)
// 	}
// }

// func adminHandler(w http.ResponseWriter, r *http.Request) {
// 	fmt.Fprintln(w, "admin sayfası")
// }

// func main() {
// 	http.HandleFunc("/admin", adminCheck(adminHandler))
// 	http.ListenAndServe(":8080", nil)
// }

//Closure: durumu hatırlayan fonksiyon
// import "fmt"
// func incrementCounter() func() int { //  func() int bu anonim fonksiyon, anonim fonksiyon dönen bir fonksiyonumuz var.
// 	initializedNumber := 0
// 	return func() int {
// 		initializedNumber++
// 		return initializedNumber
// 	}
// }
// func main() {
// 	n1 := incrementCounter()
// 	fmt.Println("n1 increment counter", n1()) // fmt.Println(incrementCounter()) sayı değil adres basar, çünkü dönen şey bir fonksiyon. Çağırmak için n1() gerekir.
// 	fmt.Println("n1 increment counter", n1())

// 	n2 := incrementCounter()
// 	fmt.Println("n2 increment counter", n2())
// 	fmt.Println("n2 increment counter", n2())
// }

// func main() {
// 	a, b := 5, 8
// 	//isimsiz fonksiyon (anonymous function)
// 	fn := func(sum int) (int, int) {
// 		x := sum * a / b
// 		y := sum - x
// 		return x, y
// 	}

// 	splitValues(fn)
// }

// func splitValues(f func(sum int) (int, int)) {
// 	x, y := f(40)
// 	fmt.Println(x, y)
// }

//Named result
// import "fmt"
// func split(sum int) (x, y int) {
// 	x = sum * 4 / 9 // := değil =, çünkü x zaten tanımlı
// 	y = sum - x
// 	return // x ve y'nin o anki değerlerini döndürür
// }
// func main() {
// 	sum := 9
// 	fmt.Println(split(sum))
// 	top := 7
// 	fmt.Println(de(top))
// }
// func de(top int) (x int, y int) {
// 	x = top * 3 / 5
// 	y = x + 4
// 	return x, y
// }

// func add(terms ...int) (int, int) {
// 	result := 0
// 	for _, n := range terms {
// 		result += n
// 	}
// 	return len(terms), result // kaç parametre geldi, toplamları
// }
// func main() {
// 	count, total := add(2, 3, 5)
// 	println(count, total)
// }

//Pointer
//func main() {
//	message := "hello"
//	change(&message)//& nesenin kendisi
//	fmt.Println(message) // "hi"
//}
//func change(p *string) {
//	fmt.Println(*p) // "hello" (* olmasa hafıza adresini yazar)
//	*p = "hi"       // p = "hi" derlenmez, çünkü p string değil, *string
//}

//int to string
//func main() {
//	fmt.Println(par(3))
//}
//func par(i int) string {
//	n := strconv.FormatInt(int64(i), 10) //string-int ise strconv.Atoi
//	n := strconv.Itoa(i)
//	return n
//}

//func hello(x string) string { //ikinci str fonksiyonun geri döndüreceği değeri ifade eder. eğer birden fazla geri dönüş olacaksa o da parantez içinde yazılır.
//	return x
//}
//func main() {
//	n := hello("hello")
//	println(n)
//  fmt.Println(hello("hello"))
//}

//  func X (...) // üç nokta istediğin kadar veri gönderbileceğini gösteriyor
//Diziler
//	scores := [3]int{}
//	scores[0] = 9
//	scores[1] = 80
//  scores[2] = 70
//	fmt.Println("Scores:", scores)

//  var arr [3]int
//  arr[0] = 3
//  arr[1] = 22
//  arr[2] = 2
//  fmt.Println(arr[1])

//	sum := 1
//	fmt.Println("sum:", sum)
//	colors := []string{"red", "green", "blue"}
//	fmt.Println(colors)
//	for i := 0; i < len(colors); i++ {
//		fmt.Println(colors[i])
//	}

//	arr := []string{"apple", "banana", "cherry"}
// id istemiyorsan _ kullanabilirsin
//	for i, fruit := range arr { //range arr üzerinden geçer ve her bir elemanın indexini ve değerini döndürür
//		fmt.Println(i, fruit)
//	}

//While döngüsü yoktur, for döngüsü ile while döngüsü gibi davranabiliriz
//	x := ""
//	for x != "xxxx" {
//		x = x + "x"
//		fmt.Println(x)
//	}

//	for i := 0; i < 7; i++ {
//		if i%2 == 0 {
//			continue//continue ifadesi, döngüdeki mevcut yinelemeyi atlar ve bir sonraki yinelemeye geçer
//		}
//		fmt.Println("odd number:", i)
//	}

//	i := 0
//	for {
//		if i >= 3 {
//			break//break ifadesi, döngüyü tamamen sonlandırır ve döngüden çıkar
//		}
//		fmt.Println(i)
//		i++
//	}

//	foo := 2
//	switch {
//	case foo == 1:
//		println("foo is 1")
//	case foo == 2:
//		println("foo is 2")
//	case foo > 3:
//		println("foo is greater than 3")
//	}

//	switch foo := 2; foo { //switch initStatement; expression
//	case 1:
//		println("foo is 1")
//	case 2:
//		println("foo is 2")
//	case 3:
//		println("foo is 3")
//	default:
//		println("foo is something else")
//	}

//	foo := 5
//	if foo := 2; foo == 1 {
//		println("foo is 1")
//	} else {
//		fmt.Printf("iç foo: %d\n", foo)
//		println("iç foo: " + "buz")
//		println("iç foo: " + strconv.Itoa(foo))
//	}
//	println("dış foo: " + strconv.Itoa(foo))

//	isSunny := true
//	if isSunny {
//		fmt.Println("It's a sunny day!")
//		} else {
//			fmt.Println("It's not sunny today.")
//		}

//		isSaturday := true
//		if isSunny && isSaturday {
//			fmt.Println("It's a sunny Saturday!")
//		}

//		age := 15
//		if age >= 18 {
//			fmt.Println("You are an adult.")
//içeride istediğin kadar else if kullanabilirsin
//		} else {
//			fmt.Println("You are a minor.")
//		}

//	var cars3 [3]string
//	cars3[0] = "mercedes"
//	cars3[1] = "bmw"
//	cars3[2] = "tesla"

//i := 0
//for i <= len(cars3)-1 {
//	fmt.Println(cars3[i])
//	i++
//}
// for j:=0 ; j < len(cars3); j++{
//fmt.println(cars3[j])
//}

//	for k, v := range cars3 {
//		fmt.Println("k=", k, "value=", v)
//	}
