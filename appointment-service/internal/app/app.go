package app

import (
	"log"

	"appointment-service/internal/client"
	"appointment-service/internal/config"
	"appointment-service/internal/db"
	"appointment-service/internal/repositories"
	"appointment-service/internal/transport/http"
	"appointment-service/internal/usecase"

	"github.com/gin-gonic/gin"
)

func Run() {
	// 🔥 1. Load config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("config error:", err)
	}

	// 🔥 2. Connect DB
	dbConn, err := db.ConnectDB(cfg.DBConnectionString)
	if err != nil {
		log.Fatal("db error:", err)
	}

	// 🔥 3. Create Doctor Client (HTTP)
	doctorClient := client.NewDoctorClient(cfg.DoctorServiceURL)

	// 🔥 4. Build layers
	repo := repositories.NewAppointmentRepository(dbConn)
	usecase := usecase.NewAppointmentUsecase(*repo, *doctorClient)
	handler := http.NewHandler(usecase)

	// 🔥 5. Setup Gin
	r := gin.Default()

	handler.Register(r)

	// 🔥 6. Run server
	if err := r.Run(cfg.AppointmentAppPort); err != nil {
		log.Fatal("server error:", err)
	}
}
