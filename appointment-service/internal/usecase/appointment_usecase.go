package usecase

import (
	"appointment-service/internal/client"
	"appointment-service/internal/models"
	"appointment-service/internal/repositories"
	"errors"
	"time"

	"github.com/google/uuid"
)

type DoctorClient interface {
	CheckDoctor(id string) bool
}

type AppointmentUsecase struct {
	repo   repositories.AppointmentRepository
	client client.DoctorClient
}

func NewAppointmentUsecase(repo repositories.AppointmentRepository, client client.DoctorClient) *AppointmentUsecase {
	return &AppointmentUsecase{
		repo:   repo,
		client: client,
	}
}

func (usecase *AppointmentUsecase) Create(appointment models.Appointment) error {
	if appointment.Title == "" {
		return errors.New("title required")
	}

	if appointment.DoctorID == "" {
		return errors.New("doctor_id required")
	}

	// 🔥 ВАЖНО: проверка через другой сервис
	if !usecase.client.CheckDoctor(appointment.DoctorID) {
		return errors.New("doctor not found")
	}

	appointment.ID = uuid.New().String()
	appointment.Status = models.StatusNew
	appointment.CreatedAt = time.Now()
	appointment.UpdatedAt = time.Now()

	return usecase.repo.Create(appointment)
}

func (usecase *AppointmentUsecase) GetByID(id string) (models.Appointment, error) {
	if id == "" {
		return models.Appointment{}, errors.New("id required")
	}

	return usecase.repo.GetByID(id)
}

func (usecase *AppointmentUsecase) GetAll() ([]models.Appointment, error) {
	return usecase.repo.GetAll()
}

func (usecase *AppointmentUsecase) UpdateStatus(id string, newStatus models.Status) error {
	if id == "" {
		return errors.New("id required")
	}

	// 1. Получаем текущий appointment
	appointment, err := usecase.repo.GetByID(id)
	if err != nil {
		return err
	}

	// 2. Проверка допустимых статусов
	if newStatus != models.StatusNew &&
		newStatus != models.StatusInProgress &&
		newStatus != models.StatusDone {
		return errors.New("invalid status")
	}

	// 3. ❌ Запрещённый переход
	if appointment.Status == models.StatusDone && newStatus == models.StatusNew {
		return errors.New("cannot change status from done to new")
	}

	// 4. Обновляем
	return usecase.repo.UpdateStatus(id, newStatus)
}
