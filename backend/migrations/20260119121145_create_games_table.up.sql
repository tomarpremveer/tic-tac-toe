CREATE TABLE games (
    id TEXT PRIMARY KEY,
    player_x TEXT NOT NULL,
    player_y TEXT NOT NULL,
    winner TEXT NOT NULL,
    status INT NOT NULL CHECK ( status IN (1,2,3)),
    current_player TEXT NOT NULL DEFAULT '',
    board TEXT[] NOT NULL DEFAULT '{}',
    created_at INT NOT NULL,
    created_by TEXT NOT NULL
);