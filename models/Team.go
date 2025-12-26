package models

type Team struct {
	Name             string  `json:"name"`
	QuantityMembers  int     `json:"quantity_members"`
	QuantityLeader   int     `json:"quantity_leader"`
	QuantityProject  int     `json:"quantity_project"`
	PercMemberActive float64 `json:"perc_member_active"`
}
