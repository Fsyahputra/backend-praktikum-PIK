package repo

import (
	"context"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/db"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/entities"
	"github.com/matoous/go-nanoid/v2"
)

type NilaiRepo interface {
	GetByMahasiswaIdAndPraktikumId(ctx context.Context, mahasiswaId, praktikumId string) ([]*entities.Nilai, error)
	GetByMahasiswaId(ctx context.Context, mahasiswaId string) ([]*entities.Nilai, error)
	GetByMahasiswaIdAndSoalID(ctx context.Context, mahasiswaId, soalId string) (*entities.Nilai, error)
	GetByMahasiswaNIMAndSoalID(ctx context.Context, soalId, nimId string) (*entities.Nilai, error)
	UpdateNilai(ctx context.Context, n *entities.Nilai) (string, error)
	Save(ctx context.Context, n *entities.Nilai) (string, error)
}

func scoreToEntities(scores db.Nilai) *entities.Nilai {
	return &entities.Nilai{
		SoalId:      scores.SoalID,
		MahasiswaId: scores.MahasiswaID,
		Nilai:       int(scores.Nilai),
	}
}

func (ndb *NilaiPg) generateId() string {
	id, _ := gonanoid.New()
	return id
}

func (ndb *NilaiPg) GetByMahasiswaId(ctx context.Context, mahasiswaId string) ([]*entities.Nilai, error) {
	scores, err := ndb.GetNilaiByMahasiswaID(ctx, mahasiswaId)
	if err != nil {
		return nil, err
	}
	entitiesScores := make([]*entities.Nilai, len(scores))
	for _, score := range scores {
		entitiesScores = append(entitiesScores, scoreToEntities(score))
	}
	return entitiesScores, nil
}

func (ndb *NilaiPg) GetByMahasiswaIdAndSoalID(ctx context.Context, mahasiswaId, soalId string) (*entities.Nilai, error) {
	args := db.GetNilaiByMahasiswaAndSoalIDParams{
		MahasiswaID: mahasiswaId,
		SoalID:      soalId,
	}
	score, err := ndb.GetNilaiByMahasiswaAndSoalID(ctx, args)
	if err != nil {
		return nil, err
	}
	return scoreToEntities(score), nil
}

func (ndb *NilaiPg) UpdateNilai(ctx context.Context, n *entities.Nilai) (string, error) {
	args := db.UpdateScoreByMahasiswaAndSoalIDParams{
		Nilai:       int32(n.Nilai),
		MahasiswaID: n.MahasiswaId,
		SoalID:      n.SoalId,
	}
	id, err := ndb.UpdateScoreByMahasiswaAndSoalID(ctx, args)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (ndb *NilaiPg) Save(ctx context.Context, n *entities.Nilai) (string, error) {
	id := ndb.generateId()
	saveParams := db.InsertNilaiParams{
		ID:          id,
		MahasiswaID: n.MahasiswaId,
		SoalID:      n.SoalId,
		Nilai:       int32(n.Nilai),
	}
	savedId, err := ndb.InsertNilai(ctx, saveParams)
	if err != nil {
		return "", err
	}

	return savedId, nil
}

func (ndb *NilaiPg) GetByMahasiswaNIMAndSoalID(ctx context.Context, soalId, nimId string) (*entities.Nilai, error) {
	args := db.GetNilaiByNIMAndSoalIDDBParams{
		Nim:    nimId,
		SoalID: soalId,
	}
	score, err := ndb.GetNilaiByNIMAndSoalIDDB(ctx, args)
	if err != nil {
		return nil, err
	}
	return scoreToEntities(score), nil
}

func (ndb *NilaiPg) GetByMahasiswaIdAndPraktikumId(ctx context.Context, mahasiswaId, praktikumId string) ([]*entities.Nilai, error) {
	args := db.GetByMahasiswaIdAndPraktikumIdDBParams{
		MahasiswaID: mahasiswaId,
		IDPraktikum: praktikumId,
	}
	scores, err := ndb.GetByMahasiswaIdAndPraktikumIdDB(ctx, args)
	if err != nil {
		return nil, err
	}

	entitiesScores := make([]*entities.Nilai, len(scores))
	for i, score := range scores {
		score := &entities.Nilai{
			SoalId:      score.SoalID,
			MahasiswaId: score.MahasiswaID,
			Nilai:       int(score.Nilai),
		}
		entitiesScores[i] = score
	}
	return entitiesScores, nil
}
