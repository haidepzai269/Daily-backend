-- Add 2 new employees
INSERT INTO users (employee_code, full_name, email, password_hash, department_id, role) VALUES 
('EMP002', 'Lê Văn Tám', 'tam.le@dailyreport.com', '$2a$10$5NME0QubezNllOTaDOZ.mOsTYh6Wd1fH3IwKfw39Dlir9fPPspMHq', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'employee'),
('EMP003', 'Hoàng Thị Chín', 'chin.hoang@dailyreport.com', '$2a$10$5NME0QubezNllOTaDOZ.mOsTYh6Wd1fH3IwKfw39Dlir9fPPspMHq', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'employee')
ON CONFLICT (email) DO NOTHING;
