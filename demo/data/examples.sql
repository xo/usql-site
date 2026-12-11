-- The tables of the examples of usql.app, as dbmeta's fixture examples makes
-- them (dbmeta's D244). go run ./cmd/mkdata makes examples.db from this file.
CREATE TABLE authors (
  author_id INTEGER PRIMARY KEY,
  name VARCHAR(100) NOT NULL
);
CREATE TABLE books (
  book_id INTEGER PRIMARY KEY,
  author_id INTEGER,
  title VARCHAR(200) NOT NULL,
  FOREIGN KEY (author_id) REFERENCES authors (author_id)
);
INSERT INTO authors (author_id, name) VALUES (1, 'Isaac Asimov');
INSERT INTO authors (author_id, name) VALUES (2, 'Stephen King');
INSERT INTO books (book_id, author_id, title) VALUES (1, 1, 'Foundation');
INSERT INTO books (book_id, author_id, title) VALUES (2, 1, 'I, Robot');
INSERT INTO books (book_id, author_id, title) VALUES (3, 2, 'Carrie');
INSERT INTO books (book_id, author_id, title) VALUES (4, 2, 'Cujo');
