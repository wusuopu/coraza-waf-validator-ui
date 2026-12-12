package main

import (
	"flag"
	"log"

	"coraza-lab/internal/api"
	"coraza-lab/web"
	"github.com/gin-gonic/gin"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	flag.Parse()
	if gin.Mode() != gin.TestMode && gin.Mode() != gin.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}
	log.Printf("Coraza Lab listening on http://%s", *addr)
	if err := api.New(web.Assets).Run(*addr); err != nil {
		log.Fatal(err)
	}
}
