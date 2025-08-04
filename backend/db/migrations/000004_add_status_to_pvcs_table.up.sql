ALTER TABLE `pvcs`
ADD COLUMN `status` VARCHAR(50) NOT NULL DEFAULT 'Pending' COMMENT 'Pending, Bound, Lost';
