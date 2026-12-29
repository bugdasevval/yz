package models

import "fmt"

type Developer struct {
	Employyee
	Skills []string
}

func (d Developer) PrintDetails() {
	d.Employyee.PrintDetails()
	fmt.Println("teknik skiller")
	for _, v := range d.Skills {
		fmt.Println(v)
	}
}
