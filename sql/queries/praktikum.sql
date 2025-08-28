-- name: InsertPraktikum :one
INSERT INTO  praktikum (id, judul_praktikum, deskripsi, tanggal_praktikum)
VALUES ($1, $2, $3, $4)
RETURNING id;