package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/arnavkulkarni127-stack/URL-shortener-/internal/handler"
	"github.com/arnavkulkarni127-stack/URL-shortener-/internal/store"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

func main() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET is not set")
	}
	conStr := os.Getenv("DATABASE_URL")
	if conStr == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	redisURL := os.Getenv("REDIS_URL")
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatal(err)
	}
	rdb := redis.NewClient(opt)
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatal(err)
	}
	log.Println("connected to redis")

	db, err := sql.Open("postgres", conStr) // open a connection pool to the database
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping() // check if the connection is successful

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()                         // close the pool when the main function exits
	log.Println("Connected to the database") // log that the connection was successful

	// initialize the store with the database connection
	s := store.NewURLStore(db, rdb)    // Create store
	h := handler.NewHandler(s, secret) // Inject store into handler

	//handler: a function that go calls when a request is made to the server
	// that function takes two parameters: a ResponseWriter and a Request
	http.HandleFunc("POST /api/v1/shorten", h.AuthMiddleware(h.ShortenHandler)) // route for shortening URLs
	http.HandleFunc("GET /api/v1/redirect/{code}", h.RedirectHandler)           // route for redirecting to the original URL || also {code} is a wildcard that will hold annything
	http.HandleFunc("POST /api/v1/auth/signup", h.SignUpHandler)
	http.HandleFunc("POST /api/v1/auth/login", h.LoginHandler)
	http.HandleFunc("GET /api/v1/links", h.AuthMiddleware(h.GetLinksHandler))
	http.HandleFunc("DELETE /api/v1/links/{code}", h.AuthMiddleware(h.DeleteUserLinks))
	// API: set of endpoints(routes) your server exposes to the client to use

	srv := &http.Server{
		Addr:              ":8080",
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() { // ran on a differenbt goroutine as the ListenandServe takes forever
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed { // if there is an error and it is not errserverclosed
			log.Fatal(err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) // asks go to cancel when the os.interept takes place (ctrl+c)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Println("shutdown error:", err)
	}
}
