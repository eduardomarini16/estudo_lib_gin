package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Crie um roteador Gin com os middlewares padrão (logger e recovery)
	r := gin.Default()

	// Defina um endpoint GET simples
	r.GET("/ping", func(c *gin.Context) {
		// Retorna a resposta JSON
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// Inicie o servidor na porta 8080 (padão)
	// O servidor escutará em 0.0.0.0:8080 (localhost:8080)
	r.Run(":8080")
}
