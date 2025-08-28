package entities

import (
	"log"

	"golang.org/x/crypto/bcrypt"
)

type Mahasiswa struct {
	Nama     string `json:"nama"`
	NIM      string `json:"nim"`
	Password string `json:"password"`
}

func generateHashedPasword(password string) (string, error) {
	bytePassword := []byte(password)
	hashedBytePassword, err := bcrypt.GenerateFromPassword(bytePassword, bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("errors", err)
		return "", err
	}
	hashedStringPassword := string(hashedBytePassword)
	return hashedStringPassword, nil
}

func (m *Mahasiswa) HashPassword() error {
	hashedStringPassword, err := generateHashedPasword(m.Password)
	if err != nil {
		return err
	}
	m.Password = hashedStringPassword
	return nil
}

func (m *Mahasiswa) Login(password string) (bool, error) {
	hashedPasswordByte := []byte(m.Password)
	passwordByte := []byte(password)
	err := bcrypt.CompareHashAndPassword(hashedPasswordByte, passwordByte)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (m *Mahasiswa) ResetPassword(newPassword string) error {
	hashedPassword, err := generateHashedPasword(newPassword)
	if err != nil {
		return err
	}
	m.Password = hashedPassword
	return nil
}
