CREATE TABLE message(
    id SERIAL PRIMARY KEY, -- автоинкрементный идентификатор
    author VARCHAR(64) NOT NULL,
    body VARCHAR(64) NOT NULL
);