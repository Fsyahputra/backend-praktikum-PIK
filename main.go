package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/Conf"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/app"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/db"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/handler"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/interactor"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/repo"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/router"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error")
	}
	conn, err := sql.Open("postgres", os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal("error")
	}
	queries := db.New(conn)

	AppRepo := repo.NewAppRepo(queries)
	AppInteractor := interactor.NewInteractor(AppRepo)
	Features := &app.Features{
		AccountMgmt:  &AppInteractor.AccountMgmt,
		Scoring:      &AppInteractor.Scoring,
		ExerciseMgmt: &AppInteractor.ExerciseMgmt,
		PracticeMgmt: &AppInteractor.PracticeMgmt,
	}
	App := app.NewApp(Features)
	Auth := Conf.Auth{
		AccesKey:   os.Getenv("ACCESS_TOKEN_SECRET"),
		RefreshKey: os.Getenv("REFRESH_TOKEN_SECRET"),
		ExpireTime: time.Now().Add(time.Hour * 1),
	}
	Token := handler.JwtTokenImpl{AuthConf: Auth}
	WebApp := handler.WebApp{
		App:   App,
		Token: &Token,
	}
	r := chi.NewRouter()

	Route := router.Routes{
		Handler: &WebApp,
		Router:  r,
	}

	Route.NewMahasiswaRoutes()
	Route.NewPraktikumRoutes()
	Route.NewSoalRoutes()
	Route.NewNilaiRoutes()
	log.Println("server jalan di :8080")
	err = http.ListenAndServe(":8080", Route.Router)
	if err != nil {
		log.Fatal(err)
	}
}
