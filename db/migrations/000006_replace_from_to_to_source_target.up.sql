ALTER TABLE recommended_edges RENAME COLUMN from_trick_id TO source_trick_id;
ALTER TABLE recommended_edges RENAME COLUMN to_trick_id TO target_trick_id;