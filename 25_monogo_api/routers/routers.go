package routers

import (
	"github.com/bigyan-sapkota/mongo_api/controllers"
	"github.com/gorilla/mux"
)

func Router() *mux.Router {
	r := mux.NewRouter()
	
	r.HandleFunc("/api/movies", controllers.GetMyAllMovies).Methods("GET")
	r.HandleFunc("/api/movies", controllers.CreateMovie).Methods("POST")
	r.HandleFunc("/api/movies/{id}", controllers.MarkAsWatched).Methods("PUT")
	r.HandleFunc("/api/movies/{id}", controllers.DeleteAMovie).Methods("DELETE")
	r.HandleFunc("/api/movies/deleteAllMovie", controllers.DeleteAllMovies).Methods("DELETE")

	return r
}