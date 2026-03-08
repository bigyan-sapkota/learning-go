package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// Model for course - file
type Course struct {
	CourseId string `json:"courseId"`
	CourseName string `json:"coursename"`
	CoursePrice int `json:"price"`
	Author *Author `json:"author"`
}

type Author struct{
	FullName string `json:"fullname"`
	Website string `json:"website"`
}

// fake DB
var courses []Course

// middleware, helpers
func (c *Course) IsEmpty() bool {
	return c.CourseId == "" && c.CourseName == ""
}

func main(){
	fmt.Println("api - sapkotabigyan.com.np")
	r := mux.NewRouter()

	courses = append(courses, 
		Course{CourseId: "2", CourseName: "React Js", CoursePrice: 299, Author: &Author{FullName: "Bigyan Sapkota", Website: "sapkotabigyan.com.npß"}},
		Course{CourseId: "3", CourseName: "Node Js", CoursePrice: 199, Author: &Author{FullName: "Bigyan Sapkota", Website: "bigyanspkt.com.npß"}},
	)

	// routing
	r.HandleFunc("/", serveHome).Methods("GET")
	r.HandleFunc("/courses", getAllCourses).Methods("GET")
	r.HandleFunc("/courses/{id}", getOneCourse).Methods("GET")
	r.HandleFunc("/courses", createOneCourse).Methods("POST")
	r.HandleFunc("/courses/{id}", updateOnCourse).Methods("PUT")
	r.HandleFunc("/courses/{id}",deleteOneCourse).Methods("DELETE")

	// listen to a port
	log.Fatal(http.ListenAndServe(":4000", r))
}

// controllers - file

// serve home route
func serveHome(w http.ResponseWriter, r *http.Request){
	w.Write([]byte("<h1>Welcome to API by bigyan sapkota</h1>"))
}

func getAllCourses(w http.ResponseWriter, r *http.Request){
	fmt.Println("Get all courses")

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(courses)
}

func getOneCourse(w http.ResponseWriter, r *http.Request){
	fmt.Println("Get one course")

	w.Header().Set("Content-Type", "application/json")

	// grab id from request
	params := mux.Vars(r)
	paramId := params["id"]

	fmt.Printf("Params is of type %T and is %s", params, params)
	
	for _, course := range courses{
		if course.CourseId == paramId {
			json.NewEncoder(w).Encode(course)
			return
		}
	}

	messageOfNoId := "No course found with given id" + string(paramId)

	json.NewEncoder(w).Encode(messageOfNoId)
	return
}

func createOneCourse(w http.ResponseWriter, r *http.Request){
	fmt.Println("Create one course")

	w.Header().Set("Content-Type", "application/json")	

	// empty body
	if r.Body == nil{
		json.NewEncoder(w).Encode("Please send some data")
		return
	}	

	// {}

	var course Course;
	_ = json.NewDecoder(r.Body).Decode(&course)

	if course.IsEmpty(){
		json.NewEncoder(w).Encode("No data inside JSON")
		return
	}

	for _, item := range courses{
		if course.CourseName == item.CourseName{
			json.NewEncoder(w).Encode("Course with same name already exists")
			return
		}
	}

	rand.Seed(time.Now().UnixNano())
	course.CourseId = strconv.Itoa(rand.Intn(100))
	courses = append(courses, course)

	json.NewEncoder(w).Encode(course)
	return;
}

func updateOnCourse(w http.ResponseWriter, r *http.Request){
	fmt.Println("Update course")
	w.Header().Set("Content-Type", "application/json")

	// first - grab id from req
	params := mux.Vars(r)

	for index, course := range courses {
		if course.CourseId == params["id"]{
			courses = append(courses[:index],courses[index + 1:]... )
			var course Course;
			_ = json.NewDecoder(r.Body).Decode(&course)
			course.CourseId = params["id"]
			courses = append(courses, course)
			json.NewEncoder(w).Encode(course)
			return
		}
	}
}

func deleteOneCourse (w http.ResponseWriter, r *http.Request){

	fmt.Println("Delete one course")
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	// loop,id , remove

	for index, course := range courses{
		if course.CourseId == params["id"]{
			courses = append(courses[:index], courses[index + 1:]...)
			break
		}
	}

	json.NewEncoder(w).Encode("Course with id " + params["id"] + " is now deleted")
}