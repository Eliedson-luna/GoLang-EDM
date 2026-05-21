package controller

import (
	"net/http"
	"simpleged/model"
	"simpleged/usecase"
	"time"

	"github.com/gin-gonic/gin"
)

type FileController struct {
	fileUsecase usecase.FileUsecase
}

func NewFileController(usecase usecase.FileUsecase) FileController {
	return FileController{fileUsecase: usecase}
}

func (f *FileController) GetFiles(ctx *gin.Context) {
	files := []model.File{
		{
			ID:           1,
			Name:         "relatorio_q1",
			OriginalName: "Relatório Q1 2024.pdf",
			Size:         204800,
			MimeType:     "application/pdf",
			IsLocked:     false,
			StoragePath:  "/storage/docs/relatorio_q1.pdf",
			UploadedBy:   1,
			ExtensionID:  1,
			CreatedAt:    time.Date(2024, 1, 10, 9, 0, 0, 0, time.UTC),
			LastModified: time.Date(2024, 1, 10, 9, 0, 0, 0, time.UTC),
		},
		{
			ID:           2,
			Name:         "foto_perfil",
			OriginalName: "foto_perfil.png",
			Size:         51200,
			MimeType:     "image/png",
			IsLocked:     true,
			StoragePath:  "/storage/images/foto_perfil.png",
			UploadedBy:   2,
			ExtensionID:  2,
			CreatedAt:    time.Date(2024, 2, 5, 14, 30, 0, 0, time.UTC),
			LastModified: time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC),
		},
		{
			ID:           3,
			Name:         "contrato_servico",
			OriginalName: "Contrato de Serviço.docx",
			Size:         102400,
			MimeType:     "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			IsLocked:     true,
			StoragePath:  "/storage/docs/contrato_servico.docx",
			UploadedBy:   1,
			ExtensionID:  3,
			CreatedAt:    time.Date(2024, 3, 15, 8, 0, 0, 0, time.UTC),
			LastModified: time.Date(2024, 3, 20, 16, 45, 0, 0, time.UTC),
		},
	}

	ctx.JSON(http.StatusOK, files)

}
