package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type User struct {
	ID       int
	Name     string
	Email    string
	Password string
}

type SafeUser struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserManager struct {
	Users   []SafeUser
	UserMap map[string]SafeUser
}

var users []User
var userMap map[string]SafeUser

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
		errorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var u User
	// decode the request body into the user struct
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		errorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	//validations
	if u.Name == "" || u.Email == "" || u.Password == "" {
		errorResponse(w, http.StatusBadRequest, "All fields are required")
		return
	}

	//duplicate email check
	for _, user := range users {
		if user.Email == u.Email {
			errorResponse(w, http.StatusBadRequest, "Email already exists")
			return
		}
	}

	//assign ID
	if len(users) > 0 {
		u.ID = users[len(users)-1].ID + 1
	} else {
		u.ID = 1
	}

	users = append(users, u)
	saveUsers()

	//return safe response
	safe := SafeUser{
		ID:    u.ID,
		Name:  u.Name,
		Email: u.Email,
	}
	jsonResponse(w, http.StatusCreated, safe)
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	// method check
	if r.Method != http.MethodGet {
		errorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var safe []SafeUser
	for _, u := range users {
		safe = append(safe, SafeUser{
			ID:    u.ID,
			Name:  u.Name,
			Email: u.Email,
		})
	}
	jsonResponse(w, http.StatusOK, safe)
}

func login(w http.ResponseWriter, r *http.Request) {
	// method check
	if r.Method != http.MethodPost {
		errorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var input struct{
		Email string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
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
			jsonResponse(w,http.StatusOK,map[string]string{
				"message": "Login successful",
				"user": u.Name,
			})
			return
		}
	}

	errorResponse(w, http.StatusUnauthorized, "Invalid email or password")
}

func saveUsers() {
	data, err := json.Marshal(users)
	if err != nil {
		fmt.Println("Error saving users:", err)
		return
	}

	if err := os.WriteFile("users.json", data, 0644); err != nil {
		fmt.Println("Error writing users to file:", err)
	}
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
