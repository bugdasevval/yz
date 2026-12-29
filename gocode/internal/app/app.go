package app

import (
	"fmt"
	"gocode/utils"
	"net/http"

	"github.com/gorilla/mux"
)

type (
	Application struct {
		*mux.Router
	}
)

func NewApplication() *Application {
	appRouter := mux.NewRouter().StrictSlash(true)

	application := Application{
		Router: appRouter,
	}
	appRouter.NotFoundHandler = http.HandlerFunc(NotFoundHandler)
	appRouter.HandleFunc("/app", ApplicationHandler).Methods("GET")
	return &application
}

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	utils.RespondWithError(fmt.Errorf("not found"), w, http.StatusNotFound)
}

func ApplicationHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("bu bir app router"))
}
