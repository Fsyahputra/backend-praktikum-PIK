-- +goose Up
CREATE TABLE mahasiswa (
    id varchar(64) PRIMARY KEY,
    nama varchar(64) NOT NULL,
    nim varchar(16) NOT NULL UNIQUE,
    password text NOT NULL
);

-- +goose Down
DROP TABLE mahasiswa;

