package app

import (
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/interactor"
)

type Features struct {
	AccountMgmt  *interactor.AccountMgmt
	Scoring      *interactor.Scoring
	ExerciseMgmt *interactor.ExerciseMgmt
	PracticeMgmt *interactor.PracticeMgmt
}

type App struct {
	Features *Features
}

func NewApp(features *Features) *App {
	return &App{
		Features: features,
	}
}
