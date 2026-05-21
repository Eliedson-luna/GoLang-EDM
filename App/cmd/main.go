package main

import (
	"simpleged/controller"
	"simpleged/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()

	FileUsecase := usecase.NewFileUsecase()
	FileController := controller.NewFileController(FileUsecase)

	server.GET("/files", FileController.GetFiles)

	server.Run(":8050")
}
