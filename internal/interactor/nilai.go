package interactor

import (
	"context"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/entities"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/repo"
)

type Scoring struct {
	Nrepo repo.NilaiRepo
	Mrepo repo.MahasiswaRepo
	Srepo repo.SoalRepo
}

type hasil struct {
	SoalId    string `json:"soal_id"`
	JudulSoal string `json:"judul_soal"`
	Nilai     int    `json:"nilai"`
}

type NilaiPraktikum struct {
	MahasiswaId string  `json:"mahasiswa_id"`
	PraktikumId string  `json:"praktikum_id"`
	Hasil       []hasil `json:"hasil"`
}

type AnswerValidationResult struct {
	NilaiId string
	Nilai   int
}

func (s *Scoring) createNewNilai(ctx context.Context, nilai int, mahasiswaId, soalId string) (string, error) {
	newN := entities.NewNilai(soalId, mahasiswaId, nilai)
	id, err := s.Nrepo.Save(ctx, newN)
	if err != nil {
		return "", err
	}
	return id, nil
}

type ValidateAnswerHandlerPayload struct {
	Answer bool   `json:"answer"`
	SoalId string `json:"soalId"`
}

type ValidateAnswerPayload struct {
	Answer bool
	NIM    string
	SoalId string
}

type GetNilaiByPraktikumIdHandlerPayload struct {
	PraktikumId string `json:"praktikum_id"`
}
type GetNilaiByPraktikumIdPayload struct {
	MahasiswaId string
	PraktikumId string
}

type GetNilaiByMahasiswaIdAndSoalIdPayload struct {
	MahasiswaId string
	SoalId      string
}

type GetNilaiByMahasiswaIdAndSoalIdHandlerPayload struct {
	SoalId string `json:"soal_id"`
}

type PraktikumNotFoundError struct {
	Message string
}

func (e *PraktikumNotFoundError) Error() string {
	return e.Message
}

type MahasiswaNotFoundError struct {
	Message string
}

func (e *MahasiswaNotFoundError) Error() string {
	return e.Message
}

type SoalNotFoundError struct {
	Message string
}

func (e *SoalNotFoundError) Error() string {
	return e.Message
}

type NilaiNotFoundError struct {
	Message string
}

func (e *NilaiNotFoundError) Error() string {
	return e.Message
}

func (s *Scoring) ValidateAnswer(ctx context.Context, p *ValidateAnswerPayload) (*AnswerValidationResult, error) {

	result := &AnswerValidationResult{}

	if p.Answer {
		result.Nilai = 10
	} else {
		result.Nilai = 0
	}

	if _, err := s.Mrepo.GetByNIM(ctx, p.NIM); err != nil {
		return nil, &MahasiswaNotFoundError{Message: "Mahasiswa Belum Terdaftar"}
	}
	mhsId, err := s.Mrepo.GetIdByNIM(ctx, p.NIM)
	if err != nil {
		return nil, &MahasiswaNotFoundError{Message: "Mahasiswa Belum Terdaftar"}
	}

	if _, err := s.Srepo.GetById(ctx, p.SoalId); err != nil {
		return nil, &SoalNotFoundError{Message: "Soal tidak ditemukan "}
	}

	n, err := s.Nrepo.GetByMahasiswaNIMAndSoalID(ctx, p.NIM, p.SoalId)

	if err != nil {
		id, err := s.createNewNilai(ctx, result.Nilai, mhsId, p.SoalId)
		if err != nil {
			return nil, err
		}
		result.NilaiId = id
		return result, nil
	}

	n.UpdateScore(result.Nilai)
	id, err := s.Nrepo.UpdateNilai(ctx, n)
	if err != nil {
		return nil, err
	}
	result.NilaiId = id
	return result, nil
}

func (s *Scoring) GetNilaiByPraktikumId(ctx context.Context, p *GetNilaiByPraktikumIdPayload) (*NilaiPraktikum, error) {
	if _, err := s.Mrepo.GetById(ctx, p.MahasiswaId); err != nil {
		return nil, &MahasiswaNotFoundError{Message: "Mahasiswa Belum Terdaftar"}
	}
	soals, err := s.Srepo.GetByPraktikumID(ctx, p.PraktikumId)
	if err != nil {
		return nil, &PraktikumNotFoundError{Message: "Praktikum tidak ditemukan "}
	}
	nilais, err := s.Nrepo.GetByMahasiswaIdAndPraktikumId(ctx, p.MahasiswaId, p.PraktikumId)
	if err != nil || len(nilais) == 0 {
		return nil, &NilaiNotFoundError{Message: "Nilai tidak ditemukan"}
	}
	for _, v := range nilais {
		if v == nil {
			return nil, &NilaiNotFoundError{Message: "Nilai tidak ditemukan"}
		}
	}

	minlen := len(soals)
	if minlen > len(nilais) {
		minlen = len(nilais)
	}
	pair := make([]struct {
		soal  *entities.Soal
		nilai *entities.Nilai
	}, minlen)

	for i := 0; i < minlen; i++ {
		pair[i] = struct {
			soal  *entities.Soal
			nilai *entities.Nilai
		}{soal: soals[i], nilai: nilais[i]}
	}
	hasilPraktikum := make([]hasil, 0)
	for _, v := range pair {
		hasilPraktikum = append(hasilPraktikum, hasil{
			SoalId:    v.nilai.SoalId,
			JudulSoal: v.soal.JudulSoal,
			Nilai:     v.nilai.Nilai,
		})
	}

	nilaiPraktikum := &NilaiPraktikum{
		MahasiswaId: p.MahasiswaId,
		PraktikumId: p.PraktikumId,
		Hasil:       hasilPraktikum,
	}
	return nilaiPraktikum, nil
}

func (s *Scoring) GetNilaiByMahasiswaIdAndSoalId(ctx context.Context, p *GetNilaiByMahasiswaIdAndSoalIdPayload) (*entities.Nilai, error) {
	if _, err := s.Mrepo.GetById(ctx, p.MahasiswaId); err != nil {
		return nil, err
	}

	if _, err := s.Srepo.GetById(ctx, p.SoalId); err != nil {
		return nil, err
	}

	nilai, err := s.Nrepo.GetByMahasiswaIdAndSoalID(ctx, p.MahasiswaId, p.SoalId)
	if err != nil {
		return nil, err
	}
	return nilai, nil
}
