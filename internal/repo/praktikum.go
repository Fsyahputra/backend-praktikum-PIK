package repo

import (
	"context"
	"database/sql"
	"time"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/db"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/entities"
)

type PraktikumRepo interface {
	Save(ctx context.Context, praktikum *entities.Praktikum) (string, error)
}

func (pdb *PraktikumPg) Save(ctx context.Context, praktikum *entities.Praktikum) (string, error) {
	id := generateId()
	var tanggal time.Time
	parsedTanggal, err := time.Parse("2006-01-02", praktikum.TanggalPraktikum)
	if err != nil {
		tanggal = time.Now()
	}
	tanggal = parsedTanggal

	args := db.InsertPraktikumParams{
		ID:               id,
		JudulPraktikum:   praktikum.JudulPraktikum,
		Deskripsi:        praktikum.Deskripsi,
		TanggalPraktikum: sql.NullTime{Time: tanggal, Valid: true},
	}
	savedPraktikumId, err := pdb.InsertPraktikum(ctx, args)
	if err != nil {
		return "", err
	}
	return savedPraktikumId, nil
}
