package main

import (
	"desafio-codecon/services"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {

	fmt.Println("Bem Vindo")
	router := gin.Default()

	router.POST("/users", services.PostUsers)
	router.GET("/superusers", services.GetSuperUsers)
	router.GET("/top-countries", services.TopCountries)
	router.GET("/team-insights", services.TeamInsights)
	router.GET("/active-users-per-day", services.Logs)

	router.Run()

}
