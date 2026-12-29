package main

import "fmt"

type Magazine struct {
	Publication
}

func (m Magazine) String() string {
	return fmt.Sprintf("bu %s dergisidir.", m.name)
}
func CreateMagazine(name string, pages int, publisher string) IPublication {
	return &Magazine{
		Publication: Publication{
			name:      name,
			pages:     pages,
			publisher: publisher,
		},
	}
}
