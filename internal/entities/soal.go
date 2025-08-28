package entities

import "encoding/json"

type Soal struct {
	PraktikumId    string          `json:"praktikumId"`
	JudulSoal      string          `json:"judulSoal"`
	Input          json.RawMessage `json:"input"`
	ExpectedOutput json.RawMessage `json:"expectedOutput"`
	DeskripsiSoal  string          `json:"deskripsiSoal"`
}

func NewSoal(input, expectedOutput json.RawMessage, deskripsiSoal, praktikumId, judulSoal string) *Soal {
	return &Soal{
		Input:          input,
		JudulSoal:      judulSoal,
		ExpectedOutput: expectedOutput,
		DeskripsiSoal:  deskripsiSoal,
		PraktikumId:    praktikumId,
	}
}

func (s *Soal) UpdateInput(input json.RawMessage) {
	s.Input = input
}

func (s *Soal) UpdateExpectedOutput(expectedOutput json.RawMessage) {
	s.ExpectedOutput = expectedOutput
}
