package handler

import (
	"net/http"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/interactor"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/json"
	"github.com/go-chi/chi/v5"
)

func (h *WebApp) ValidateAnswer(w http.ResponseWriter, r *http.Request) {
	p := &interactor.ValidateAnswerHandlerPayload{}
	if err := json.ReadJson(r, &p); err != nil {
		_ = json.ResponseError(w, http.StatusBadRequest, "Invalid payload")
		return
	}

	if p.SoalId == "" {
		_ = json.ResponseError(w, http.StatusBadRequest, "SoalId required")
		return
	}
	NIM := r.Context().Value("NIM")
	nim, ok := NIM.(string)

	if !ok {
		_ = json.ResponseError(w, http.StatusBadRequest, "NIM is not a string")
		return
	}
	pyload := &interactor.ValidateAnswerPayload{
		Answer: p.Answer,
		NIM:    nim,
		SoalId: p.SoalId,
	}

	result, err := h.App.Features.Scoring.ValidateAnswer(r.Context(), pyload)
	if err != nil {
		_ = json.ResponseError(w, http.StatusNotFound, err.Error())
		return
	}
	res := &json.DataResponse{
		Status: &json.Status{Status: "success"},
		Data: &map[string]string{
			"nilaiId": result.NilaiId,
		},
	}
	_ = json.ResponseWithJson(w, http.StatusOK, res)
}

func (h *WebApp) GetNilaiByPraktikumId(w http.ResponseWriter, r *http.Request) {
	p := &interactor.GetNilaiByPraktikumIdHandlerPayload{}
	p.PraktikumId = chi.URLParam(r, "praktikumId")
	NIM := r.Context().Value("NIM")
	nim, ok := NIM.(string)
	if !ok {
		_ = json.ResponseError(w, http.StatusBadRequest, "NIM is not a string")
		return
	}
	id, err := h.App.Features.Scoring.Mrepo.GetIdByNIM(r.Context(), nim)
	pyload := &interactor.GetNilaiByPraktikumIdPayload{
		MahasiswaId: id,
		PraktikumId: p.PraktikumId,
	}
	result, err := h.App.Features.Scoring.GetNilaiByPraktikumId(r.Context(), pyload)
	if err != nil {
		_ = json.ResponseError(w, http.StatusNotFound, err.Error())
		return
	}
	res := &json.DataResponse{
		Status: &json.Status{Status: "success"},
		Data:   result,
	}
	_ = json.ResponseWithJson(w, http.StatusOK, res)
}

func (h *WebApp) GetNilaiByMahasiswaIdAndSoalId(w http.ResponseWriter, r *http.Request) {
	p := &interactor.GetNilaiByMahasiswaIdAndSoalIdHandlerPayload{}
	p.SoalId = chi.URLParam(r, "soalId")
	if p.SoalId == "" {
		_ = json.ResponseError(w, http.StatusBadRequest, "SoalId is required")
		return
	}
	NIM := r.Context().Value("NIM")
	nim, ok := NIM.(string)
	if !ok {
		_ = json.ResponseError(w, http.StatusBadRequest, "NIM is not a string")
		return
	}
	id, err := h.App.Features.Scoring.Mrepo.GetIdByNIM(r.Context(), nim)
	payload := &interactor.GetNilaiByMahasiswaIdAndSoalIdPayload{
		MahasiswaId: id,
		SoalId:      p.SoalId,
	}
	result, err := h.App.Features.Scoring.GetNilaiByMahasiswaIdAndSoalId(r.Context(), payload)
	if err != nil {
		_ = json.ResponseError(w, http.StatusInternalServerError, "Internal Server Error")
	}
	_ = json.ResponseWithJson(w, http.StatusOK, result)
}
