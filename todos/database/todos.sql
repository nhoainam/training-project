-- Generated from todos.schema for MySQL

CREATE TABLE `todo_lists` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `owner_id` bigint NOT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `todos` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `todo_list_id` bigint NOT NULL,
  `title` varchar(255) NOT NULL,
  `content` text,
  `status` int NOT NULL DEFAULT 0,
  `priority` int NOT NULL DEFAULT 0,
  `due_date` datetime,
  `creator_id` bigint NOT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE INDEX `index_todos_on_todo_list_id` ON `todos` (`todo_list_id`);

ALTER TABLE `todos`
  ADD CONSTRAINT `fk_todos_todo_lists`
  FOREIGN KEY (`todo_list_id`) REFERENCES `todo_lists` (`id`);
