package router

import (
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/handler"
	"github.com/go-chi/chi/v5"
)

type Routes struct {
	Handler *handler.WebApp
	Router  chi.Router
}

func (rs *Routes) NewMahasiswaRoutes() {
	rs.Router.Route("/mahasiswa", func(r chi.Router) {
		r.Post("/", rs.Handler.RegisterMahasiswa)
		r.Post("/login", rs.Handler.Login)
		r.Post("/ResetPassword", rs.Handler.ResetPassword)
		r.Get("/", rs.Handler.GetByNim)
		r.With(rs.Handler.AuthMiddleware).Get("/TestAuth", handler.AuthTestHandler)
	})

}

func (rs *Routes) NewSoalRoutes() {
	rs.Router.Route("/soal", func(r chi.Router) {
		r.Post("/", rs.Handler.RegisterSoal)
		r.Get("/{soalId}", rs.Handler.GetSoalById)
		r.Put("/", rs.Handler.UpdateInput)
	})
}

func (rs *Routes) NewPraktikumRoutes() {
	rs.Router.Route("/praktikum", func(r chi.Router) {
		r.Post("/", rs.Handler.RegisterPraktikum)
	})
}

func (rs *Routes) NewNilaiRoutes() {
	rs.Router.Route("/nilai", func(r chi.Router) {
		r.With(rs.Handler.AuthMiddleware).Get("/soal/{soalId}", rs.Handler.GetSoalById)
		r.With(rs.Handler.AuthMiddleware).Get("/{praktikumId}", rs.Handler.GetNilaiByPraktikumId)
		r.With(rs.Handler.AuthMiddleware).Post("/", rs.Handler.ValidateAnswer)
	})
}
