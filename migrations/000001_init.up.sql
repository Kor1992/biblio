CREATE SCHEMA IF NOT EXISTS biblio;

CREATE TABLE biblio.books (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    author TEXT,
    year INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'available'
);

CREATE INDEX idx_books_status ON biblio.books(status);