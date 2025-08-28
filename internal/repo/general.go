package repo

import (
	"fmt"
	"log"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/db"
	gonanoid "github.com/matoous/go-nanoid/v2"
)

type AppRepo struct {
	Mahasiswa MahasiswaRepo
	Praktikum PraktikumRepo
	Soal      SoalRepo
	Nilai     NilaiRepo
}

func NewAppRepo(db *db.Queries) *AppRepo {
	return &AppRepo{
		Mahasiswa: &MahasiswaPg{db},
		Praktikum: &PraktikumPg{db},
		Soal:      &SoalPg{db},
		Nilai:     &NilaiPg{db},
	}
}

type MahasiswaPg struct {
	*db.Queries
}

type PraktikumPg struct {
	*db.Queries
}

type SoalPg struct {
	*db.Queries
}

type NilaiPg struct {
	*db.Queries
}

func GenerateId(prefix string) string {
	id, err := gonanoid.New()
	if err != nil {
		log.Fatalf("Error Creating id for %s", prefix)
	}
	generatedId := fmt.Sprintf("%s-%s", prefix, id)
	return generatedId
}

func generateId() string {
	id, _ := gonanoid.New()
	return id
}
