package models

import "fmt"

type TeamMember interface {
	PrintName()
	PrintDetails()
}

type Team struct {
	Name, Description string
	TeamMembers       []TeamMember
}

func (t Team) PrintDetails() {
	fmt.Printf("team : %s - %s\n", t.Name, t.Description)
	fmt.Println("DETAİLS")
	for _, v := range t.TeamMembers {
		v.PrintName()
		v.PrintDetails()
	}
}
