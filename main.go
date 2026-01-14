package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

type server struct {
	addr string
}
type User struct {
	ID        int    `json:"id"`
	FirstName string `json:"firtName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
}

type Task struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	User        User
}

var users = []User{
	{ID: 1, FirstName: "John", LastName: "Doe", Email: "john@test.com"},
	{ID: 2, FirstName: "Average", LastName: "Joe", Email: "average@test.com"},
}

var tasks = []Task{
	{ID: 1, Name: "Task 1", Description: "Please do task 1"},
	{ID: 2, Name: "Task 2", Description: "Please do Task2"},
}

func GetTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func GetTaskByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid User ID", http.StatusBadRequest)
	}
	for _, task := range tasks {
		if task.ID == id {
			json.NewEncoder(w).Encode(task)
			return
		}
	}
	http.Error(w, "User Not Found", http.StatusNotFound)
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func GetUserByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid User ID", http.StatusBadRequest)
	}

	for _, user := range users {
		if user.ID == id {
			json.NewEncoder(w).Encode(user)
			return
		}
	}
	http.Error(w, "User Not Found", http.StatusNotFound)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid User Data", http.StatusBadRequest)
	} else {
		fmt.Println(json.NewDecoder(r.Body).Decode(&user))
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(user)
	}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
}

func main() {
	http.HandleFunc("GET /users", GetUsers)
	http.HandleFunc("GET /users/{id}", GetUserByID)
	http.HandleFunc("POST /users", CreateUser)
	http.HandleFunc("/tasks", GetTasks)
	http.HandleFunc("GET /tasks/{id}", GetTaskByID)

	s := &server{addr: ":8080"}
	if err := http.ListenAndServe(s.addr, nil); err != nil {
		log.Fatal(err)
	}
}
