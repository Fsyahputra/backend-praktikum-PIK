package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Fsyahputra/backend-praktikum-PIK/internal/Conf"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/app"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/entities"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/interactor"
	"github.com/Fsyahputra/backend-praktikum-PIK/internal/json"
	"github.com/golang-jwt/jwt/v5"
)

type TokenService interface {
	createToken(nim string) (string, error)
	validateToken(token string) (string, error)
}

type JwtTokenImpl struct {
	AuthConf Conf.Auth
}

func (j *JwtTokenImpl) createToken(nim string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": j.AuthConf.ExpireTime.Unix(),
		"iat": time.Now().Unix(),
		"NIM": nim,
	})
	tokenStr, err := token.SignedString([]byte(j.AuthConf.AccesKey))
	if err != nil {
		return "", nil
	}
	return tokenStr, nil
}

func checkFieldExists(fieldName string) error {
	if fieldName == "" {
		return errors.New("field is required")
	}
	return nil
}

func checkMultipleFieldExists(fields []string) error {
	for _, field := range fields {
		if err := checkFieldExists(field); err != nil {
			return err
		}
	}
	return nil
}

func (j *JwtTokenImpl) validateToken(token string) (string, error) {
	keyFunc := func(token *jwt.Token) (interface{}, error) {
		return []byte(j.AuthConf.AccesKey), nil
	}
	validatedToken, err := jwt.Parse(token, keyFunc)
	if err != nil {
		return "", err
	}
	claims, ok := validatedToken.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("invalid token")
	}
	NIM := claims["NIM"].(string)
	return NIM, nil
}

type WebApp struct {
	App   *app.App
	Token TokenService
}

func (h *WebApp) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			_ = json.ResponseError(w, http.StatusUnauthorized, "Authorization header required")
			return
		}
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 {
			_ = json.ResponseError(w, http.StatusUnauthorized, "Authorization header format is invalid")
			return
		}
		tokenString := parts[1]
		Nim, err := h.Token.validateToken(tokenString)
		if err != nil {
			_ = json.ResponseError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		p := &interactor.GetMahasiswaByNimPayload{NIM: Nim}

		if _, err = h.App.Features.AccountMgmt.GetMahasiswaByNim(r.Context(), p); err != nil {
			_ = json.ResponseError(w, http.StatusUnauthorized, "Unauthorized")
		}
		ctx := context.WithValue(r.Context(), "NIM", Nim)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func AuthTestHandler(w http.ResponseWriter, r *http.Request) {
	nimVal := r.Context().Value("NIM")
	nim, ok := nimVal.(string)
	if !ok {
		_ = json.ResponseError(w, http.StatusInternalServerError, "NIM isn't a string")
		return
	}
	if err := checkFieldExists(nim); err != nil {
		_ = json.ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}

	res := &json.DataResponse{
		Status: &json.Status{Status: "success"},
		Data:   map[string]string{"NIM": nim},
	}
	_ = json.ResponseWithJson(w, http.StatusOK, res)
}

func (h *WebApp) GetByNim(w http.ResponseWriter, r *http.Request) {
	var nimJson *interactor.GetMahasiswaByNimPayload
	err := json.ReadJson(r, &nimJson)
	if err != nil {
		_ = json.ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}
	mhs, err := h.App.Features.AccountMgmt.GetMahasiswaByNim(r.Context(), nimJson)
	if err != nil {
		_ = json.ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}
	res := &json.DataResponse{
		Status: &json.Status{Status: "success"},
		Data:   mhs,
	}
	_ = json.ResponseWithJson(w, http.StatusOK, res)
}

func (h *WebApp) RegisterMahasiswa(w http.ResponseWriter, r *http.Request) {
	mhs := &interactor.RegisterPayload{
		Mahasiswa: &entities.Mahasiswa{},
	}
	err := json.ReadJson(r, mhs)
	if err != nil {
		_ = json.ResponseError(w, http.StatusBadRequest, "Format Tidak Valid")
		return
	}
	field := []string{
		mhs.NIM,
		mhs.Nama,
		mhs.Password,
	}
	if err = checkMultipleFieldExists(field); err != nil {
		_ = json.ResponseError(w, http.StatusBadRequest, "Salah Satu Field Kurang")
		return
	}

	id, err := h.App.Features.AccountMgmt.Register(r.Context(), mhs)
	if err != nil {
		_ = json.ResponseError(w, http.StatusConflict, "NIM sudah Terdaftar")
		return
	}
	res := &json.DataResponse{
		Status: &json.Status{Status: "success"},
		Data:   map[string]string{"mahasiswaId": id},
	}
	err = json.ResponseWithJson(w, http.StatusCreated, res)
}

func (h *WebApp) Login(w http.ResponseWriter, r *http.Request) {
	loginInput := &interactor.LoginPayload{}
	err := json.ReadJson(r, &loginInput)
	if err != nil {
		_ = json.ResponseError(w, http.StatusBadRequest, "Format Tidak Valid")
		return
	}

	fields := []string{
		loginInput.NIM,
		loginInput.Password,
	}
	if err = checkMultipleFieldExists(fields); err != nil {
		_ = json.ResponseError(w, http.StatusBadRequest, "Salah Satu Field Kurang")
		return
	}
	err = h.App.Features.AccountMgmt.Login(r.Context(), loginInput)
	if err != nil {
		_ = json.ResponseError(w, http.StatusUnauthorized, "Password Salah")
		return
	}

	token, err := h.Token.createToken(loginInput.NIM)
	if err != nil {
		_ = json.ResponseError(w, http.StatusBadRequest, "Format Tidak Valid")
		panic("Failed To Create Token")
		return
	}
	res := &json.DataResponse{
		Status: &json.Status{Status: "success"},
		Data:   map[string]string{"token": token},
	}
	err = json.ResponseWithJson(w, http.StatusOK, res)
	return
}

func (h *WebApp) ResetPassword(w http.ResponseWriter, r *http.Request) {
	resetInput := &interactor.ResetPayload{}
	err := json.ReadJson(r, &resetInput)
	if err != nil {
		_ = json.ResponseError(w, http.StatusBadRequest, "Format Tidak Valid")
		return
	}

	fields := []string{
		resetInput.NIM,
		resetInput.NewPassword,
	}

	if err = checkMultipleFieldExists(fields); err != nil {
		_ = json.ResponseError(w, http.StatusBadRequest, "Salah Satu Field Kurang")
		return
	}

	id, err := h.App.Features.AccountMgmt.ResetPassword(r.Context(), resetInput)
	if err != nil {
		_ = json.ResponseError(w, http.StatusNotFound, "Mahasiswa tidak ditemukan")
		return
	}
	res := &json.DataResponse{
		Status: &json.Status{Status: "success"},
		Data: map[string]string{
			"mahasiswaId": id,
		},
	}
	err = json.ResponseWithJson(w, http.StatusOK, res)
}
