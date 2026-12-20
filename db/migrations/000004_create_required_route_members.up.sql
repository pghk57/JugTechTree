CREATE TABLE IF NOT EXISTS required_route_members(
    route_id INT NOT NULL,
    required_trick_id INT NOT NULL,
    FOREIGN KEY (route_id) REFERENCES required_routes(id),
    FOREIGN KEY (required_trick_id) REFERENCES tricks(id),
    PRIMARY KEY (route_id, required_trick_id)
);