package repositories

import (
	"context"
	"doctor-service/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DoctorRepository struct {
	db *pgxpool.Pool
}

func NewDoctorRepository(db *pgxpool.Pool) *DoctorRepository {
	return &DoctorRepository{db: db}
}

func (repository *DoctorRepository) Create(doctor models.Doctor) error {
	_, err := repository.db.Exec(context.Background(),
		"INSERT INTO doctors (id, full_name, specialization, email) VALUES ($1,$2,$3,$4)",
		doctor.ID, doctor.FullName, doctor.Specialization, doctor.Email,
	)
	return err
}

func (repository *DoctorRepository) GetByID(id string) (models.Doctor, error) {
	var doctor models.Doctor

	err := repository.db.QueryRow(context.Background(),
		"SELECT id, full_name, specialization, email FROM doctors WHERE id=$1",
		id,
	).Scan(&doctor.ID, &doctor.FullName, &doctor.Specialization, &doctor.Email)

	return doctor, err
}

func (r *DoctorRepository) GetAll() ([]models.Doctor, error) {
	rows, err := r.db.Query(context.Background(),
		"SELECT id, full_name, specialization, email FROM doctors")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var doctors []models.Doctor

	for rows.Next() {
		var doctor models.Doctor
		if err := rows.Scan(&doctor.ID, &doctor.FullName, &doctor.Specialization, &doctor.Email); err != nil {
			return nil, err
		}
		doctors = append(doctors, doctor)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return doctors, nil
}

func (repository *DoctorRepository) GetByEmail(email string) (models.Doctor, error) {
	var doctor models.Doctor

	err := repository.db.QueryRow(context.Background(),
		"SELECT id, full_name, specialization, email FROM doctors WHERE email=$1",
		email,
	).Scan(&doctor.ID, &doctor.FullName, &doctor.Specialization, &doctor.Email)

	return doctor, err
}
