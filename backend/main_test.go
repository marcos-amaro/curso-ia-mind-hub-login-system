package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestDB(t *testing.T) {
	// Usar una base de datos en memoria para tests
	var err error
	db, err = sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}

	// Crear tabla de prueba
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		t.Fatal(err)
	}
}

func cleanupTestDB(t *testing.T) {
	// Cerrar conexión
	if db != nil {
		db.Close()
	}
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	// Configurar CORS para tests
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	api := r.Group("/api")
	{
		api.POST("/register", registerHandler)
		api.POST("/login", loginHandler)
	}

	return r
}

// TestRegisterSuccess - Test del camino feliz para registro
func TestRegisterSuccess(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	r := setupTestRouter()

	registerData := RegisterRequest{
		Username:        "testuser",
		Email:           "test@example.com",
		Password:        "password123",
		ConfirmPassword: "password123",
	}

	jsonData, _ := json.Marshal(registerData)
	req, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response APIResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.True(t, response.Success)
	assert.Equal(t, "Usuario registrado exitosamente", response.Message)
}

// TestRegisterPasswordMismatch - Test de contraseñas que no coinciden
func TestRegisterPasswordMismatch(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	r := setupTestRouter()

	registerData := RegisterRequest{
		Username:        "testuser",
		Email:           "test@example.com",
		Password:        "password123",
		ConfirmPassword: "password456",
	}

	jsonData, _ := json.Marshal(registerData)
	req, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response APIResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.False(t, response.Success)
	assert.Equal(t, "Las contraseñas no coinciden", response.Message)
}

// TestRegisterShortPassword - Test de contraseña muy corta
func TestRegisterShortPassword(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	r := setupTestRouter()

	registerData := RegisterRequest{
		Username:        "testuser",
		Email:           "test@example.com",
		Password:        "123",
		ConfirmPassword: "123",
	}

	jsonData, _ := json.Marshal(registerData)
	req, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response APIResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.False(t, response.Success)
	assert.Equal(t, "La contraseña debe tener al menos 6 caracteres", response.Message)
}

// TestRegisterDuplicateUser - Test de usuario duplicado
func TestRegisterDuplicateUser(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	r := setupTestRouter()

	// Registrar primer usuario
	registerData := RegisterRequest{
		Username:        "testuser",
		Email:           "test@example.com",
		Password:        "password123",
		ConfirmPassword: "password123",
	}

	jsonData, _ := json.Marshal(registerData)
	req, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	// Intentar registrar el mismo usuario
	req2, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
	req2.Header.Set("Content-Type", "application/json")

	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusConflict, w2.Code)

	var response APIResponse
	json.Unmarshal(w2.Body.Bytes(), &response)
	assert.False(t, response.Success)
	assert.Equal(t, "El nombre de usuario ya existe", response.Message)
}

// TestLoginSuccess - Test del camino feliz para login
func TestLoginSuccess(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	r := setupTestRouter()

	// Registrar usuario primero
	registerData := RegisterRequest{
		Username:        "testuser",
		Email:           "test@example.com",
		Password:        "password123",
		ConfirmPassword: "password123",
	}

	jsonData, _ := json.Marshal(registerData)
	req, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	// Hacer login
	loginData := LoginRequest{
		Username: "testuser",
		Password: "password123",
	}

	jsonLoginData, _ := json.Marshal(loginData)
	req2, _ := http.NewRequest("POST", "/api/login", bytes.NewBuffer(jsonLoginData))
	req2.Header.Set("Content-Type", "application/json")

	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)

	var response APIResponse
	json.Unmarshal(w2.Body.Bytes(), &response)
	assert.True(t, response.Success)
	assert.Equal(t, "Login exitoso", response.Message)

	// Verificar que se devolvió un token
	loginResponse := response.Data.(map[string]interface{})
	assert.NotEmpty(t, loginResponse["token"])
	assert.Equal(t, "testuser", loginResponse["username"])
}

// TestLoginInvalidCredentials - Test de credenciales inválidas
func TestLoginInvalidCredentials(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	r := setupTestRouter()

	loginData := LoginRequest{
		Username: "nonexistent",
		Password: "wrongpassword",
	}

	jsonData, _ := json.Marshal(loginData)
	req, _ := http.NewRequest("POST", "/api/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var response APIResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.False(t, response.Success)
	assert.Equal(t, "Credenciales inválidas", response.Message)
}

// TestLoginWithEmail - Test de login usando email
func TestLoginWithEmail(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	r := setupTestRouter()

	// Registrar usuario
	registerData := RegisterRequest{
		Username:        "testuser",
		Email:           "test@example.com",
		Password:        "password123",
		ConfirmPassword: "password123",
	}

	jsonData, _ := json.Marshal(registerData)
	req, _ := http.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	// Hacer login con email
	loginData := LoginRequest{
		Username: "test@example.com",
		Password: "password123",
	}

	jsonLoginData, _ := json.Marshal(loginData)
	req2, _ := http.NewRequest("POST", "/api/login", bytes.NewBuffer(jsonLoginData))
	req2.Header.Set("Content-Type", "application/json")

	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)

	var response APIResponse
	json.Unmarshal(w2.Body.Bytes(), &response)
	assert.True(t, response.Success)
}

// TestInvalidJSON - Test de JSON inválido
func TestInvalidJSON(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	r := setupTestRouter()

	// Enviar JSON inválido
	req, _ := http.NewRequest("POST", "/api/register", bytes.NewBufferString(`{"invalid": json}`))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response APIResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.False(t, response.Success)
	assert.Equal(t, "Datos de entrada inválidos", response.Message)
}
