package interactor

import (
	"context"
	"encoding/json"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/entities"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/repo"
)

type ExerciseMgmt struct {
	sRepo repo.SoalRepo
}

type GetSoalByIdPayload struct {
	SoalId string `json:"soalId"`
}

type RegisterSoalPayload struct {
	*entities.Soal
}

type UpdateInputPyload struct {
	SoalId         string          `json:"soalId"`
	Input          json.RawMessage `json:"Input"`
	ExpectedOutput json.RawMessage `json:"ExpectedOutput"`
}

func (e *ExerciseMgmt) GetSoalById(ctx context.Context, soalId string) (*entities.Soal, error) {
	soal, err := e.sRepo.GetById(ctx, soalId)
	if err != nil {
		return nil, err
	}
	return soal, nil
}

func (e *ExerciseMgmt) RegisterSoal(ctx context.Context, soal *entities.Soal) (string, error) {
	id, err := e.sRepo.Save(ctx, soal)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (e *ExerciseMgmt) UpdateInput(ctx context.Context, p *UpdateInputPyload) (string, error) {
	soal, err := e.sRepo.GetById(ctx, p.SoalId)
	if err != nil {
		return "", err
	}

	if p.Input != nil {
		soal.UpdateInput(p.Input)
	}
	if p.ExpectedOutput != nil {
		soal.UpdateExpectedOutput(p.ExpectedOutput)
	}
	id, err := e.sRepo.UpdateInput(ctx, soal, p.SoalId)
	if err != nil {
		return "", nil
	}
	return id, nil
}
