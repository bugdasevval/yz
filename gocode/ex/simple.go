package main

import (
	"fmt"
	"reflect"
)

var message = "Simple dosyasından geldim"

func Simple() {
	//var message string
	//message = "Hello, World!"
	//fmt.Println(message)

	var var1 int
	fmt.Println(var1)

	var fullname string = "John Doe"
	fullname += " is a software engineer."
	fmt.Println(fullname)

	message := "Hello, World!" // Sadece fonksiyon içinde kullanılabilir. Paket seviyesinde (fonksiyon dışında) var kullanmak zorundasın.
	fmt.Println(message)

	var a, b, c int = 1, 2, 3
	fmt.Println(a, b, c)
	fmt.Print(reflect.TypeOf(a))
	fmt.Print(reflect.TypeOf(b))
	fmt.Print(reflect.TypeOf(c))

	d := 10
	e := 20
	total := d + e
	fmt.Println("Total:", total)

	total++
	fmt.Println("Total after increment:", total)

}

//package main

//import "fmt"

//type Level int

//const (
//	Trace   Level = iota // 0
//	Debug                // 1
//	Info                 // 2
//	Warning              // 3
//	Error                // 4
//)

//func (l Level) String() string {
//	return [...]string{"trace", "debug", "info", "warning", "error"}[l]
//}

//func main() {
//	seviye := Info
//	fmt.Println(seviye)                     // info
//	fmt.Printf("%v | %d\n", seviye, seviye) // info | 2
//}

//type Brand string

//const (
//	FACEBOOK  Brand = "facebook"
//	MICROSOFT Brand = "microsoft"
//	GOOGLE    Brand = "google"
//)

//func BrandFilter(br Brand) {
//	fmt.Println(br)
//
//}
//func main() {
//BrandFilter(FACEBOOK)
//BrandFilter(MICROSOFT)
//BrandFilter(GOOGLE)
//}
