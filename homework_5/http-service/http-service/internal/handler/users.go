package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/intamyuto/http-service/internal/idgen"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type userInput struct {
	Name string `json:"name"`
	Age  *int   `json:"age"`
}

var users = struct {
	sync.RWMutex
	byID map[string]User
}{byID: make(map[string]User)}

func Healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "ok")
}

func ListUsers(w http.ResponseWriter, _ *http.Request) {
	users.RLock()
	list := make([]User, 0, len(users.byID))
	for _, user := range users.byID {
		list = append(list, user)
	}
	users.RUnlock()
	writeJSON(w, http.StatusOK, list)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	input, ok := decodeUser(w, r)
	if !ok {
		return
	}
	user := User{ID: idgen.UUIDv7(), Name: strings.TrimSpace(input.Name), Age: *input.Age}
	users.Lock()
	users.byID[user.ID] = user
	users.Unlock()
	writeJSON(w, http.StatusOK, struct {
		ID string `json:"id"`
	}{ID: user.ID})
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	user, ok := findUser(chi.URLParam(r, "user_id"))
	if !ok {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	input, ok := decodeUser(w, r)
	if !ok {
		return
	}
	id := chi.URLParam(r, "user_id")
	users.Lock()
	defer users.Unlock()
	if _, exists := users.byID[id]; !exists {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	users.byID[id] = User{ID: id, Name: strings.TrimSpace(input.Name), Age: *input.Age}
	w.WriteHeader(http.StatusNoContent)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "user_id")
	users.Lock()
	defer users.Unlock()
	if _, exists := users.byID[id]; !exists {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	delete(users.byID, id)
	w.WriteHeader(http.StatusNoContent)
}

func findUser(id string) (User, bool) {
	users.RLock()
	defer users.RUnlock()
	user, ok := users.byID[id]
	return user, ok
}

func decodeUser(w http.ResponseWriter, r *http.Request) (userInput, bool) {
	var input userInput
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeBadRequest(w, "invalid JSON body")
		return userInput{}, false
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeBadRequest(w, "request body must contain one JSON object")
		return userInput{}, false
	}
	if strings.TrimSpace(input.Name) == "" {
		writeBadRequest(w, "name is required")
		return userInput{}, false
	}
	if input.Age == nil {
		writeBadRequest(w, "age is required")
		return userInput{}, false
	}
	if *input.Age < 0 {
		writeBadRequest(w, "age must be zero or greater")
		return userInput{}, false
	}
	return input, true
}

func writeBadRequest(w http.ResponseWriter, message string) {
	writeJSON(w, http.StatusBadRequest, struct {
		Error string `json:"error"`
	}{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
