CREATE TABLE `users` (
  `id` VARCHAR(36) NOT NULL,
  `username` VARCHAR(50) NOT NULL,
  `password_hash` VARCHAR(255) NOT NULL,
  `last_login_at` DATETIME NULL,
  `deleted_at` DATETIME NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `templates` (
  `id` VARCHAR(36) NOT NULL,
  `name` VARCHAR(100) NOT NULL,
  `version` VARCHAR(50) NOT NULL,
  `content` MEDIUMTEXT NOT NULL,
  `schema_json` JSON NULL,
  `default_values` JSON NULL,
  `deleted_at` DATETIME NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_templates_name_version` (`name`, `version`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `namespaces` (
  `id` VARCHAR(36) NOT NULL, -- name on k8s
  `name` VARCHAR(253) NOT NULL DEFAULT "default", -- name define by user(may be unused)
  `user_id` VARCHAR(36) NOT NULL,
  `labels` JSON NULL,
  `deleted_at` DATETIME NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),

  KEY `idx_ns_user` (`user_id`),

  UNIQUE KEY `uk_namespace_user_name` (`user_id`, `name`, `deleted_at`),
  CONSTRAINT `fk_ns_owner` FOREIGN KEY (`user_id`) REFERENCES `users`(`id`)
    ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `workspaces` (
  `id` VARCHAR(36) NOT NULL,
  `name` VARCHAR(100) NOT NULL,
  `describe` TEXT NULL,
  `user_id` VARCHAR(36) NOT NULL,
  `template_id` VARCHAR(36) NOT NULL,
  `namespace_id` VARCHAR(36) NOT NULL,
  `values_override` JSON NULL,
  `status` ENUM('PENDING','APPLYING','RUNNING', 'STOPPED', 'DEGRADED','FAILED','DELETING','DELETED')
           NOT NULL DEFAULT 'PENDING',
  `status_reason` TEXT NULL,
  `deleted_at` DATETIME NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),

  KEY `idx_ws_user` (`user_id`),
  KEY `idx_ws_namespace_id` (`namespace_id`),

  UNIQUE KEY `uk_ws_user_name` (`user_id`, `name`, `deleted_at`),

  CONSTRAINT `fk_ws_user` FOREIGN KEY (`user_id`) REFERENCES `users`(`id`)
    ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT `fk_ws_template` FOREIGN KEY (`template_id`) REFERENCES `templates`(`id`)
    ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT `fk_ws_namespace` FOREIGN KEY (`namespace_id`) REFERENCES `namespaces`(`id`)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
