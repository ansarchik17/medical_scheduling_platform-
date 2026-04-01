package app

import (
	"log"

	"doctor-service/internal/config"
	"doctor-service/internal/db"
	"doctor-service/internal/repositories"
	"doctor-service/internal/transport/http"
	"doctor-service/internal/usecase"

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

	// 🔥 3. Build layers
	repo := repositories.NewDoctorRepository(dbConn)
	uc := usecase.NewDoctorUsecase(repo)
	handler := http.NewHandler(uc)

	// 🔥 4. Setup Gin
	r := gin.Default()

	handler.Register(r)

	// 🔥 5. Run server
	r.Run(cfg.DoctorAppPort) // используем из .env
}
