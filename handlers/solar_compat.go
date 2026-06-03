package handlers

import (
	"GoUsina/config"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func unixMillisNow() int64 {
	return time.Now().UnixMilli()
}

func unixToTime(value int64) time.Time {
	switch {
	case value <= 0:
		return time.Time{}
	case value > 999999999999:
		return time.UnixMilli(value)
	case value > 9999999999:
		return time.UnixMilli(value)
	default:
		return time.Unix(value, 0)
	}
}

func normalizeUnix(value *int64) int64 {
	if value == nil {
		return 0
	}

	return *value
}

func stringOrFallback(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}

	return ""
}

func roleFromTipo(tipo *int) string {
	if tipo != nil && *tipo == 1 {
		return "admin"
	}

	return "user"
}

func currentRole(c *gin.Context) string {
	roleValue, _ := c.Get("role")
	role, _ := roleValue.(string)
	return role
}

func currentDatabaseName(c *gin.Context) string {
	value, _ := c.Get("db_name")
	name, _ := value.(string)
	return strings.TrimSpace(name)
}

func requestDB(c *gin.Context) *gorm.DB {
	if db := config.GetDatabase(currentDatabaseName(c)); db != nil {
		return db
	}
	return config.DB
}

func claimInt(value interface{}) *int {
	switch typed := value.(type) {
	case nil:
		return nil
	case int:
		v := typed
		return &v
	case int32:
		v := int(typed)
		return &v
	case int64:
		v := int(typed)
		return &v
	case float64:
		v := int(typed)
		return &v
	case string:
		if strings.TrimSpace(typed) == "" {
			return nil
		}
		parsed, err := strconv.Atoi(typed)
		if err != nil {
			return nil
		}
		return &parsed
	default:
		return nil
	}
}

func currentLocalColetaID(c *gin.Context) *int {
	value, _ := c.Get("local_coleta_id")
	return claimInt(value)
}

func scopedLocalColetaID(c *gin.Context, requested string) (*int, error) {
	if currentRole(c) != "admin" {
		localColetaID := currentLocalColetaID(c)
		if localColetaID == nil {
			return nil, errors.New("usuario sem usina vinculada")
		}
		return localColetaID, nil
	}

	if strings.TrimSpace(requested) == "" {
		return nil, nil
	}

	value, err := strconv.Atoi(strings.TrimSpace(requested))
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func canAccessLocalColeta(c *gin.Context, localColetaID *int) bool {
	if currentRole(c) == "admin" {
		return true
	}

	userLocal := currentLocalColetaID(c)
	if userLocal == nil || localColetaID == nil {
		return false
	}

	return *userLocal == *localColetaID
}
