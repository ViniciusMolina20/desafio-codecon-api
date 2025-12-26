package services

import (
	"desafio-codecon/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

var user []models.User

func GetSuperUsers(c *gin.Context) {
	validUsers := avaliableUsers(user)

	if len(validUsers) > 0 {
		c.JSON(200, gin.H{
			"users": validUsers,
		})
	} else {
		c.JSON(200, gin.H{
			"mensagem": "Nenhum Super Usuario",
		})
	}
}

func avaliableUsers(users []models.User) []models.SuperUser {
	var result []models.SuperUser
	for _, u := range users {
		if u.Score >= 900 && u.Active {
			result = append(result, models.SuperUser{
				ID:      u.ID,
				Name:    u.Name,
				Age:     u.Age,
				Score:   u.Score,
				Active:  u.Active,
				Country: u.Country,
				Team:    u.Team,
				Logs:    u.Logs,
			})
		}
	}

	return result
}

func PostUsers(c *gin.Context) {
	var newUsers []models.User

	if err := c.ShouldBindJSON(&newUsers); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	user = append(user, newUsers...)

	mensagem := "Usuários carregado com sucesso! (" + strconv.Itoa(len(user)) + ")"

	c.JSON(200, gin.H{
		"status":   "OK",
		"mensagem": mensagem,
	})
}
