package interactor

import "github.com/Fsyahputra/backend-praktikum-PIK/internal/repo"

type AppInteractor struct {
	AccountMgmt  AccountMgmt
	Scoring      Scoring
	PracticeMgmt PracticeMgmt
	ExerciseMgmt ExerciseMgmt
}

func NewInteractor(repo *repo.AppRepo) *AppInteractor {
	return &AppInteractor{
		AccountMgmt: AccountMgmt{repo.Mahasiswa},
		Scoring: Scoring{
			Nrepo: repo.Nilai,
			Mrepo: repo.Mahasiswa,
			Srepo: repo.Soal,
		},
		PracticeMgmt: PracticeMgmt{repo.Praktikum},
		ExerciseMgmt: ExerciseMgmt{repo.Soal},
	}
}
