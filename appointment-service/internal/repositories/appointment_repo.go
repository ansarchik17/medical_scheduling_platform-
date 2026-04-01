package repositories

import (
	"appointment-service/internal/models"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AppointmentRepository struct {
	db *pgxpool.Pool
}

func NewAppointmentRepository(db *pgxpool.Pool) *AppointmentRepository {
	return &AppointmentRepository{db: db}
}

func (repository *AppointmentRepository) Create(appointment models.Appointment) error {
	_, err := repository.db.Exec(context.Background(),
		`INSERT INTO appointments 
		(id, title, description, doctor_id, status, created_at, updated_at) 
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		appointment.ID, appointment.Title, appointment.Description, appointment.DoctorID, appointment.Status, appointment.CreatedAt, appointment.UpdatedAt,
	)
	return err
}

func (repository *AppointmentRepository) GetByID(id string) (models.Appointment, error) {
	var appointment models.Appointment

	err := repository.db.QueryRow(context.Background(),
		"SELECT id, title, description, doctor_id, status, created_at, updated_at FROM appointments WHERE id=$1",
		id,
	).Scan(&appointment.ID, &appointment.Title, &appointment.Description, &appointment.DoctorID, &appointment.Status, &appointment.CreatedAt, &appointment.UpdatedAt)

	return appointment, err
}

func (repository *AppointmentRepository) GetAll() ([]models.Appointment, error) {
	rows, err := repository.db.Query(context.Background(),
		`SELECT id, title, description, doctor_id, status, created_at, updated_at 
		 FROM appointments`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var appointments []models.Appointment

	for rows.Next() {
		var appointment models.Appointment
		if err := rows.Scan(
			&appointment.ID,
			&appointment.Title,
			&appointment.Description,
			&appointment.DoctorID,
			&appointment.Status,
			&appointment.CreatedAt,
			&appointment.UpdatedAt,
		); err != nil {
			return nil, err
		}
		appointments = append(appointments, appointment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return appointments, nil
}

func (repository *AppointmentRepository) UpdateStatus(id string, status models.Status) error {
	_, err := repository.db.Exec(context.Background(),
		"UPDATE appointments SET status=$1, updated_at=NOW() WHERE id=$2",
		status, id,
	)
	return err
}
