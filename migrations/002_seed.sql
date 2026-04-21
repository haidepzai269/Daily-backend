-- Seed Departments
INSERT INTO departments (id, name, code, description) VALUES 
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Phòng Kỹ thuật', 'IT', 'Đội ngũ phát triển phần mềm'),
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'Phòng Kinh doanh', 'SALES', 'Đội ngũ bán hàng và Marketing')
ON CONFLICT (code) DO NOTHING;

-- Seed Users (Password: 123456)
INSERT INTO users (employee_code, full_name, email, password_hash, department_id, role) VALUES 
('EMP001', 'Nguyễn Văn Nhân Viên', 'employee@dailyreport.com', '$2a$10$5NME0QubezNllOTaDOZ.mOsTYh6Wd1fH3IwKfw39Dlir9fPPspMHq', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'employee'),
('ADM001', 'Trần Thị Quản Trị', 'admin@dailyreport.com', '$2a$10$5NME0QubezNllOTaDOZ.mOsTYh6Wd1fH3IwKfw39Dlir9fPPspMHq', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'admin')
ON CONFLICT (email) DO NOTHING;
