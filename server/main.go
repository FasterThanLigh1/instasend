// Command server serves the Instasend web app and its signaling endpoint.
package main

import (
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"time"

	"instasend/server/signaling"
	"instasend/server/webui"
)

const (
	port                  = 8080
	readHeaderTimeout     = 5 * time.Second
	contentSecurityPolicy = "default-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
)

func main() {
	files, err := webui.Files()
	if err != nil {
		log.Fatal(err)
	}
	printAddresses()

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           newHandler(files),
		ReadHeaderTimeout: readHeaderTimeout,
	}
	log.Fatal(server.ListenAndServe())
}

func newHandler(files fs.FS) http.Handler {
	routes := http.NewServeMux()
	routes.Handle("GET /ws", signaling.NewServer())
	routes.Handle("GET /", http.FileServerFS(files))
	return withSecurityHeaders(routes)
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Security-Policy", contentSecurityPolicy)
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		writer.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(writer, request)
	})
}

// printAddresses lists where other devices on the same Wi-Fi can open the app.
func printAddresses() {
	log.Printf("open http://localhost:%d on this computer", port)
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		log.Printf("list network addresses: %v", err)
		return
	}
	for _, address := range addresses {
		network, isNetwork := address.(*net.IPNet)
		if isNetwork && network.IP.To4() != nil && network.IP.IsPrivate() {
			log.Printf("open http://%s:%d on another device", network.IP, port)
		}
	}
}
