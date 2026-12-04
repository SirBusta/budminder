-- A zone can stop saving its sensors' readings (while a tent is empty).
-- NULL = recording; otherwise the time recording stopped.
ALTER TABLE zones ADD COLUMN IF NOT EXISTS recording_off_since TIMESTAMP;
