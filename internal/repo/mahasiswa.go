package repo

import (
	"context"
	"log"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/db"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/entities"
)

type MahasiswaRepo interface {
	GetById(ctx context.Context, id string) (*entities.Mahasiswa, error)
	GetByNIM(ctx context.Context, NIM string) (*entities.Mahasiswa, error)
	GetIdByNIM(ctx context.Context, NIM string) (string, error)
	Save(ctx context.Context, mhs *entities.Mahasiswa) (string, error)
	ResetPassword(ctx context.Context, mhs *entities.Mahasiswa) (string, error)
}

func NewMahasiswPg(db *db.Queries) *MahasiswaPg {
	return &MahasiswaPg{
		Queries: db,
	}
}

func createEntityFromRow(nama, nim, password string) *entities.Mahasiswa {
	return &entities.Mahasiswa{
		Nama:     nama,
		NIM:      nim,
		Password: password,
	}
}
func (mdb *MahasiswaPg) saveMahasiswa(ctx context.Context, m *entities.Mahasiswa) (string, error) {
	id := GenerateId("MahasiswaPg")
	mahasiswa := db.RegisterMahasiswaParams{
		ID:       id,
		Nama:     m.Nama,
		Nim:      m.NIM,
		Password: m.Password,
	}
	savedId, err := mdb.RegisterMahasiswa(ctx, mahasiswa)
	if err != nil {
		log.Fatalf("Gagal menyimpan MahasiswaPg dengan ID %s", id)
		return "", err
	}
	return savedId, nil
}

func (mdb *MahasiswaPg) generateId(mhs *entities.Mahasiswa) string {
	id := GenerateId(mhs.NIM)
	return id
}

func (mdb *MahasiswaPg) Save(ctx context.Context, mhs *entities.Mahasiswa) (string, error) {
	id := mdb.generateId(mhs)
	mhsDb := db.RegisterMahasiswaParams{
		ID:       id,
		Nama:     mhs.Nama,
		Nim:      mhs.NIM,
		Password: mhs.Password,
	}
	savedId, err := mdb.RegisterMahasiswa(ctx, mhsDb)
	if err != nil {
		return "", err
	}
	return savedId, nil
}

func (mdb *MahasiswaPg) GetById(ctx context.Context, id string) (*entities.Mahasiswa, error) {
	mhsDb, err := mdb.GetMahasiswaByID(ctx, id)
	if err != nil {
		return nil, err
	}
	mhs := &entities.Mahasiswa{
		Nama:     mhsDb.Nama,
		NIM:      mhsDb.Nim,
		Password: "",
	}
	return mhs, nil
}

func (mdb *MahasiswaPg) GetByNIM(ctx context.Context, NIM string) (*entities.Mahasiswa, error) {
	mhsDb, err := mdb.GetMahasiswaByNIM(ctx, NIM)
	if err != nil {

		return nil, err
	}
	mhs := createEntityFromRow(mhsDb.Nama, mhsDb.Nim, mhsDb.Password)
	return mhs, nil
}

func (mdb *MahasiswaPg) ResetPassword(ctx context.Context, mhs *entities.Mahasiswa) (string, error) {
	id, err := mdb.ResetPasswordByNIM(ctx, db.ResetPasswordByNIMParams{
		Password: mhs.Password,
		Nim:      mhs.NIM,
	})
	if err != nil {
		return "", err
	}

	return id, nil
}

func (mdb *MahasiswaPg) GetIdByNIM(ctx context.Context, NIM string) (string, error) {
	mhsDb, err := mdb.GetMahasiswaByNIM(ctx, NIM)
	if err != nil {
		return "", err
	}
	return mhsDb.ID, nil
}
