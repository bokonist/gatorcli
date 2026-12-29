-- +goose Up
CREATE TABLE posts (
    id uuid PRIMARY KEY NOT NULL,
    created_at timestamp NOT NULL,
    updated_at timestamp NOT NULL,
    title text,
    url text UNIQUE,
    description text,
    published_at timestamp,
    feed_id uuid NOT NULL,
    FOREIGN KEY (feed_id) REFERENCES feeds (id)
);

-- +goose Down
DROP TABLE posts;

