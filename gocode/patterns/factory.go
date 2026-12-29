package main

import "fmt"

func NewPublication(pubType string, name string, pg int, pub string) (IPublication, error) {
	if pubType == "newspaper" {
		return CreateNewspaper(name, pg, pub), nil
	}
	if pubType == "magazine" {
		return CreateMagazine(name, pg, pub), nil
	}
	return nil, fmt.Errorf("tür konusunda hata var")
}
