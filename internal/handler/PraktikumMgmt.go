package handler

import (
	"net/http"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/interactor"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/json"
)

func (h *WebApp) RegisterPraktikum(w http.ResponseWriter, r *http.Request) {
	p := &interactor.RegisterPraktikumPayload{}
	err := json.ReadJson(r, &p)
	if err != nil {
		_ = json.ResponseError(w, http.StatusBadRequest, "Invalid payload")
		return
	}
	fields := []string{
		p.TanggalPraktikum,
		p.JudulPraktikum,
		p.Deskripsi,
	}
	if err := checkMultipleFieldExists(fields); err != nil {
		_ = json.ResponseError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.App.Features.PracticeMgmt.Register(r.Context(), p)
	if err != nil {
		_ = json.ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}
	res := &json.DataResponse{
		Status: &json.Status{Status: "success"},
		Data: map[string]string{
			"praktikumId": id,
		},
	}
	_ = json.ResponseWithJson(w, http.StatusCreated, res)
}
