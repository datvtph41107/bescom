CREATE TABLE user_settings (
    user_id bigint NOT NULL,
    locale text,
    theme text,
    PRIMARY KEY (user_id)
);
