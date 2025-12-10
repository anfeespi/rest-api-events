package main

import (
	"fmt"
	"net/http"
	"rest-api-events/internal/database"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name" binding:"required,min=2"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type loginResponse struct {
	Token string `json:"token"`
}

// @Summary      Inicia sesión de un usuario
// @Description  Autentica al usuario con email y contraseña, y si es exitoso, devuelve un token JWT para futuras peticiones.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        credentials body loginRequest true "Credenciales del usuario (email y password)"
// @Success      200 {object} loginResponse
// @Failure      400 {object} gin.H "Solicitud JSON inválida"
// @Failure      401 {object} gin.H "Email o contraseña inválidos"
// @Failure      500 {object} gin.H "Error interno del servidor al buscar el usuario o generar el token"
// @Router       /api/v1/auth/login [post]
func (app *application) login(c *gin.Context) {
	var auth loginRequest

	if err := c.ShouldBindJSON(&auth); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existingUser, err := app.models.Users.GetByEmail(auth.Email)
	if existingUser == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong"})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(auth.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId": existingUser.Id,
		"expr":   time.Now().Add(time.Hour * 72).Unix(),
	})

	tokenString, err := token.SignedString([]byte(app.jwtSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong generating token"})
	}

	c.JSON(http.StatusOK, loginResponse{Token: tokenString})
}

// @Summary      Registra un nuevo usuario
// @Description  Crea un nuevo usuario en la base de datos, hashea la contraseña y devuelve los detalles del usuario creado.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        user body registerRequest true "Datos del nuevo usuario (email, password, name)"
// @Success      201 {object} database.User
// @Failure      400 {object} gin.H "Solicitud JSON inválida (ej. campos faltantes)"
// @Failure      500 {object} gin.H "Error interno del servidor al hashear la contraseña o insertar el usuario"
// @Router       /api/v1/auth/register [post]
func (app *application) registerUser(c *gin.Context) {
	var register registerRequest

	if err := c.ShouldBindJSON(&register); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(register.Password), bcrypt.DefaultCost)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong"})
	}

	register.Password = string(hashedPassword)
	user := database.User{
		Email:    register.Email,
		Password: register.Password,
		Name:     register.Name,
	}

	err = app.models.Users.Insert(&user)
	if err != nil {
		fmt.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create user"})
		return
	}

	c.JSON(http.StatusCreated, user)
}
