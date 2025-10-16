
CREATE TABLE `table_attribute` (
  `tableName` TEXT,
  `dbtable` TEXT PRIMARY KEY,
  `sort` TEXT,
  `functions` TEXT,
  `groupby` TEXT,
  `tableKey` TEXT,
  `pageTitle` TEXT,
  `joinStr` TEXT,
  `definColumns` TEXT
);

CREATE TABLE `column_attribute` (
  `id` INTEGER PRIMARY KEY,
  `dbTableName` TEXT NOT NULL,
  `name` TEXT NOT NULL,
  `pagename` TEXT,
  `IsShowInList` INTEGER,
  `searchFlag` INTEGER,
  `editFlag` INTEGER,
  `showType` TEXT,
  `queryType` TEXT,
  `IsRequired` INTEGER
);

CREATE TABLE `column_check_property` (
  `id` INTEGER PRIMARY KEY,
  `check_table` TEXT NOT NULL,
  `target_table` TEXT NOT NULL,
  `check_column` TEXT NOT NULL,
  `check_mode` TEXT NOT NULL,
  `errorMsg` TEXT NOT NULL
);

CREATE TABLE `plugin_config` (
  `id` INTEGER PRIMARY KEY,
  `plugin_name` TEXT NOT NULL UNIQUE,
  `class_name` TEXT NOT NULL,
  `is_active` INTEGER
);

CREATE TABLE `sys_dictionary` (
  `id` INTEGER PRIMARY KEY,
  `dict_name` TEXT NOT NULL,
  `keyword` TEXT NOT NULL,
  `category` TEXT NOT NULL,
  `extra` TEXT
);

CREATE TABLE `sys_user` (
  `id` INTEGER PRIMARY KEY,
  `username` TEXT NOT NULL UNIQUE,
  `password` TEXT NOT NULL,
  `real_name` TEXT,
  `status` INTEGER
);

CREATE TABLE `sys_user_role` (
  `id` INTEGER PRIMARY KEY,
  `user_id` INTEGER NOT NULL,
  `role_code` TEXT NOT NULL,
  FOREIGN KEY (`user_id`) REFERENCES `sys_user`(`id`)
);

CREATE TABLE `sys_organization` (
  `id` INTEGER PRIMARY KEY,
  `org_name` TEXT NOT NULL,
  `parent_id` INTEGER,
  FOREIGN KEY (`parent_id`) REFERENCES `sys_organization`(`id`)
);
