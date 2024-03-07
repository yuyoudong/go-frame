-- ----------------------------
-- Table structure for cdc_task
-- ----------------------------
-- DROP TABLE IF EXISTS `cdc_task`;
-- USE `af_main`; 在source服务对应数据库中创建该表
CREATE TABLE IF NOT EXISTS `cdc_task` (
    `database` varchar(255) NOT NULL COMMENT '同步库名',
    `table` varchar(255) NOT NULL COMMENT '同步表名',
    `columns` varchar(255) NOT NULL COMMENT '同步的列，多个列写在一起，用 , 隔开',
    `topic` varchar(255) NOT NULL COMMENT '数据变动投递消息的topic',
    `group_id` varchar(255) NOT NULL COMMENT '当前记录对应的group id',
    `id` bigint(20) NOT NULL COMMENT '当前同步记录id',
    `updated_at` datetime NOT NULL COMMENT '当前同步记录时间'
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
