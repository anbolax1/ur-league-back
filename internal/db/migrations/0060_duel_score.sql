-- +goose Up
-- Ручное табло дуэли для OBS: два игрока, счёт привязан к игроку. Единственная строка.

CREATE TABLE IF NOT EXISTS duel_score (
    id         int PRIMARY KEY CHECK (id = 1),
    data       jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO duel_score (id, data) VALUES (1,
    '{"players":[{"name":"Игрок 1","flag":"kz","score":0},{"name":"Игрок 2","flag":"ru","score":0}],"swapped":false}')
ON CONFLICT (id) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS duel_score;
