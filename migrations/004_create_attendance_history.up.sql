CREATE TABLE attendance_history (
    id INT AUTO_INCREMENT PRIMARY KEY,
    employee_id VARCHAR(50) REFERENCES employee(employee_id) ON DELETE CASCADE,
    attendance_id VARCHAR(100) REFERENCES attendance(attendance_id) ON DELETE CASCADE,
    date_attendance TIMESTAMP,
    attendance_type SMALLINT, -- 1 = IN, 2 = OUT
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);