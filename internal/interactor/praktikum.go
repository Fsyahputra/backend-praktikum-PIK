package interactor

import (
	"context"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/entities"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/repo"
)

type PracticeMgmt struct {
	pRepo repo.PraktikumRepo
}

type RegisterPraktikumPayload struct {
	JudulPraktikum   string `json:"judul_praktikum"`
	Deskripsi        string `json:"deskripsi"`
	TanggalPraktikum string `json:"tanggal_praktikum"`
}

func (p *PracticeMgmt) Register(ctx context.Context, pl *RegisterPraktikumPayload) (string, error) {
	praktikum := &entities.Praktikum{
		JudulPraktikum:   pl.JudulPraktikum,
		Deskripsi:        pl.Deskripsi,
		TanggalPraktikum: pl.TanggalPraktikum,
	}
	return p.pRepo.Save(ctx, praktikum)
}
