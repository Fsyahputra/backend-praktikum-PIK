package entities

type Praktikum struct {
	JudulPraktikum   string
	Deskripsi        string
	TanggalPraktikum string
}

func NewPraktikum(judulPraktikum, deskripsi, tanggalPraktikum string) *Praktikum {
	return &Praktikum{
		JudulPraktikum:   judulPraktikum,
		Deskripsi:        deskripsi,
		TanggalPraktikum: tanggalPraktikum,
	}
}
