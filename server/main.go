// Command server serves the Instasend web app and its signaling endpoint.
package main

import (
	"context"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"instasend/server/signaling"
	"instasend/server/webui"
)

const (
	defaultPort           = "8080"
	readHeaderTimeout     = 5 * time.Second
	contentSecurityPolicy = "default-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	// Browsers ignore this header over plain HTTP, so running at home still works.
	strictTransportSecurity = "max-age=31536000"
)

func main() {
	files, err := webui.Files()
	if err != nil {
		log.Fatal(err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}
	printAddresses(port)

	signalingServer := signaling.NewServer(os.Getenv("CLIENT_IP_HEADER"), time.Now)
	go signalingServer.CloseExpiredRooms(context.Background())

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           newHandler(files, signalingServer),
		ReadHeaderTimeout: readHeaderTimeout,
	}
	log.Fatal(server.ListenAndServe())
}

func newHandler(files fs.FS, signalingServer http.Handler) http.Handler {
	routes := http.NewServeMux()
	routes.Handle("GET /ws", signalingServer)
	routes.Handle("GET /", http.FileServerFS(files))
	return withSecurityHeaders(routes)
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Security-Policy", contentSecurityPolicy)
		writer.Header().Set("Strict-Transport-Security", strictTransportSecurity)
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		writer.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(writer, request)
	})
}

// printAddresses lists where other devices on the same Wi-Fi can open the app.
func printAddresses(port string) {
	log.Printf("open http://localhost:%s on this computer", port)
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		log.Printf("list network addresses: %v", err)
		return
	}
	for _, address := range addresses {
		network, isNetwork := address.(*net.IPNet)
		if isNetwork && network.IP.To4() != nil && network.IP.IsPrivate() {
			log.Printf("open http://%s:%s on another device", network.IP, port)
		}
	}
}
