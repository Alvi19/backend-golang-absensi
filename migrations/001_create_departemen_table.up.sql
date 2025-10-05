CREATE TABLE IF NOT EXISTS departement (
    id INT AUTO_INCREMENT PRIMARY KEY,
    departement_name VARCHAR(255) NOT NULL,
    max_clock_in_time TIME,
    max_clock_out_time TIME
);
