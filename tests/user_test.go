// // tests/user_test.go
package tests

// import (
// 	"bytes"
// 	"encoding/json"
// 	"animecommunityproject/config"
// 	"animecommunityproject/controllers"
// 	"animecommunityproject/models"
// 	"net/http"
// 	"net/http/httptest"
// 	"testing"

// 	"github.com/gorilla/mux"
// )

// func init() {
// 	config.LoadEnv()
// 	config.ConnectDB()
// }

// // helper to create test router
// func setupRouter() *mux.Router {
// 	r := mux.NewRouter()
// 	r.HandleFunc("/register", controllers.RegisterUser).Methods("POST")
// 	r.HandleFunc("/login", controllers.LoginUser).Methods("POST")
// 	return r
// }

// func TestRegisterUser(t *testing.T) {
// 	router := setupRouter()

// 	payload := models.User{
// 		Email:    "testuser@example.com",
// 		Password: "test1234",
// 		Username: "testuser",
// 		Role:     "fan",
// 	}

// 	body, _ := json.Marshal(payload)
// 	req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(body))
// 	req.Header.Set("Content-Type", "application/json")

// 	rr := httptest.NewRecorder()
// 	router.ServeHTTP(rr, req)

// 	if rr.Code != http.StatusCreated {
// 		t.Errorf("expected status 201, got %v", rr.Code)
// 	}
// }

// func TestLoginUser(t *testing.T) {
// 	router := setupRouter()

// 	payload := map[string]string{
// 		"email":    "testuser@example.com",
// 		"password": "test1234",
// 	}

// 	body, _ := json.Marshal(payload)
// 	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(body))
// 	req.Header.Set("Content-Type", "application/json")

// 	rr := httptest.NewRecorder()
// 	router.ServeHTTP(rr, req)

// 	if rr.Code != http.StatusOK {
// 		t.Errorf("expected status 200, got %v", rr.Code)
// 	}
// }
