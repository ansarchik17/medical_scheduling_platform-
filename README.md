# Medical Scheduling Platform

## Overview

This project is a **microservices-based medical scheduling platform** built using Go (Golang) and PostgreSQL.
It consists of two independent services:

* **Doctor Service** — manages doctors
* **Appointment Service** — manages appointments

The system follows **Clean Architecture principles** and demonstrates **service-to-service communication via REST API**.

---

## Architecture

The project is structured using **Clean Architecture**:

```
Handler (HTTP layer)
    ↓
Usecase (Business logic)
    ↓
Repository (Data access)
    ↓
Database (PostgreSQL)
```

Each microservice is **independent** and has its own:

* database connection
* configuration
* HTTP server

---

## Microservices

### 1. Doctor Service

Responsible for managing doctor data.

#### Endpoints:

* `POST /doctors` — create doctor
* `GET /doctors/{id}` — get doctor by ID
* `GET /doctors` — list all doctors

#### Business Rules:

* `full_name` is required
* `email` is required
* `email` must be unique

---

### 2. Appointment Service

Responsible for managing appointments.

#### Endpoints:

* `POST /appointments` — create appointment
* `GET /appointments/{id}` — get appointment
* `GET /appointments` — list all appointments
* `PATCH /appointments/{id}/status` — update status

#### Business Rules:

* `title` is required
* `doctor_id` is required
* doctor must exist (validated via Doctor Service)
* status must be one of: `new`, `in_progress`, `done`
* transition from `done` → `new` is not allowed

---

## Service Communication

Appointment Service communicates with Doctor Service via HTTP:

```
GET http://localhost:8081/doctors/{id}
```

This ensures:

* loose coupling
* independent services
* no shared database

---

## Technologies Used

* Go (Golang)
* Gin (HTTP framework)
* PostgreSQL
* pgx (database driver)
* Viper (configuration management)

---

## Project Structure

```
assignment1/
│
├── doctor-service/
│   ├── cmd/
│   └── internal/
│       ├── app/
│       ├── config/
│       ├── db/
│       ├── models/
│       ├── repositories/
│       ├── usecase/
│       └── transport/http/
│
├── appointment-service/
│   ├── cmd/
│   └── internal/
│       ├── app/
│       ├── client/
│       ├── config/
│       ├── db/
│       ├── models/
│       ├── repositories/
│       ├── usecase/
│       └── transport/http/
```

---

## Running the Application

### Start Doctor Service

```
cd doctor-service
go run ./cmd/main.go
```

### Start Appointment Service

```
cd appointment-service
go run ./cmd/main.go
```

---

## Configuration

Each service has its own `.env` file.

### Example (appointment-service):

```
APPOINTMENT_APP_PORT=:8082
DB_CONNECTION_STRING=postgres://user:password@localhost:5432/dbname
DOCTOR_SERVICE_URL=http://localhost:8081
```

---

## Key Design Decisions

* **Microservices architecture** — services are independent and loosely coupled
* **Clean Architecture** — separation of concerns for maintainability
* **REST communication** — services interact via HTTP instead of shared DB
* **Validation in usecase layer** — business logic is centralized
* **Environment-based configuration** — flexible deployment

---

## Summary

This project demonstrates:

* building scalable microservices in Go
* proper separation of layers
* inter-service communication
* clean and maintainable architecture

---

## Author

Ansar Keles
