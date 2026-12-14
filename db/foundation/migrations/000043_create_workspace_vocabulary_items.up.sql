CREATE TABLE workspace_vocabulary_items (
    workspace_id bigint NOT NULL,
    vocabulary_item_id bigint NOT NULL,
    added_by_user_id bigint NOT NULL,
    added_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (workspace_id, vocabulary_item_id)
);
CREATE INDEX workspace_vocabulary_items_vocabulary_item_id_idx ON workspace_vocabulary_items (vocabulary_item_id);
CREATE INDEX workspace_vocabulary_items_added_by_user_id_idx ON workspace_vocabulary_items (added_by_user_id);
