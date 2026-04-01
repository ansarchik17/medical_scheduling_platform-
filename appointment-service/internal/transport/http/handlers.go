package http

import (
	"appointment-service/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AppointmentUsecase interface {
	Create(models.Appointment) error
	GetByID(string) (models.Appointment, error)
	GetAll() ([]models.Appointment, error)
	UpdateStatus(string, models.Status) error
}

type Handler struct {
	usecase AppointmentUsecase
}

func NewHandler(usecase AppointmentUsecase) *Handler {
	return &Handler{usecase: usecase}
}

// 🔗 РЕГИСТРАЦИЯ
func (handler *Handler) Register(r *gin.Engine) {
	r.POST("/appointments", handler.Create)
	r.GET("/appointments/:id", handler.GetByID)
	r.GET("/appointments", handler.GetAll)
	r.PATCH("/appointments/:id/status", handler.UpdateStatus)
}

// 🔥 CREATE
func (handler *Handler) Create(c *gin.Context) {
	var a models.Appointment

	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	if err := handler.usecase.Create(a); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusCreated, "appointment created")
}

// 🔹 GET BY ID
func (handler *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")

	a, err := handler.usecase.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, err.Error())
		return
	}

	c.JSON(http.StatusOK, a)
}

// 🔹 GET ALL
func (handler *Handler) GetAll(c *gin.Context) {
	appointments, err := handler.usecase.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, appointments)
}

// 🔥 UPDATE STATUS
func (handler *Handler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Status models.Status `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	if err := handler.usecase.UpdateStatus(id, req.Status); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusOK, "status updated")
}
