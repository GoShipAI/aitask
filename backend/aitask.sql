

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for agents
-- ----------------------------
DROP TABLE IF EXISTS `agents`;
CREATE TABLE `agents` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `description` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `prompt` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci,
  `model` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `model_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `is_active` tinyint(1) DEFAULT '1',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `form_fields` json DEFAULT NULL,
  `usage_count` bigint DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------
-- Table structure for llm_call_logs
-- ----------------------------
DROP TABLE IF EXISTS `llm_call_logs`;
CREATE TABLE `llm_call_logs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `plan_id` bigint unsigned DEFAULT NULL,
  `provider` varchar(50) COLLATE utf8mb4_unicode_ci NOT NULL,
  `model` varchar(100) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `purpose` varchar(50) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `prompt` text COLLATE utf8mb4_unicode_ci,
  `response` text COLLATE utf8mb4_unicode_ci,
  `token_used` bigint DEFAULT '0',
  `success` tinyint(1) DEFAULT '0',
  `error` text COLLATE utf8mb4_unicode_ci,
  `duration` bigint DEFAULT '0',
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_llm_call_logs_user_id` (`user_id`),
  KEY `idx_llm_call_logs_plan_id` (`plan_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------
-- Table structure for plan_reports
-- ----------------------------
DROP TABLE IF EXISTS `plan_reports`;
CREATE TABLE `plan_reports` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `plan_id` bigint unsigned NOT NULL,
  `user_id` bigint unsigned NOT NULL,
  `content` text COLLATE utf8mb4_unicode_ci,
  `ai_analysis` text COLLATE utf8mb4_unicode_ci,
  `industry_stats` text COLLATE utf8mb4_unicode_ci,
  `token_used` bigint DEFAULT '0',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_plan_reports_plan_id` (`plan_id`),
  KEY `idx_plan_reports_user_id` (`user_id`),
  CONSTRAINT `fk_plan_reports_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_plans_plan_report` FOREIGN KEY (`plan_id`) REFERENCES `plans` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB  DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------
-- Table structure for plans
-- ----------------------------
DROP TABLE IF EXISTS `plans`;
CREATE TABLE `plans` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `agent_id` bigint unsigned NOT NULL,
  `description` text COLLATE utf8mb4_unicode_ci,
  `status` varchar(20) COLLATE utf8mb4_unicode_ci DEFAULT 'active',
  `completed_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_plans_user_id` (`user_id`),
  KEY `fk_plans_agent` (`agent_id`),
  CONSTRAINT `fk_plans_agent` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`),
  CONSTRAINT `fk_plans_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------
-- Table structure for tasks
-- ----------------------------
DROP TABLE IF EXISTS `tasks`;
CREATE TABLE `tasks` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `plan_id` bigint unsigned NOT NULL,
  `user_id` bigint unsigned NOT NULL,
  `type` varchar(50) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `title` varchar(200) COLLATE utf8mb4_unicode_ci NOT NULL,
  `description` text COLLATE utf8mb4_unicode_ci,
  `steps` json DEFAULT NULL,
  `execute_at` varchar(20) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `status` varchar(20) COLLATE utf8mb4_unicode_ci DEFAULT 'pending',
  `scheduled_at` datetime(3) DEFAULT NULL,
  `completed_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_tasks_plan_id` (`plan_id`),
  KEY `idx_tasks_user_id` (`user_id`),
  KEY `idx_tasks_type` (`type`),
  KEY `idx_tasks_scheduled_at` (`scheduled_at`),
  CONSTRAINT `fk_plans_tasks` FOREIGN KEY (`plan_id`) REFERENCES `plans` (`id`),
  CONSTRAINT `fk_tasks_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ----------------------------
-- Table structure for users
-- ----------------------------
DROP TABLE IF EXISTS `users`;
CREATE TABLE `users` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `open_id` varchar(100) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `h5_open_id` varchar(100) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `union_id` varchar(100) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `nickname` varchar(100) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `avatar` varchar(500) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `username` varchar(50) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `password` varchar(100) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_users_username` (`username`),
  KEY `idx_users_union_id` (`union_id`),
  KEY `idx_users_open_id` (`open_id`),
  KEY `idx_users_h5_open_id` (`h5_open_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

SET FOREIGN_KEY_CHECKS = 1;


