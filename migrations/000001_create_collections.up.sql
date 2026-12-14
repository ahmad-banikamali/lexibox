CREATE TABLE collections (
                             id BIGSERIAL PRIMARY KEY,
                             user_id BIGINT NOT NULL,
                             title VARCHAR(150) NOT NULL,
                             description TEXT NOT NULL DEFAULT '',
                             learning_method VARCHAR(30) NOT NULL,
                             created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                             updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);