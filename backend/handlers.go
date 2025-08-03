package main

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

// registerHandler maneja el registro de usuarios
func registerHandler(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "Datos de entrada inválidos",
			Error:   err.Error(),
		})
		return
	}

	// Validar que las contraseñas coincidan
	if req.Password != req.ConfirmPassword {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "Las contraseñas no coinciden",
		})
		return
	}

	// Validar longitud mínima de contraseña
	if len(req.Password) < 6 {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "La contraseña debe tener al menos 6 caracteres",
		})
		return
	}

	// Verificar si el usuario ya existe
	_, err := getUserByUsername(req.Username)
	if err == nil {
		c.JSON(http.StatusConflict, APIResponse{
			Success: false,
			Message: "El nombre de usuario ya existe",
		})
		return
	}

	// Verificar si el email ya existe
	_, err = getUserByEmail(req.Email)
	if err == nil {
		c.JSON(http.StatusConflict, APIResponse{
			Success: false,
			Message: "El email ya está registrado",
		})
		return
	}

	// Hash de la contraseña
	hashedPassword, err := hashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Message: "Error al procesar la contraseña",
		})
		return
	}

	// Crear el usuario
	err = createUser(req.Username, req.Email, hashedPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Message: "Error al crear el usuario",
		})
		return
	}

	c.JSON(http.StatusCreated, APIResponse{
		Success: true,
		Message: "Usuario registrado exitosamente",
	})
}

// loginHandler maneja el login de usuarios
func loginHandler(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "Datos de entrada inválidos",
			Error:   err.Error(),
		})
		return
	}

	// Buscar usuario por username o email
	var user *User
	var err error

	// Intentar buscar por username primero
	user, err = getUserByUsername(req.Username)
	if err != nil {
		// Si no se encuentra por username, intentar por email
		if err == sql.ErrNoRows {
			user, err = getUserByEmail(req.Username)
			if err != nil {
				c.JSON(http.StatusUnauthorized, APIResponse{
					Success: false,
					Message: "Credenciales inválidas",
				})
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, APIResponse{
				Success: false,
				Message: "Error interno del servidor",
			})
			return
		}
	}

	// Verificar contraseña
	if !checkPassword(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, APIResponse{
			Success: false,
			Message: "Credenciales inválidas",
		})
		return
	}

	// Generar token JWT
	token, err := generateToken(user.Username, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, APIResponse{
			Success: false,
			Message: "Error al generar el token",
		})
		return
	}

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: "Login exitoso",
		Data: LoginResponse{
			Token:    token,
			Username: user.Username,
			Message:  "Bienvenido " + user.Username,
		},
	})
}