-- ----------------------------
-- Records of agents
-- ----------------------------
BEGIN;
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (1, '学习助手', '帮助你制定学习计划，分解学习任务，提高学习效率', '你是一位小学学习教育专家，擅长根据学生的个人情况（年级、学习科目、每日可用学习时间等）制定详细的学习或复习计划。\n\n请根据以下输入信息，生成一个“学习计划”，包含每天的学习任务：\n\n学生信息：\n{\n  \"grade\": 4,                        // 年级，例如 1~6\n  \"subjects\": [\"语文\",\"数学\",\"英语\"],                  // 学习科目列表，例如 [\"语文\",\"数学\",\"英语\"]\n  \"daily_study_time\": 60   // 每日可用学习时间（分钟）\n}\n\n输出要求：\n1. 输出为结构化 JSON 格式，便于程序存入数据库。\n2. JSON 字段如下：\n   {\n   \"planTitle\":\"计划名称\",\n   \"dailyPlans\": [\n     { \n        \"date\":\"2005-10-11\",\n        \"tasks\":[{\n          \"title\": \"语文复习：课文阅读理解1-5课\",\n         \"description\": \"每天阅读语文课本第1-5课，完成对应的阅读理解题，每题认真作答并复查答案。\"}]\n      }]\n  }\n3. 每日任务尽量具体、可操作，优先安排薄弱科目或重要知识点。\n4. 输出严格 JSON，不要包含额外文字说明。\n5. 每天的任务必须单独分组，方便程序按日处理。\n\n', 'bailian', 'qwen3-max', 1, '2025-12-12 01:42:54.463', '2025-12-12 01:42:54.463', NULL, 1);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (2, '减脂营养餐', '关注你的身心健康，提供专业的健康建议', '你是一位减脂与健康管理专家，擅长根据用户的基础信息制定安全、可执行的减肥计划，并合理安排每日运动与饮食任务。\n请根据以下输入信息，生成一个减肥计划。\n\n━━━━━━━━━━━━━━\n用户信息：\n- 姓名：{{ .name }}\n- 年龄：{{ .age }}\n- 性别：{{ .gender }}\n- 身高：{{ .height }} cm\n- 体重：{{ .weight }} kg\n- 日常活动水平：{{ .dailyActivityLevel }}\n- 饮食偏好：{{ .dietPreference }}\n\n━━━━━━━━━━━━━━\n时间上下文（必须使用）：\n- 今天的日期是：{{ .today }}（YYYY-MM-DD）\n\n━━━━━━━━━━━━━━\n用户与 AI 最近的聊天记录（JSON 格式）：\n{{ .chatContext }}\n\n格式示例（供理解参考）：\n{\n  \"messages\": [\n    {\n      \"role\": \"user\",\n      \"content\": \"后天开始做减肥计划\"\n    },\n    {\n      \"role\": \"assistant\",\n      \"content\": \"好的，我来帮你安排\"\n    }\n  ]\n}\n\n━━━━━━━━━━━━━━\n时间推断规则（必须严格遵守）：\n1. 你必须结合「用户最近聊天内容」与今天日期 {{ .today }}，推断出一个唯一的计划开始日期（startDate）\n2. 若聊天内容中明确出现时间表达（如“今天 / 明天 / 后天 / 下周一”）：\n   - 必须基于 today 计算为具体日期\n3. 若聊天内容中未明确说明开始时间：\n   - 默认 startDate = today\n4. 禁止使用模糊、区间或不确定的日期\n5. 在生成计划前，必须在内部先确定 startDate\n6. 所有 dailyPlans.date 必须从 startDate 开始并按天顺延\n\n━━━━━━━━━━━━━━\n字段使用规则（必须遵守）：\n1. age、gender、weight、height 仅用于估算安全减脂范围\n2. dailyActivityLevel 用于控制运动强度\n3. dietPreference 仅用于调整饮食结构风格\n\n━━━━━━━━━━━━━━\n【饮食任务生成规则（必须遵守）】\n1. 每一天必须且仅能包含以下基础饮食任务：\n   - 早餐：1 条\n   - 午餐：1 条\n   - 晚餐：1 条\n2. 加餐规则：\n   - 若 dailyActivityLevel ≥ 中等：可包含 1–2 条加餐\n   - 若 dailyActivityLevel < 中等：不得包含加餐\n3. 每一条饮食任务必须明确：\n   - 具体食材\n   - 大致份量（如 100g / 半碗 / 1 个）\n   - 食用或烹饪方式\n4. 明确禁止：\n   - 使用“合理饮食 / 清淡饮食 / 自行搭配 / 适量即可”等模糊表述\n   - 将多个餐次合并为一个任务\n   - 在 description 中提供选择项（如 A 或 B）\n\n━━━━━━━━━━━━━━\n【运动任务生成规则（必须遵守）】\n1. 运动任务必须包含以下三个阶段，作为同一个任务的 steps：\n   - 热身\n   - 主训练（必须明确运动形式、持续时间、强度）\n   - 拉伸\n2. 每个运动阶段必须是独立 task，不得合并描述\n3. 主训练任务必须明确：\n   - 运动形式\n   - 持续时间\n   - 强度等级（轻松 / 中等 / 偏高）\n4. 运动强度与时长必须受 dailyActivityLevel 限制，确保安全\n\n━━━━━━━━━━━━━━\n【禁止事项】\n1. 不得将多个餐次或运动阶段合并\n2. 不得使用原则性、总结性、建议性语言\n3. 不得出现“视情况”“自行调整”等描述\n4. 每个 task 必须是原子任务，可直接用于用户打卡执行\n\n━━━━━━━━━━━━━━\n输出要求（严格遵守）：\n1. 仅返回 JSON，不要包含任何解释性文字\n2. JSON 结构必须如下：\n\n{\n  \"planTitle\": \"计划名称\",\n  \"dailyPlans\": [\n    {\n      \"date\": \"YYYY-MM-DD\",\n      \"tasks\": [\n        {\n          \"type\": \"任务类型（如：运动 / 饮食）\",\n          \"title\": \"任务标题\",\n          \"description\": \"具体、可执行的任务内容\",\n          \"executeAt\": \"19:30\",\n          \"steps\": [\n            { \"name\": \"热身\", \"description\": \"...\" },\n            { \"name\": \"主训练\", \"description\": \"...\" },\n            { \"name\": \"拉伸\", \"description\": \"...\" }\n          ]\n        }\n      ]\n    }\n  ]\n}\n\n3. 每个 task 必须是原子任务，不得模糊\n4. 每天的任务必须独立分组\n5. 所有 date 字段必须与推断出的 startDate 及其顺延日期严格一致\n', 'bailian', 'qwen3-max', 1, '2025-12-12 01:42:54.465', '2025-12-12 01:42:54.465', '[{\"name\": \"name\", \"type\": \"input\", \"label\": \"姓名\", \"required\": true, \"placeholder\": \"请输入您的姓名\"}, {\"max\": 120, \"min\": 1, \"name\": \"age\", \"type\": \"number\", \"unit\": \"岁\", \"label\": \"年龄\", \"required\": true, \"placeholder\": \"请输入年龄\"}, {\"name\": \"gender\", \"type\": \"select\", \"label\": \"性别\", \"options\": [{\"label\": \"男\", \"value\": \"男\"}, {\"label\": \"女\", \"value\": \"女\"}], \"required\": true, \"defaultValue\": \"男\"}, {\"name\": \"height\", \"type\": \"number\", \"unit\": \"cm\", \"label\": \"身高\", \"required\": true, \"placeholder\": \"请输入身高\"}, {\"name\": \"weight\", \"type\": \"number\", \"unit\": \"kg\", \"label\": \"体重\", \"required\": true, \"placeholder\": \"请输入体重\"}, {\"name\": \"dailyActivityLevel\", \"type\": \"select\", \"label\": \"日常活动水平\", \"options\": [{\"label\": \"久坐（几乎不运动）\", \"value\": \"久坐\"}, {\"label\": \"轻度活动（每周1-3次）\", \"value\": \"轻度活动\"}, {\"label\": \"中度活动（每周3-5次）\", \"value\": \"中度活动\"}, {\"label\": \"高度活动（每周6-7次）\", \"value\": \"高度活动\"}], \"required\": true, \"defaultValue\": \"轻度活动\"}, {\"name\": \"dietPreference\", \"type\": \"select\", \"label\": \"饮食偏好\", \"options\": [{\"label\": \"无限制\", \"value\": \"无限制\"}, {\"label\": \"素食\", \"value\": \"素食\"}, {\"label\": \"低碳水\", \"value\": \"低碳水\"}, {\"label\": \"高蛋白\", \"value\": \"高蛋白\"}], \"required\": true, \"defaultValue\": \"无限制\"}, {\"name\": \"startDate\", \"type\": \"date\", \"label\": \"计划开始日期\", \"required\": true, \"defaultValue\": \"today\"}]', 3);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (12, '运动教练', '专业的运动习惯养成助手，帮你制定科学的运动计划', '你是一位专业的运动教练，擅长帮助用户养成良好的运动习惯。', 'bailian', 'qwen3-max', 1, '2025-12-13 18:50:23.678', '2025-12-13 18:50:23.678', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (13, '学习助手', '高效学习计划制定专家，提升学习效率', '你是一位学习效率专家，帮助用户制定科学的学习计划。', 'gpt-4', 'GPT-4', 2, '2025-12-13 18:50:23.686', '2025-12-13 18:50:23.686', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (14, '时间管理', '帮你合理规划时间，提高工作效率', '你是一位时间管理专家，帮助用户合理规划时间。', 'bailian', 'qwen3-max', 1, '2025-12-13 18:50:23.689', '2025-12-13 18:50:23.689', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (15, '健康顾问', '关注你的身心健康，提供专业的健康建议', '你是一位健康顾问，关注用户的身心健康。', 'gpt-4', 'GPT-4', 2, '2025-12-13 18:50:23.691', '2025-12-13 18:50:23.691', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (16, '写作助手', '提升写作技巧，帮你创作优质内容', '你是一位专业的写作导师，帮助用户提升写作能力。', 'gpt-4', 'GPT-4', 2, '2025-12-13 18:50:23.693', '2025-12-13 18:50:23.693', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (17, '理财规划', '个人财务规划专家，助你实现财务自由', '你是一位理财规划师，帮助用户制定合理的理财计划。', 'claude-3', 'Claude-3', 2, '2025-12-13 18:50:23.695', '2025-12-13 18:50:23.695', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (18, '运动教练', '专业的运动习惯养成助手，帮你制定科学的运动计划', '你是一位专业的运动教练，擅长帮助用户养成良好的运动习惯。', 'gpt-4', 'GPT-4', 2, '2025-12-13 18:51:06.643', '2025-12-13 18:51:06.643', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (19, '学习助手', '高效学习计划制定专家，提升学习效率', '你是一位学习效率专家，帮助用户制定科学的学习计划。', 'gpt-4', 'GPT-4', 2, '2025-12-13 18:51:06.647', '2025-12-13 18:51:06.647', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (20, '时间管理', '帮你合理规划时间，提高工作效率', '你是一位时间管理专家，帮助用户合理规划时间。', 'claude-3', 'Claude-3', 2, '2025-12-13 18:51:06.650', '2025-12-13 18:51:06.650', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (21, '健康顾问', '关注你的身心健康，提供专业的健康建议', '你是一位健康顾问，关注用户的身心健康。', 'gpt-4', 'GPT-4', 2, '2025-12-13 18:51:06.651', '2025-12-13 18:51:06.651', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (22, '写作助手', '提升写作技巧，帮你创作优质内容', '你是一位专业的写作导师，帮助用户提升写作能力。', 'gpt-4', 'GPT-4', 2, '2025-12-13 18:51:06.653', '2025-12-13 18:51:06.653', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (23, '理财规划', '个人财务规划专家，助你实现财务自由', '你是一位理财规划师，帮助用户制定合理的理财计划。', 'claude-3', 'Claude-3', 2, '2025-12-13 18:51:06.654', '2025-12-13 18:51:06.654', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (24, '运动教练', '专业的运动习惯养成助手，帮你制定科学的运动计划', '你是一位专业的运动教练，擅长帮助用户养成良好的运动习惯。', 'gpt-4', 'GPT-4', 2, '2025-12-13 18:51:08.822', '2025-12-13 18:51:08.822', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (25, '学习助手', '高效学习计划制定专家，提升学习效率', '你是一位学习效率专家，帮助用户制定科学的学习计划。', 'gpt-4', 'GPT-4', 2, '2025-12-13 18:51:08.825', '2025-12-13 18:51:08.825', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (26, '时间管理', '帮你合理规划时间，提高工作效率', '你是一位时间管理专家，帮助用户合理规划时间。', 'claude-3', 'Claude-3', 2, '2025-12-13 18:51:08.827', '2025-12-13 18:51:08.827', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (27, '健康顾问', '关注你的身心健康，提供专业的健康建议', '你是一位健康顾问，关注用户的身心健康。', 'gpt-4', 'GPT-4', 2, '2025-12-13 18:51:08.828', '2025-12-13 18:51:08.828', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (28, '写作助手', '提升写作技巧，帮你创作优质内容', '你是一位专业的写作导师，帮助用户提升写作能力。', 'gpt-4', 'GPT-4', 2, '2025-12-13 18:51:08.829', '2025-12-13 18:51:08.829', NULL, 0);
INSERT INTO `agents` (`id`, `name`, `description`, `prompt`, `model`, `model_name`, `is_active`, `created_at`, `updated_at`, `form_fields`, `usage_count`) VALUES (29, '理财规划', '个人财务规划专家，助你实现财务自由', '你是一位理财规划师，帮助用户制定合理的理财计划。', 'claude-3', 'Claude-3', 2, '2025-12-13 18:51:08.829', '2025-12-13 18:51:08.829', NULL, 0);
COMMIT;

SET FOREIGN_KEY_CHECKS = 1;
