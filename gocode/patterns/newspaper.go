package main

import "fmt"

type Newspaper struct {
	Publication
}

func (n Newspaper) String() string {
	return fmt.Sprintf("bu %s dergisidir.", n.name)
}
func CreateNewspaper(name string, pages int, publisher string) IPublication {
	return &Newspaper{
		Publication: Publication{
			name:      name,
			pages:     pages,
			publisher: publisher,
		},
	}
}
