package models

type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
	Age      int64  `json:"age"`
}

// type User struct {
// 	ID        int64
// 	UserName  string
// 	FirstName string
// 	LastName  string
// 	Profile   string
// 	Interest  []Interest
// }
