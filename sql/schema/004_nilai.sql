-- +goose Up
CREATE TABLE nilai (
    id varchar(64) PRIMARY KEY,
    mahasiswa_id varchar(64) NOT NULL REFERENCES mahasiswa(id) ON DELETE CASCADE,
    soal_id varchar(64) NOT NULL REFERENCES soal(id) ON DELETE CASCADE,
    nilai integer NOT NULL
);

-- +goose Down
DROP TABLE nilai;