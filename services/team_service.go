package services

import (
	"desafio-codecon/models"
	"strings"

	"github.com/gin-gonic/gin"
)

var userTeam []models.UserTeam

func TeamInsights(c *gin.Context) {
	validTeams := avaliableTeamInsights(user)

	if len(validTeams) > 0 {
		c.JSON(200, gin.H{
			"teams": validTeams,
		})
	} else {
		c.JSON(200, gin.H{
			"mensagem": "Nenhum time encontrado",
		})
	}
}

func avaliableTeamInsights(usersTeam []models.User) []models.Team {
	counter := make(map[string]models.Team)

	for _, u := range usersTeam {
		teamName := strings.TrimSpace(u.Team.Name)
		if teamName == "" {
			continue
		}

		team, exists := counter[teamName]
		if !exists {
			team = models.Team{
				Name: u.Name,
			}
		}

		team.QuantityMembers++

		if u.Team.Leader {
			team.QuantityLeader++
		}

		if len(u.Team.Projects) > 0 {
			team.QuantityProject++
		}

		counter[u.Name] = team
	}

	var result []models.Team
	for _, team := range counter {
		if team.QuantityMembers > 0 {
			team.PercMemberActive = (team.PercMemberActive / float64(team.QuantityMembers))
		}

		result = append(result, team)
	}

	return result
}
