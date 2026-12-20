CREATE TABLE IF NOT EXISTS recommended_edges(
    id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    from_trick_id INT NOT NULL,
    to_trick_id INT NOT NULL,
    FOREIGN KEY (from_trick_id) REFERENCES tricks(id),
    FOREIGN KEY (to_trick_id) REFERENCES tricks(id),
    UNIQUE(from_trick_id, to_trick_id)
);