---
kb_id: "doc_0_1800"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "问题解决列表"
title: "修复刷D券Bug"
author: "学院搬运工"
pub_time: "2023-07-13 21:23:13"
views: 1600
replies: 0
---

用数据库软件navicat连接数据库~~~~~~~~~~~~~~~

连接数据库按F6，复制下面代码粘贴进去按回车就行了。注意讲解一下

（外挂只能刷满点券，无法自定义点券数量！ 下面代码是超过20亿点券会自动清0！所以你自己充值满点券应该也会清0，不要超过20亿即可！）

CREATE DATABASE IF NOT EXISTS `taiwan_billing`;

USE `taiwan_billing`;

DROP TRIGGER IF EXISTS `cash_cera`;

CREATE TRIGGER `cash_cera` BEFORE UPDATE ON `cash_cera`

FOR EACH ROW IF (new.cera >= 2000000000 OR new.cera <= 0 ) THEN SET new.cera = 0;END IF;

DROP TRIGGER IF EXISTS `cash_cera_point`;

CREATE TRIGGER `cash_cera_point` BEFORE UPDATE ON `cash_cera_point`

FOR EACH ROW IF (new.cera_point >= 2000000000 OR new.cera_point <= 0 ) THEN SET new.cera_point = 0;END IF;

CREATE DATABASE IF NOT EXISTS `taiwan_cain`;

USE `taiwan_cain`;

DROP TRIGGER IF EXISTS `tutorial_skip`;

CREATE TRIGGER `tutorial_skip` BEFORE INSERT ON `charac_stat` FOR EACH ROW begin set new.tutorial_flag=-1; end;
