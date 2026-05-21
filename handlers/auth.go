package handlers

import (
	"GoUsina/config"
	"GoUsina/models"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type loginInput struct {
	Email string `json:"email" binding:"required"`
	Senha string `json:"senha" binding:"required"`
}

// @Summary     Login
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       body  body      loginInput  true  "Credenciais"
// @Success     200   {object}  map[string]string
// @Failure     400   {object}  map[string]string
// @Failure     401   {object}  map[string]string
// @Router      /login [post]
func Login(c *gin.Context) {
	var input loginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	loginValue := strings.TrimSpace(input.Email)
	var usuario models.SolarUsuario
	if err := config.DB.
		Where("email = ? OR usuario = ?", loginValue, loginValue).
		First(&usuario).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"erro": "credenciais invalidas"})
		return
	}

	if !senhaConfere(usuario.Senha, input.Senha) {
		c.JSON(http.StatusUnauthorized, gin.H{"erro": "credenciais invalidas"})
		return
	}

	role := roleFromTipo(usuario.Tipo)
	var localColetaID *int
	if role != "admin" {
		var permissao models.SolarUsuarioLocalColetaPermissao
		if err := config.DB.Where("usuario_id = ?", usuario.ID).First(&permissao).Error; err == nil {
			localColetaID = permissao.LocalColetaID
		}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":              usuario.ID,
		"role":            role,
		"local_coleta_id": localColetaID,
		"exp":             time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenStr, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"erro": "erro ao gerar token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenStr, "role": role, "local_coleta_id": localColetaID})
}

func senhaConfere(hashOuTexto, senha string) bool {
	if hashOuTexto == senha {
		return true
	}

	if strings.HasPrefix(hashOuTexto, "$2a$") || strings.HasPrefix(hashOuTexto, "$2b$") || strings.HasPrefix(hashOuTexto, "$2y$") {
		return bcrypt.CompareHashAndPassword([]byte(hashOuTexto), []byte(senha)) == nil
	}

	return false
}
