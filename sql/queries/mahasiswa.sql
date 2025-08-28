-- name: RegisterMahasiswa :one
INSERT INTO mahasiswa (id, nama, nim, password)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: GetMahasiswaByNIM :one
SELECT id, nama, nim, password  FROM  mahasiswa
WHERE nim = $1;

-- name: GetMahasiswaByID :one
SELECT id, nama, nim  FROM mahasiswa
WHERE id = $1;

-- name: ResetPasswordByNIM :one
UPDATE mahasiswa
SET PASSWORD = $1
WHERE nim =$2
RETURNING id;


