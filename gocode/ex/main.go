package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:8080") //Bu satır çalıştığında istemci, kendi bilgisayarındaki 8080 portunda bir TCP sunucusu arar.
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	data, err := io.ReadAll(conn) //bağlantıdan veri okumaya başlar ve karşı taraf bağlantıyı kapatana veya okuma sonlanana kadar bekler.
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data))

}
