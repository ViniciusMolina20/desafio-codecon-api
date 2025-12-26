package services

import (
	"desafio-codecon/models"

	"github.com/gin-gonic/gin"
)

func TopCountries(c *gin.Context) {
	validCountries := avaliableCountries(user)

	if len(validCountries) > 0 {
		c.JSON(200, gin.H{
			"countries": validCountries,
		})
	} else {
		c.JSON(200, gin.H{
			"mensagem": "Nenhuma Cidade encontrada",
		})
	}
}

func avaliableCountries(users []models.User) []models.Country {
	counter := make(map[string]int)

	for _, u := range users {
		if u.Country == "" {
			continue
		}

		counter[u.Country]++
	}

	var result []models.Country
	for country, qty := range counter {
		result = append(result, models.Country{
			Name:     country,
			Quantity: qty,
		})
	}

	return result
}
