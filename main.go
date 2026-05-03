package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserManager struct {
	Users   []User
	UserMap map[string]User
}

var users []User
var userMap map[string]User

func jsonResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func errorResponse(w http.ResponseWriter, status int, message string) {
	jsonResponse(w, status, map[string]string{
		"error": message,
	})
}

func createUser(w http.ResponseWriter, r *http.Request) {
	// method check
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var user User
	// decode the request body into the user struct
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(users) > 0 {
		user.ID = users[len(users)-1].ID + 1
	}else {
		user.ID = 1
	}	


	//validation check
	if user.Name == "" {
		errorResponse(w, http.StatusBadRequest, "Name is required")
		return
	}

	if user.Email == "" {
		errorResponse(w, http.StatusBadRequest, "Email is required")
		return
	}

	if user.Password == "" {
		errorResponse(w, http.StatusBadRequest, "Password is required")
		return
	}

	// duplicate email check
	for _, u := range users {
		if u.Email == user.Email {
			errorResponse(w, http.StatusBadRequest, "User with this email already exists")
			return
		}
	}
	users = append(users, user)
	saveUsers()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	// method check
	if r.Method != http.MethodGet {
		errorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func login(w http.ResponseWriter, r *http.Request) {
	// method check
	if r.Method != http.MethodPost {
		errorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var input User
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if input.Email == "" || input.Password == "" {
		errorResponse(w, http.StatusBadRequest, "Email and password are required")
		return
	}

	//check user
	for _, u := range users {
		if u.Email == input.Email && u.Password == input.Password {
			w.Header().Set("Content-Type", "application/json")
			// json.NewEncoder(w).Encode(u)
			json.NewEncoder(w).Encode(map[string]string{"message": "Login successful", "user": u.Name})
			return
		}
	}

	errorResponse(w, http.StatusUnauthorized, "Invalid email or password")
}

func saveUsers() {
	data, err := json.Marshal(users)
	if err != nil {
		errorResponse(nil, http.StatusInternalServerError, "Error saving users")
		fmt.Println("Error saving users:", err)
		return
	}
	os.WriteFile("users.json", data, 0644)
}

func loadUsers() {
	data, err := os.ReadFile("users.json")
	if err != nil {
		return
	}
	json.Unmarshal(data, &users)
}

func main() {
	loadUsers()
	http.HandleFunc("/user", createUser)
	http.HandleFunc("/users", getUsers)
	http.HandleFunc("/login", login)

	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", nil)
}
