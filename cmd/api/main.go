package main

import (
	"go-tutorial/internal/user"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	store := user.NewStore()
	h := user.NewHandler(store)

	user.SetupRouter(r, h)

	log.Fatal(r.Run(":8080"))
}
