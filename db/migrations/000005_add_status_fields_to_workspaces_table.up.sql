ALTER TABLE `workspaces`
ADD COLUMN `status` INT NOT NULL DEFAULT 0 COMMENT '0: Stopped, 1: Running, 2: Restarting',
ADD COLUMN `last_run_at` DATETIME DEFAULT NULL,
ADD COLUMN `description` TEXT;
