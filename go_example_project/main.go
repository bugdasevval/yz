package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MCP için Go SDK kullanacağız

type Customer struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var customers = []Customer{
	{ID: 1, Name: "Ahmet", Email: "ahmet@example.com"},
	{ID: 2, Name: "Ayşe", Email: "ayse@example.com"},
	{ID: 3, Name: "Mehmet", Email: "mehmet@example.com"},
}

func GetCustomerCount(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, any, error) {
	count := len(customers)

	return nil, map[string]int{
		"customer_count": count,
	}, nil
}

type CustomerInput struct {
	ID int `json:"id" jsonschema:"aranacak müşterinin ID numarası"`
}

func GetCustomer(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input CustomerInput,
) (*mcp.CallToolResult, any, error) {

	for _, customer := range customers {
		if customer.ID == input.ID {
			return nil, customer, nil
		}
	}

	return nil, map[string]string{
		"error": "Müşteri bulunamadı",
	}, nil
}

func main() {

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "customer-server",
			Version: "1.0.0",
		},
		nil,
	)

	// Kullanılabilir araçlar sunucuya ekleniyor.
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_customer_count",
		Description: "Toplam müşteri sayısını getirir.",
	}, GetCustomerCount)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_customer",
		Description: "Verilen ID ile müşteriyi bulur.",
	}, GetCustomer)

	log.Println("MCP Server başlatılıyor...")

	// MCP Server STDIO üzerinden çalıştırılıyor.
	if err := server.Run(
		context.Background(),
		&mcp.StdioTransport{},
	); err != nil {
		log.Fatal(err)
	}
}

// import (
// 	"fmt"
// 	"io"
// 	"net/http"
// 	"os"
// 	"path/filepath"
// 	"time"
// )

// func uploadHandler(w http.ResponseWriter, r *http.Request) {
// 	// Sadece POST isteklerine izin ver
// 	if r.Method != http.MethodPost {
// 		http.Error(w, "Sadece POST metodu destekleniyor", http.StatusMethodNotAllowed)
// 		return
// 	}

// 	// Maksimum dosya boyutunu sınırla (Örn: 50 MB)
// 	// ParseMultipartForm bellekte tutulacak maksimum boyutu belirler, kalanı diske yazılır
// 	err := r.ParseMultipartForm(50 << 20)
// 	if err != nil {
// 		http.Error(w, "Dosya boyutu çok büyük veya form okunamadı", http.StatusBadRequest)
// 		return
// 	}

// 	// Formdaki "media" anahtarına ait dosyayı al
// 	file, handler, err := r.FormFile("media")
// 	if err != nil {
// 		http.Error(w, "Dosya alınamadı: "+err.Error(), http.StatusBadRequest)
// 		return
// 	}
// 	defer file.Close()

// 	// Kayıt klasörünü oluştur (yoksa)
// 	uploadDir := "./uploads"
// 	os.MkdirAll(uploadDir, 0755)

// 	// Benzersiz dosya adı oluştur (zaman damgası + orijinal uzantı)
// 	fileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), filepath.Ext(handler.Filename))
// 	filePath := filepath.Join(uploadDir, fileName)

// 	// Sunucuda yeni boş bir dosya oluştur
// 	dst, err := os.Create(filePath)
// 	if err != nil {
// 		http.Error(w, "Sunucuda dosya oluşturulamadı", http.StatusInternalServerError)
// 		return
// 	}
// 	defer dst.Close()

// 	// Gelen dosya içeriğini sunucudaki dosyaya kopyala
// 	if _, err := io.Copy(dst, file); err != nil {
// 		http.Error(w, "Dosya kaydedilemedi", http.StatusInternalServerError)
// 		return
// 	}

// 	w.WriteHeader(http.StatusOK)
// 	fmt.Fprintf(w, "Dosya başarıyla yüklendi: %s\n", fileName)
// }

// func main() {
// 	http.HandleFunc("/upload", uploadHandler)
// 	fmt.Println("Sunucu 8080 portunda çalışıyor...")
// 	http.ListenAndServe(":8080", nil)
// }

// import (
// 	"bufio"
// 	"fmt"
// 	"log"
// 	"net"
// 	"os"
// )

// func handleConnection(conn net.Conn) {
// 	defer conn.Close()

// 	go func() {
// 		reader := bufio.NewScanner(conn)

// 		for reader.Scan() {
// 			fmt.Println("\nClient:", reader.Text())
// 			fmt.Print("Sen: ")
// 		}

// 	}()

// 	keyboard := bufio.NewScanner(os.Stdin)

// 	for {
// 		fmt.Print("sunucu: ")

// 		if !keyboard.Scan() {
// 			return
// 		}

// 		message := keyboard.Text()

// 		_, err := fmt.Fprintln(conn, message)
// 		if err != nil {
// 			log.Fatal(err)
// 		}
// 	}
// }

// func main() {
// 	li, err := net.Listen("tcp", ":8080")
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer li.Close()

// 	fmt.Println("port dinleniyor ")

// 	conn, err := li.Accept()
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	fmt.Println("Client bağlandı:", conn.RemoteAddr())

// 	handleConnection(conn)
// }
