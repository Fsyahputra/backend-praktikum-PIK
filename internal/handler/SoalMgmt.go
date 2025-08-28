package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/entities"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/interactor"
	myJson "github.com/Fsyahputra/backend-praktikum-PIK/internal/json"
	"github.com/go-chi/chi/v5"
)

func (h *WebApp) GetSoalById(w http.ResponseWriter, r *http.Request) {

	soalId := &interactor.GetSoalByIdPayload{}
	soalId.SoalId = chi.URLParam(r, "soalId")
	if soalId.SoalId == "" {
		_ = myJson.ResponseError(w, http.StatusBadRequest, "SoalId is required")
		return
	}

	if err := checkFieldExists(soalId.SoalId); err != nil {
		_ = myJson.ResponseError(w, http.StatusBadRequest, err.Error())
	}

	soal, err := h.App.Features.ExerciseMgmt.GetSoalById(r.Context(), soalId.SoalId)
	if err != nil {
		_ = myJson.ResponseError(w, http.StatusNotFound, "Soal not found")
		return
	}

	res := &myJson.DataResponse{
		Status: &myJson.Status{Status: "success"},
		Data:   &soal,
	}
	err = myJson.ResponseWithJson(w, http.StatusOK, res)
	if err != nil {
		_ = myJson.ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func isValidJson(s []byte) bool {
	var temp interface{}
	if err := json.Unmarshal(s, &temp); err != nil {
		return false
	}
	switch temp.(type) {
	case map[string]interface{}, []interface{}:
		return true
	default:

		return false
	}
}

func (h *WebApp) RegisterSoal(w http.ResponseWriter, r *http.Request) {
	payload := &interactor.RegisterSoalPayload{
		Soal: &entities.Soal{},
	}
	err := myJson.ReadJson(r, &payload)
	if err != nil {
		_ = myJson.ResponseError(w, http.StatusBadRequest, "Invalid payload")
		return
	}

	if !isValidJson(payload.Input) || !isValidJson(payload.ExpectedOutput) {
		_ = myJson.ResponseError(w, http.StatusBadRequest, "Expected Output Or Input Must Be Json Object")
		return
	}

	fields := []string{
		payload.JudulSoal,
		payload.DeskripsiSoal,
		string(payload.Input),
		string(payload.ExpectedOutput),
		payload.DeskripsiSoal,
	}
	if err := checkMultipleFieldExists(fields); err != nil {
		_ = myJson.ResponseError(w, http.StatusBadRequest, err.Error())
		return
	}

	soalEntities := &entities.Soal{
		PraktikumId:    payload.PraktikumId,
		JudulSoal:      payload.JudulSoal,
		Input:          payload.Input,
		ExpectedOutput: payload.ExpectedOutput,
		DeskripsiSoal:  payload.DeskripsiSoal,
	}

	id, err := h.App.Features.ExerciseMgmt.RegisterSoal(r.Context(), soalEntities)
	if err != nil {
		_ = myJson.ResponseError(w, http.StatusNotFound, "PraktikumId tidak ditemukan")
		return
	}
	res := &myJson.DataResponse{
		Status: &myJson.Status{Status: "success"},
		Data:   map[string]interface{}{"soalId": id},
	}

	_ = myJson.ResponseWithJson(w, http.StatusCreated, res)
}

func (h *WebApp) UpdateInput(w http.ResponseWriter, r *http.Request) {
	var p *interactor.UpdateInputPyload
	if err := myJson.ReadJson(r, &p); err != nil {
		_ = myJson.ResponseError(w, http.StatusBadRequest, "Invalid payload")
		return
	}

	if !isValidJson(p.Input) {
		p.Input = nil
	}

	if !isValidJson(p.ExpectedOutput) {
		p.ExpectedOutput = nil
	}

	if p.Input == nil && p.ExpectedOutput == nil {
		_ = myJson.ResponseError(w, http.StatusBadRequest, "Input or Expected is required")
		return
	}

	id, err := h.App.Features.ExerciseMgmt.UpdateInput(r.Context(), p)
	if err != nil {
		_ = myJson.ResponseError(w, http.StatusNotFound, "Soal Tidak Ditemukan")
		return
	}
	res := &myJson.DataResponse{
		Status: &myJson.Status{Status: "success"},
		Data:   map[string]interface{}{"soalId": id},
	}
	_ = myJson.ResponseWithJson(w, http.StatusOK, res)
}
