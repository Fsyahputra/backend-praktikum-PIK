-- name: GetByIDSoal :one
SELECT * FROM  soal WHERE id = $1;

-- name: GetByPraktikumId :many
SELECT * FROM  soal WHERE id_praktikum = $1;

-- name: InsertSoal :one
INSERT INTO soal (id, id_praktikum, judul_soal, deskripsi, input, expected_output)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: UpdateInputDB :one
UPDATE soal
SET
    input = COALESCE($2, input),
    expected_output = COALESCE($3, expected_output)
WHERE id = $1
RETURNING id;


