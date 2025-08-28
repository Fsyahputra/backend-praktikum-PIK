package interactor

import (
	"context"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/entities"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/repo"
)

type AccountMgmt struct {
	MhsRepo repo.MahasiswaRepo
}

type LoginError struct {
	message string
}

type LoginPayload struct {
	NIM      string `json:"nim"`
	Password string `json:"password"`
}

type RegisterPayload struct {
	*entities.Mahasiswa
}

type ResetPayload struct {
	NIM         string `json:"nim"`
	NewPassword string `json:"new_password"`
}

type GetMahasiswaByNimPayload struct {
	NIM string `json:"NIM"`
}

func (l LoginError) Error() string {
	return l.message
}

func (mi *AccountMgmt) GetMahasiswaByNim(ctx context.Context, p *GetMahasiswaByNimPayload) (*entities.Mahasiswa, error) {
	mhs, err := mi.MhsRepo.GetByNIM(ctx, p.NIM)
	if err != nil {
		return nil, err
	}
	return mhs, nil
}

func (mi *AccountMgmt) Login(ctx context.Context, p *LoginPayload) error {
	mhs, err := mi.MhsRepo.GetByNIM(ctx, p.NIM)
	if err != nil {
		return err
	}
	isValid, err := mhs.Login(p.Password)
	if err != nil {
		return err
	}
	if !isValid {
		return LoginError{"Pasword Salah"}
	}
	return nil
}

func (mi *AccountMgmt) Register(ctx context.Context, mhs *RegisterPayload) (string, error) {

	mahasiswa := &entities.Mahasiswa{
		NIM:      mhs.NIM,
		Password: mhs.Password,
		Nama:     mhs.Nama,
	}
	err := mahasiswa.HashPassword()

	id, err := mi.MhsRepo.Save(ctx, mahasiswa)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (mi *AccountMgmt) ResetPassword(ctx context.Context, p *ResetPayload) (string, error) {
	mhs, err := mi.MhsRepo.GetByNIM(ctx, p.NIM)
	if err != nil {
		return "", err
	}
	if err := mhs.ResetPassword(p.NewPassword); err != nil {
		return "", err
	}
	id, err := mi.MhsRepo.ResetPassword(ctx, mhs)
	if err != nil {
		return "", err
	}
	return id, nil
}
