package handler

import (
	"blog-server/pkg/response"

	"github.com/gin-gonic/gin"
)

func Health(ctx *gin.Context) {
	ctx.JSON(200, response.Success(nil))
}
