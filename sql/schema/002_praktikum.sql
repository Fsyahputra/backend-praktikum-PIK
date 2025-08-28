-- +goose Up
CREATE TABLE praktikum (
    id varchar(64) PRIMARY KEY,
    judul_praktikum varchar(64) NOT NULL,
    deskripsi text NOT NULL,
    tanggal_praktikum timestamp
);

-- +goose Down
DROP TABLE praktikum;