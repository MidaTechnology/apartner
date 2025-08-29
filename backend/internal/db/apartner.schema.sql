CREATE TABLE `ap_user` (
    `id` bigint NOT NULL AUTO_INCREMENT,
    `email` varchar(255) NOT NULL DEFAULT '' COMMENT '邮箱',
    `mobile` varchar(20) NOT NULL DEFAULT '' COMMENT '手机号码',
    `name` varchar(64) NOT NULL DEFAULT '' COMMENT '名字',
    `gender` int NOT NULL DEFAULT 0 COMMENT '性别 0:未知 1:男 2:女',
    `avatar` varchar(255) NOT NULL DEFAULT '' COMMENT '头像',
    `bio` varchar(255) NOT NULL DEFAULT '' COMMENT '个人简介',
    `region` varchar(20) NOT NULL DEFAULT '' COMMENT '地区码',
    `labels` json DEFAULT NULL COMMENT '标签',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` datetime DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户信息表';

CREATE TABLE `ap_party` (
    `id` bigint NOT NULL AUTO_INCREMENT,
    `owner_id` bigint NOT NULL COMMENT '主理人ID',
    `name` varchar(64) NOT NULL DEFAULT '' COMMENT '名称',
    `description` varchar(255) NOT NULL DEFAULT '' COMMENT '描述',
    `banner` varchar(255) NOT NULL DEFAULT '' COMMENT '横幅',
    `start_time` datetime NOT NULL COMMENT '开始时间',
    `end_time` datetime NOT NULL COMMENT '结束时间',
    `notification` varchar(255) NOT NULL DEFAULT '' COMMENT '通知',
    `open_recruitment` tinyint NOT NULL DEFAULT 0 COMMENT '是否公开招募: 0-否 1-是',
    `images` json DEFAULT NULL COMMENT '活动图片',
    `itinerary` json DEFAULT NULL COMMENT '活动行程',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` datetime DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='活动表';

CREATE TABLE `ap_party_participant` (
    `id` bigint NOT NULL AUTO_INCREMENT,
    `party_id` bigint NOT NULL COMMENT '活动ID',
    `name` varchar(64) NOT NULL DEFAULT '' COMMENT '名称',
    `avatar` varchar(255) NOT NULL DEFAULT '' COMMENT '头像',
    `user_id` bigint NOT NULL COMMENT '关联用户ID',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_party` (`party_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='活动参与者表';

CREATE TABLE `ap_party_consume` (
    `id` bigint NOT NULL AUTO_INCREMENT,
    `party_id` bigint NOT NULL COMMENT '活动ID',
    `participant_id` bigint NOT NULL COMMENT '消费者ID',
    `title` varchar(255) NOT NULL DEFAULT '' COMMENT '消费标题',
    `consume_type` integer NOT NULL DEFAULT 0 COMMENT '消费类型:0-其它 1-餐饮 2-酒店 3-交通 4-娱乐 5-服务 6-礼品',
    `amount` decimal(10,2) NOT NULL DEFAULT 0.00 COMMENT '消费金额',
    `split_participant_ids` json DEFAULT NULL COMMENT '分账参与者',
    `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_party` (`party_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='活动消费表';