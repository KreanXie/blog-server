package router

import (
	"blog-server/pkg/handler"
	"fmt"

	"github.com/gin-gonic/gin"
)

var r *gin.Engine

func init() {
	r = gin.New()
}

func InitRouter() error {
	r.GET("/health", handler.Health)

	return nil
}

func Run() {
	if err := r.Run(":8080"); err != nil {
		fmt.Println(err)
	}
}
