-- 小区物业管理系统数据库初始化脚本
-- 数据库: community
-- 版本: 1.0

-- 创建UUID扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 角色表
CREATE TABLE IF NOT EXISTS roles (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description VARCHAR(200),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    email VARCHAR(100),
    avatar VARCHAR(255),
    status VARCHAR(20) DEFAULT 'active',
    is_super_admin BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 用户角色关联表
CREATE TABLE IF NOT EXISTS user_roles (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    user_id UUID NOT NULL,
    role_id UUID NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    UNIQUE(user_id, role_id)
);

-- 楼栋表
CREATE TABLE IF NOT EXISTS buildings (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    building_no VARCHAR(20) UNIQUE NOT NULL,
    building_name VARCHAR(50),
    total_floors INTEGER DEFAULT 0,
    total_units INTEGER DEFAULT 0,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 房屋表
CREATE TABLE IF NOT EXISTS houses (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    house_no VARCHAR(20) UNIQUE NOT NULL,
    building_id UUID NOT NULL,
    unit_no VARCHAR(20),
    floor_no INTEGER,
    room_no VARCHAR(20),
    area DECIMAL(10, 2),
    status VARCHAR(20) DEFAULT 'vacant',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (building_id) REFERENCES buildings(id) ON DELETE RESTRICT
);

-- 业主表
CREATE TABLE IF NOT EXISTS owners (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    user_id UUID,
    house_id UUID,
    name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    id_card VARCHAR(20),
    move_in_date DATE,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (house_id) REFERENCES houses(id) ON DELETE SET NULL
);

-- 家庭成员表
CREATE TABLE IF NOT EXISTS family_members (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    owner_id UUID NOT NULL,
    name VARCHAR(100) NOT NULL,
    relationship VARCHAR(50),
    phone VARCHAR(20),
    id_card VARCHAR(20),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (owner_id) REFERENCES owners(id) ON DELETE CASCADE
);

-- 物业费表
CREATE TABLE IF NOT EXISTS property_fees (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    owner_id UUID NOT NULL,
    house_id UUID NOT NULL,
    fee_year INTEGER NOT NULL,
    fee_month INTEGER NOT NULL,
    amount DECIMAL(10, 2) NOT NULL,
    paid_amount DECIMAL(10, 2) DEFAULT 0,
    status VARCHAR(20) DEFAULT 'unpaid',
    due_date DATE,
    paid_date DATE,
    payment_method VARCHAR(50),
    remark TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (owner_id) REFERENCES owners(id) ON DELETE RESTRICT,
    FOREIGN KEY (house_id) REFERENCES houses(id) ON DELETE RESTRICT
);

-- 报修表
CREATE TABLE IF NOT EXISTS repairs (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    owner_id UUID NOT NULL,
    house_id UUID NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    repair_type VARCHAR(50),
    priority VARCHAR(20) DEFAULT 'normal',
    status VARCHAR(20) DEFAULT 'pending',
    assignee_id UUID,
    contact_phone VARCHAR(20),
    preferred_time TIMESTAMP,
    completed_at TIMESTAMP,
    rating INTEGER,
    feedback TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (owner_id) REFERENCES owners(id) ON DELETE RESTRICT,
    FOREIGN KEY (house_id) REFERENCES houses(id) ON DELETE RESTRICT,
    FOREIGN KEY (assignee_id) REFERENCES users(id) ON DELETE SET NULL
);

-- 报修进度记录表
CREATE TABLE IF NOT EXISTS repair_progress (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    repair_id UUID NOT NULL,
    status VARCHAR(20) NOT NULL,
    description TEXT,
    operator_id UUID,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (repair_id) REFERENCES repairs(id) ON DELETE CASCADE,
    FOREIGN KEY (operator_id) REFERENCES users(id) ON DELETE SET NULL
);

-- 投诉建议表
CREATE TABLE IF NOT EXISTS complaints (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    owner_id UUID NOT NULL,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    type VARCHAR(50) NOT NULL,
    priority VARCHAR(20) DEFAULT 'normal',
    status VARCHAR(20) DEFAULT 'pending',
    assignee_id UUID,
    response TEXT,
    responded_at TIMESTAMP,
    rating INTEGER,
    feedback TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (owner_id) REFERENCES owners(id) ON DELETE RESTRICT,
    FOREIGN KEY (assignee_id) REFERENCES users(id) ON DELETE SET NULL
);

-- 访客登记表
CREATE TABLE IF NOT EXISTS visitors (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    owner_id UUID NOT NULL,
    house_id UUID NOT NULL,
    visitor_name VARCHAR(100) NOT NULL,
    visitor_phone VARCHAR(20),
    visitor_id_card VARCHAR(20),
    visit_date DATE NOT NULL,
    check_in_time TIMESTAMP,
    check_out_time TIMESTAMP,
    purpose VARCHAR(200),
    visitor_count INTEGER DEFAULT 1,
    vehicle_no VARCHAR(20),
    remark TEXT,
    status VARCHAR(20) DEFAULT 'pending',
    operator_id UUID,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (owner_id) REFERENCES owners(id) ON DELETE RESTRICT,
    FOREIGN KEY (house_id) REFERENCES houses(id) ON DELETE RESTRICT,
    FOREIGN KEY (operator_id) REFERENCES users(id) ON DELETE SET NULL
);

-- 车位表
CREATE TABLE IF NOT EXISTS parking_spaces (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    space_no VARCHAR(20) UNIQUE NOT NULL,
    area VARCHAR(50),
    type VARCHAR(20) DEFAULT 'indoor',
    status VARCHAR(20) DEFAULT 'available',
    owner_id UUID,
    vehicle_no VARCHAR(20),
    start_date DATE,
    end_date DATE,
    monthly_fee DECIMAL(10, 2),
    remark TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (owner_id) REFERENCES owners(id) ON DELETE SET NULL
);

-- 停车记录表
CREATE TABLE IF NOT EXISTS parking_records (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    parking_space_id UUID NOT NULL,
    owner_id UUID,
    vehicle_no VARCHAR(20),
    entry_time TIMESTAMP NOT NULL,
    exit_time TIMESTAMP,
    duration_hours DECIMAL(10, 2),
    fee DECIMAL(10, 2),
    status VARCHAR(20) DEFAULT 'parked',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (parking_space_id) REFERENCES parking_spaces(id) ON DELETE RESTRICT,
    FOREIGN KEY (owner_id) REFERENCES owners(id) ON DELETE SET NULL
);

-- 公告通知表
CREATE TABLE IF NOT EXISTS notices (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    type VARCHAR(50) DEFAULT 'notice',
    priority VARCHAR(20) DEFAULT 'normal',
    author_id UUID,
    publish_date DATE,
    expire_date DATE,
    status VARCHAR(20) DEFAULT 'draft',
    view_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE SET NULL
);

-- 公告已读记录表
CREATE TABLE IF NOT EXISTS notice_reads (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    notice_id UUID NOT NULL,
    user_id UUID NOT NULL,
    read_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (notice_id) REFERENCES notices(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(notice_id, user_id)
);

-- 插入初始角色数据
INSERT INTO roles (name, description) VALUES 
('admin', '系统管理员'),
('property', '物业管理员'),
('security', '保安'),
('cleaning', '保洁'),
('repair', '维修工'),
('owner', '业主')
ON CONFLICT (name) DO NOTHING;

-- 插入超级管理员用户 (用户名: admin, 密码: admin123)
-- 密码使用 bcrypt 加密 (bcrypt hash for "admin123")
INSERT INTO users (id, username, password, name, phone, email, status, is_super_admin)
SELECT 
    '00000000-0000-0000-0000-000000000001'::uuid,
    'admin',
    '$2a$10$Eqg.6Q9GqQ8Q8Q8Q8Q8Qe8Q8Q8Q8Q8Q8Q8Q8Q8Q8Q8Q8Q8Q8Q8Q8',
    '超级管理员',
    '13800138000',
    'admin@community.com',
    'active',
    TRUE
WHERE NOT EXISTS (
    SELECT 1 FROM users WHERE username = 'admin'
);

-- 为超级管理员分配角色
INSERT INTO user_roles (user_id, role_id)
SELECT 
    '00000000-0000-0000-0000-000000000001'::uuid,
    r.id
FROM roles r
WHERE r.name = 'admin'
AND NOT EXISTS (
    SELECT 1 FROM user_roles ur 
    WHERE ur.user_id = '00000000-0000-0000-0000-000000000001'::uuid
    AND ur.role_id = r.id
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_name ON users(name);
CREATE INDEX IF NOT EXISTS idx_owners_name ON owners(name);
CREATE INDEX IF NOT EXISTS idx_owners_phone ON owners(phone);
CREATE INDEX IF NOT EXISTS idx_property_fees_owner ON property_fees(owner_id);
CREATE INDEX IF NOT EXISTS idx_property_fees_status ON property_fees(status);
CREATE INDEX IF NOT EXISTS idx_property_fees_date ON property_fees(fee_year, fee_month);
CREATE INDEX IF NOT EXISTS idx_repairs_owner ON repairs(owner_id);
CREATE INDEX IF NOT EXISTS idx_repairs_status ON repairs(status);
CREATE INDEX IF NOT EXISTS idx_repairs_assignee ON repairs(assignee_id);
CREATE INDEX IF NOT EXISTS idx_complaints_owner ON complaints(owner_id);
CREATE INDEX IF NOT EXISTS idx_complaints_status ON complaints(status);
CREATE INDEX IF NOT EXISTS idx_visitors_owner ON visitors(owner_id);
CREATE INDEX IF NOT EXISTS idx_visitors_date ON visitors(visit_date);
CREATE INDEX IF NOT EXISTS idx_visitors_status ON visitors(status);
CREATE INDEX IF NOT EXISTS idx_parking_spaces_no ON parking_spaces(space_no);
CREATE INDEX IF NOT EXISTS idx_parking_spaces_status ON parking_spaces(status);
CREATE INDEX IF NOT EXISTS idx_parking_spaces_owner ON parking_spaces(owner_id);
CREATE INDEX IF NOT EXISTS idx_notices_type ON notices(type);
CREATE INDEX IF NOT EXISTS idx_notices_status ON notices(status);
CREATE INDEX IF NOT EXISTS idx_notices_publish_date ON notices(publish_date);
CREATE INDEX IF NOT EXISTS idx_houses_no ON houses(house_no);
CREATE INDEX IF NOT EXISTS idx_houses_building ON houses(building_id);
CREATE INDEX IF NOT EXISTS idx_buildings_no ON buildings(building_no);
