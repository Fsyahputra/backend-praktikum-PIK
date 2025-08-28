package entities

type Nilai struct {
	SoalId      string
	MahasiswaId string
	Nilai       int
}

func NewNilai(soalId, mahasiswaId string, nilai int) *Nilai {
	return &Nilai{
		SoalId:      soalId,
		MahasiswaId: mahasiswaId,
		Nilai:       nilai,
	}
}

func (n *Nilai) UpdateScore(newScore int) {
	n.Nilai = newScore
}
