-- +goose Up
CREATE TABLE soal (
    id varchar(64) PRIMARY KEY,
    id_praktikum varchar(64) NOT NULL REFERENCES praktikum(id) ON DELETE CASCADE,
    judul_soal varchar(64) NOT NULL,
    deskripsi text NOT NULL,
    input jsonb NOT NULL,
    expected_output jsonb NOT NULL
);

-- +goose Down
DROP TABLE soal;