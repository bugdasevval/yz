package main

// import "net/http"

// func loggedIn(r *http.Request) bool {
// 	c, err := r.Cookie("user")
// 	if err != nil {
// 		return false
// 	}
// 	uid := databaseSession[c.Value]
// 	_, ok := databaseUsers[uid]
// 	return ok
// }

// func getUser(r *http.Request) User {
// 	var user User
// 	c, err := r.Cookie("user")
// 	if err != nil {
// 		return user
// 	}
// 	if uid, ok := databaseSession[c.Value]; ok {
// 		user = databaseUsers[uid]
// 	}
// 	return user
// }
