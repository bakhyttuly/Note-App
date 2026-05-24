package routes

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSetupRoutesDoesNotPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	SetupRoutes(router)
}
