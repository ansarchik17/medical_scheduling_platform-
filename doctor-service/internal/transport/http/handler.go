package http

import (
	"doctor-service/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DoctorUsecase interface {
	CreateDoctor(models.Doctor) error
	GetDoctor(string) (models.Doctor, error)
	GetAllDoctors() ([]models.Doctor, error)
}

type Handler struct {
	usecase DoctorUsecase
}

func NewHandler(usecase DoctorUsecase) *Handler {
	return &Handler{usecase: usecase}
}

func (handler *Handler) Register(r *gin.Engine) {
	r.POST("/doctors", handler.Create)
	r.GET("/doctors/:id", handler.Get)
	r.GET("/doctors", handler.GetAll)
}

func (handler *Handler) Create(c *gin.Context) {
	var doctor models.Doctor

	if err := c.ShouldBindJSON(&doctor); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	err := handler.usecase.CreateDoctor(doctor)
	if err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": doctor.ID})
}

func (handler *Handler) Get(c *gin.Context) {
	id := c.Param("id")

	doctor, err := handler.usecase.GetDoctor(id)
	if err != nil {
		c.JSON(http.StatusNotFound, err.Error())
		return
	}

	c.JSON(http.StatusOK, doctor)
}

func (handler *Handler) GetAll(c *gin.Context) {
	doctors, err := handler.usecase.GetAllDoctors()
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, doctors)
}
