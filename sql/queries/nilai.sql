-- name: GetNilaiByMahasiswaID :many
SELECT id, mahasiswa_id, soal_id, nilai
FROM nilai
where mahasiswa_id = $1;

-- name: GetNilaiByMahasiswaAndSoalID :one
SELECT id, mahasiswa_id, soal_id, nilai
FROM nilai
WHERE mahasiswa_id = $1 AND soal_id = $2;

-- name: GetNilaiByNIMAndSoalIDDB :one
SELECT nilai.id, nilai.mahasiswa_id, nilai.soal_id, nilai.nilai
FROM nilai
JOIN mahasiswa ON nilai.mahasiswa_id = mahasiswa.id
WHERE mahasiswa.nim = $1 AND nilai.soal_id = $2;


-- name: UpdateScoreByMahasiswaAndSoalID :one
UPDATE nilai
SET nilai = $1
WHERE mahasiswa_id = $2 AND soal_id = $3
RETURNING id;

-- name: InsertNilai :one
INSERT INTO nilai (id, mahasiswa_id, soal_id, nilai)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: GetByMahasiswaIdAndPraktikumIdDB :many
SELECT nilai.id, nilai.mahasiswa_id, nilai.soal_id, nilai.nilai
FROM nilai
JOIN soal ON nilai.soal_id = soal.id
WHERE nilai.mahasiswa_id = $1 AND soal.id_praktikum = $2;