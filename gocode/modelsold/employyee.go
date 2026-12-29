package models

import (
	"fmt"
	"time"
)

type Employyee struct {
	FirstName, LastName string
	Dob                 time.Time
	JobTitle, Location  string
}

func (e Employyee) PrintName() {
	fmt.Println(e.FirstName + " " + e.LastName)
}

func (e Employyee) PrintDetails() {
	fmt.Printf("Date of Birth: %s, Job: %s, Location: %s\n", e.Dob.String(), e.JobTitle, e.Location)
}
