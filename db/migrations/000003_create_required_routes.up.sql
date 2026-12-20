CREATE TABLE IF NOT EXISTS required_routes(
    id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    trick_id INT NOT NULL,
    FOREIGN KEY (trick_id) REFERENCES tricks(id)
);