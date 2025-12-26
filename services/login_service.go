package services

import (
	"desafio-codecon/models"

	"github.com/gin-gonic/gin"
)

func Logs(c *gin.Context) {
	validLogs := avaliableLogs(user)

	if len(validLogs) > 0 {
		c.JSON(200, gin.H{
			"logs": validLogs,
		})
	} else {
		c.JSON(200, gin.H{
			"mensagem": "Nenhum Log encontrado",
		})
	}
}

func avaliableLogs(user []models.User) []models.Login {
	counter := make(map[string]models.Login)

	for _, u := range user {
		for _, l := range u.Logs {
			if l.Action != "login" {
				continue
			}

			log, exists := counter[l.Date]

			if !exists {
				log = models.Login{
					Date: l.Date,
				}
			}

			log.Quantity++

			counter[l.Date] = log
		}
	}

	var result []models.Login
	for _, log := range counter {
		result = append(result, log)
	}

	return result
}
