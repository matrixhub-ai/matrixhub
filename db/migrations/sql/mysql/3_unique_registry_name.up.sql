-- Registries could share a name before this version. The oldest one keeps it;
-- the others get a "-duplicate-<id>" suffix, trimmed to fit the column.
UPDATE `registries` r
    JOIN (SELECT `name`, MIN(`id`) AS `keep_id`
          FROM `registries`
          GROUP BY `name`
          HAVING COUNT(*) > 1) d ON r.`name` = d.`name` AND r.`id` <> d.`keep_id`
SET r.`name` = CONCAT(LEFT(r.`name`, 64 - CHAR_LENGTH(CONCAT('-duplicate-', r.`id`))), '-duplicate-', r.`id`);

ALTER TABLE `registries`
    DROP INDEX `name`,
    ADD UNIQUE KEY `uniq_registries_name` (`name`);
