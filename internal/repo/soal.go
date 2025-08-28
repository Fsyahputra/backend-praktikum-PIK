package repo

import (
	"context"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/db"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/entities"
)

type SoalRepo interface {
	GetById(ctx context.Context, soalId string) (*entities.Soal, error)
	GetByPraktikumID(ctx context.Context, praktikumId string) ([]*entities.Soal, error)
	Save(ctx context.Context, soal *entities.Soal) (string, error)
	UpdateInput(ctx context.Context, soal *entities.Soal, soalId string) (string, error)
}

func (sdb *SoalPg) GetById(ctx context.Context, soalId string) (*entities.Soal, error) {
	soal, err := sdb.GetByIDSoal(ctx, soalId)
	if err != nil {
		return nil, err
	}
	soalEntity := &entities.Soal{
		PraktikumId:    soal.IDPraktikum,
		Input:          soal.Input,
		ExpectedOutput: soal.ExpectedOutput,
		DeskripsiSoal:  soal.Deskripsi,
	}
	return soalEntity, nil
}
func (sdb *SoalPg) GetByPraktikumID(ctx context.Context, praktikumId string) ([]*entities.Soal, error) {
	soals, err := sdb.GetByPraktikumId(ctx, praktikumId)
	if err != nil {
		return nil, err
	}
	entitySoal := make([]*entities.Soal, len(soals))
	for i, soal := range soals {
		entitySoal[i] = &entities.Soal{
			PraktikumId:    soal.IDPraktikum,
			JudulSoal:      soal.JudulSoal,
			Input:          soal.Input,
			ExpectedOutput: soal.ExpectedOutput,
			DeskripsiSoal:  soal.Deskripsi,
		}
	}
	return entitySoal, nil
}

func (sdb *SoalPg) Save(ctx context.Context, soal *entities.Soal) (string, error) {
	id := generateId()
	args := db.InsertSoalParams{
		ID:             id,
		IDPraktikum:    soal.PraktikumId,
		JudulSoal:      soal.JudulSoal,
		Deskripsi:      soal.DeskripsiSoal,
		Input:          soal.Input,
		ExpectedOutput: soal.ExpectedOutput,
	}
	newSoalId, err := sdb.InsertSoal(ctx, args)
	if err != nil {
		return "", err
	}
	return newSoalId, nil
}

func (sdb *SoalPg) UpdateInput(ctx context.Context, soal *entities.Soal, soalId string) (string, error) {
	updatedSoal := db.UpdateInputDBParams{
		ID:             soalId,
		Input:          soal.Input,
		ExpectedOutput: soal.ExpectedOutput,
	}
	updatedSoalId, err := sdb.UpdateInputDB(ctx, updatedSoal)
	if err != nil {
		return "", nil
	}
	return updatedSoalId, nil
}
