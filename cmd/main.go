package main

import (
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/OkaniYoshiii/blog-website/internal/config"
	"github.com/OkaniYoshiii/blog-website/internal/routes"
	"github.com/OkaniYoshiii/blog-website/pkg/debug"
)

var address = flag.String("address", "127.0.0.1:8000", "Specifies the TCP address for the server to listen on, in the form “host:port”. ")
var readTimeout = flag.Int("readtimeout", 10000, "The maximum duration in milliseconds for reading the entire request, including the body.")
var readHeaderTimeout = flag.Int("readheadertimeout", 2000, "The maximum duration in milliseconds for reading the headers.")
var writeTimeout = flag.Int("writetimeout", 3000, "The maximum duration in milliseconds before timing out writes of the response.")
var idleTimeout = time.Millisecond * 100

func main() {
	flag.Parse()

	config, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	logger, err := debug.NewLogger()
	deps := routes.Dependencies{
		Config: config,
		Logger: logger,
	}

	baseTmpl := template.Must(template.ParseFiles("./website/templates/base.html"))
	homeTmpl := template.Must(template.Must(baseTmpl.Clone()).ParseFiles("./website/templates/home/index.html"))

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", routes.HomeHandler(deps, homeTmpl))

	server := http.Server{
		Addr:              *address,
		ReadTimeout:       time.Millisecond * time.Duration(*readTimeout),
		ReadHeaderTimeout: time.Millisecond * time.Duration(*readHeaderTimeout),
		WriteTimeout:      time.Millisecond * time.Duration(*writeTimeout),
		IdleTimeout:       idleTimeout,
		Handler:           mux,
		ErrorLog:          logger,
	}

	defer func() {
		if file, ok := logger.Writer().(*os.File); ok {
			file.Close()
		}
	}()

	fmt.Printf("Server listening on %s\n", *address)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
