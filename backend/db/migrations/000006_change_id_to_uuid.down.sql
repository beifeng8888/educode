-- Drop foreign keys
ALTER TABLE `quotas` DROP FOREIGN KEY `fk_quotas_user_id`;
ALTER TABLE `workspaces` DROP FOREIGN KEY `fk_workspaces_user_id`;
ALTER TABLE `pvcs` DROP FOREIGN KEY `fk_pvcs_user_id`;
ALTER TABLE `workspace_pvc_mounts` DROP FOREIGN KEY `fk_mounts_workspace_id`;
ALTER TABLE `workspace_pvc_mounts` DROP FOREIGN KEY `fk_mounts_pvc_id`;
ALTER TABLE `http_forwards` DROP FOREIGN KEY `fk_forwards_user_id`;
ALTER TABLE `http_forwards` DROP FOREIGN KEY `fk_forwards_workspace_id`;

-- Modify column types
ALTER TABLE `users` MODIFY COLUMN `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT;
ALTER TABLE `quotas` MODIFY COLUMN `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT;
ALTER TABLE `quotas` MODIFY COLUMN `user_id` BIGINT UNSIGNED NOT NULL;
ALTER TABLE `workspaces` MODIFY COLUMN `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT;
ALTER TABLE `workspaces` MODIFY COLUMN `user_id` BIGINT UNSIGNED NOT NULL;
ALTER TABLE `pvcs` MODIFY COLUMN `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT;
ALTER TABLE `pvcs` MODIFY COLUMN `user_id` BIGINT UNSIGNED NOT NULL;
ALTER TABLE `workspace_pvc_mounts` MODIFY COLUMN `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT;
ALTER TABLE `workspace_pvc_mounts` MODIFY COLUMN `workspace_id` BIGINT UNSIGNED NOT NULL;
ALTER TABLE `workspace_pvc_mounts` MODIFY COLUMN `pvc_id` BIGINT UNSIGNED NOT NULL;
ALTER TABLE `http_forwards` MODIFY COLUMN `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT;
ALTER TABLE `http_forwards` MODIFY COLUMN `user_id` BIGINT UNSIGNED NOT NULL;
ALTER TABLE `http_forwards` MODIFY COLUMN `workspace_id` BIGINT UNSIGNED NOT NULL;

-- Add foreign keys back
ALTER TABLE `quotas` ADD CONSTRAINT `fk_quotas_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE;
ALTER TABLE `workspaces` ADD CONSTRAINT `fk_workspaces_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE;
ALTER TABLE `pvcs` ADD CONSTRAINT `fk_pvcs_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE;
ALTER TABLE `workspace_pvc_mounts` ADD CONSTRAINT `fk_mounts_workspace_id` FOREIGN KEY (`workspace_id`) REFERENCES `workspaces` (`id`) ON DELETE CASCADE;
ALTER TABLE `workspace_pvc_mounts` ADD CONSTRAINT `fk_mounts_pvc_id` FOREIGN KEY (`pvc_id`) REFERENCES `pvcs` (`id`) ON DELETE CASCADE;
ALTER TABLE `http_forwards` ADD CONSTRAINT `fk_forwards_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE;
ALTER TABLE `http_forwards` ADD CONSTRAINT `fk_forwards_workspace_id` FOREIGN KEY (`workspace_id`) REFERENCES `workspaces` (`id`) ON DELETE CASCADE;
