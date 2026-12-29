package models

import "fmt"

type Manager struct {
	Employyee
	Projects  []string
	Locations []string
}

func (m Manager) PrintDetails() {
	m.Employyee.PrintDetails()
	fmt.Println("PROJECT:")
	for _, v := range m.Location {
		fmt.Println(v)
	}
	fmt.Println("LOCATIONS:")
	for _, v := range m.Locations {
		fmt.Println(v)
	}

}
