package usecase

import (
	"doctor-service/internal/models"
	"errors"

	"github.com/google/uuid"
)

type DoctorRepo interface {
	Create(models.Doctor) error
	GetByID(string) (models.Doctor, error)
	GetAll() ([]models.Doctor, error)
	GetByEmail(string) (models.Doctor, error)
}

type DoctorUsecase struct {
	repo DoctorRepo
}

func NewDoctorUsecase(repo DoctorRepo) *DoctorUsecase {
	return &DoctorUsecase{repo: repo}
}

func (usecase *DoctorUsecase) CreateDoctor(doctor models.Doctor) error {
	if doctor.FullName == "" {
		return errors.New("full_name is required")
	}

	if doctor.Email == "" {
		return errors.New("email is required")
	}

	_, err := usecase.repo.GetByEmail(doctor.Email)
	if err == nil {
		return errors.New("email already exists")
	}
	doctor.ID = uuid.New().String()

	return usecase.repo.Create(doctor)
}

func (usecase *DoctorUsecase) GetDoctor(id string) (models.Doctor, error) {
	if id == "" {
		return models.Doctor{}, errors.New("id required")
	}

	return usecase.repo.GetByID(id)
}

func (usecase *DoctorUsecase) GetAllDoctors() ([]models.Doctor, error) {
	return usecase.repo.GetAll()
}
