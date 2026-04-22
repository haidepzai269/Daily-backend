-- 005_upgrade_v3_logic.sql

-- 1. Update reports table
ALTER TABLE reports ADD COLUMN IF NOT EXISTS today_tasks_update JSONB;
ALTER TABLE reports ADD COLUMN IF NOT EXISTS updated_today_at TIMESTAMPTZ;
ALTER TABLE reports ADD COLUMN IF NOT EXISTS update_count INTEGER NOT NULL DEFAULT 0;

-- Drop old status constraint and add new one
ALTER TABLE reports DROP CONSTRAINT IF EXISTS reports_status_check;
ALTER TABLE reports ADD CONSTRAINT reports_status_check CHECK (status IN ('on_time', 'late', 'exempt', 'absent'));

COMMENT ON COLUMN reports.today_tasks_update IS 'Tiến độ thực tế các task trong ngày (Pha B)';
COMMENT ON COLUMN reports.updated_today_at IS 'Thời điểm cập nhật tiến độ chiều cuối cùng';

-- 2. Update penalties table
ALTER TABLE penalties ADD COLUMN IF NOT EXISTS penalty_type VARCHAR(20) NOT NULL DEFAULT 'late_submit';
ALTER TABLE penalties ADD CONSTRAINT penalties_penalty_type_check CHECK (penalty_type IN ('late_submit', 'absent'));

COMMENT ON COLUMN penalties.penalty_type IS 'Loại phạt: late_submit (nộp muộn sau 9h) hoặc absent (không nộp cả ngày)';
