-- Выводим список баз данных
SELECT datname FROM pg_database;

-- Создаем базу данных
CREATE DATABASE chat;

-- Создаем таблицу
CREATE TABLE message(
    id SERIAL PRIMARY KEY, -- автоинкрементный идентификатор
    author VARCHAR(64) NOT NULL,
    body VARCHAR(64) NOT NULL
);

SELECT * FROM message;

-- Выводим последние 10 записей
SELECT * FROM (
    SELECT * FROM "message"
    ORDER BY "id" DESC
        LIMIT 10
    ) lastTen
ORDER BY "id" ASC;


INSERT INTO message (author, body) VALUES
    ('Vika', 'Hi'),
    ('Vika', '2'),
    ('Vika', '3'),
    ('Vika', '4'),
    ('Vika', '5'),
    ('Vika', '5'),
    ('Vika', '6'),
    ('Petor', 'Hello'),
    ('Danil', 'Wazzzaaaaap'),
    ('Katy', 'Mur mur');


-- очистка таблицы
TRUNCATE message;
