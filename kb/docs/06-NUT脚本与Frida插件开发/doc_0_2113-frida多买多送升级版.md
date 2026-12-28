---
kb_id: "doc_0_2113"
domain: "doc"
domain_name: "技术文档"
topic: "06-NUT脚本与Frida插件开发"
category: "frida插件"
title: "frida多买多送升级版"
author: "青梅煮酒"
pub_time: "2025-04-09 10:23:53"
views: 1224
replies: 24
---

// sql语句 --- 去frida 数据库执行

CREATE TABLE `rewards_for_bundle_purchase` (

`id` int(11) NOT NULL AUTO_INCREMENT,

`purchase_quantity` int(11) DEFAULT '0',

`account_id` varchar(255) DEFAULT NULL,

PRIMARY KEY (`id`)

) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

// 游戏事件添加

if (game_event == 'BuyCashItem') {

// 商城购买物品id

var buy_cash_item_id = parseInt(group[15]);

// 1430468296 道具id

if (buy_cash_item_id === 1430468296) {

deepWinterBonus(user);

rewards_for_bundle_purchase_(user);

}

}

// 统一发送奖励信息的函数

function sendRewardMessages(user, purchaseQuantity) {

var rewards = [

{id: 1, name: "深冬礼包7折优惠券", quantity: 1, bindType: "账号绑定"},

{id: 2, name: "深冬惊喜礼盒", quantity: 1, bindType: "可交易"},

{id: 3, name: "希望之宝珠礼盒", quantity: 1, bindType: "账号绑定"},

{id: 4, name: "深冬惊喜礼盒", quantity: 1, bindType: "可交易"},

{id: 5, name: "（宠物蛋）光明圣麒麟", quantity: 1, bindType: ""},

{id: 6, name: "+10增幅券", quantity: 1, bindType: "可交易"},

{id: 7, name: "黄金增幅书", quantity: 2, bindType: "可交易"},

{id: 8, name: "梦想白金徽章", quantity: 1, bindType: "账号绑定"},

{id: 9, name: "稀有克隆装扮兑换券", quantity: 1, bindType: "账号绑定"},

{id: 10, name: "天之骄子·悟", quantity: 1, bindType: ""},

{id: 11, name: "深冬惊喜礼盒", quantity: 1, bindType: "可交易"}

];

api_CUser_SendNotiPacketMessage(user, "--- 奖励情况 ---", 2);

rewards.forEach(function (reward) {

var rewardQuantity = Math.min(purchaseQuantity, reward.id);

var message = "(" + rewardQuantity + "/" + reward.id + ") " + reward.name + " *" + reward.quantity;

if (reward.bindType) {

message += "【" + reward.bindType + "】";

}

api_CUser_SendNotiPacketMessage(user, message, 2);

});

}

// 处理多买多送的函数

function processBuyMoreGetMore(user) {

var getAccId = CUser_get_acc_id(user);

var purchaseQuantity = select_rewards_for_bundle_purchase_by_account_id(getAccId);

// 如果购买数量存在，则更新数量

if (purchaseQuantity !== -1) {

purchaseQuantity = parseInt(purchaseQuantity) + 1;

api_MySQL_exec(mysql_frida, 'UPDATE rewards_for_bundle_purchase SET purchase_quantity=' + purchaseQuantity + ' WHERE account_id=' + getAccId + ';');

}

// 获取更新后的购买数量

purchaseQuantity = select_rewards_for_bundle_purchase_by_account_id(getAccId);

// 物品ID和购买数量的映射

var rewards = {

1: [[1430468309, 1]], // 七折卷

2: [[1430468300, 1]], // 深冬惊喜

3: [[1430468315, 1]], // 希望之宝珠

4: [[1430468300, 1]], // 惊喜礼盒

5: [[1430468310, 1]], // 金麒麟

6: [[1430468303, 1]], // +10增幅

7: [[8238, 2]], // 增幅 *2

8: [[1430468300, 1], [1430468314, 1]], // 梦想白金/惊喜

9: [[1430468300, 1], [1430468312, 1]], // 梦想白金/克隆

10: [[1430468313, 1]], // 金称号

};

// 如果购买数量大于等于11，发放惊喜礼盒

if (purchaseQuantity >= 11) {

rewards[11] = [[1430468300, 1]]; // 惊喜礼盒

}

// 发放奖励

if (rewards[purchaseQuantity]) {

api_CUser_Add_Item_list(user, rewards[purchaseQuantity]);

}

}

// 处理礼包奖励的函数

function rewards_for_bundle_purchase_(user) {

var accId = CUser_get_acc_id(user);

var purchaseQuantity = select_rewards_for_bundle_purchase_by_account_id(accId);

// 如果没有购买记录，插入新数据

if (purchaseQuantity === -1) {

api_MySQL_exec(mysql_frida, "INSERT INTO rewards_for_bundle_purchase (account_id) VALUES ('" + accId + "');");

purchaseQuantity = 0; // 设置为0

api_CUser_SendNotiPacketMessage(user, "深冬：万灵赐福礼包购买数量 0", 2);

} else {

api_CUser_SendNotiPacketMessage(user, "深冬：万灵赐福礼包购买数量 " + purchaseQuantity, 2);

}

// 发送奖励信息

sendRewardMessages(user, purchaseQuantity);

}

/** ----------------------------------------查询语句------------------------------------------------ */

function select_rewards_for_bundle_purchase_by_account_id(account_id) {

if (api_MySQL_exec(mysql_frida, "select purchase_quantity from rewards_for_bundle_purchase where account_id=" + account_id + ";")) {

if (MySQL_get_n_rows(mysql_frida) == 1) {

if (MySQL_fetch(mysql_frida)) {

var count = api_MySQL_get_str(mysql_frida, 0);

return count;

}

}

}

return -1;

}

function select_rewards_for_bundle_purchase_by_account_id_count(account_id) {

if (api_MySQL_exec(mysql_frida, "select count(*) from rewards_for_bundle_purchase where account_id=" + account_id + ";")) {

if (MySQL_get_n_rows(mysql_frida) == 1) {

if (MySQL_fetch(mysql_frida)) {

var count = api_MySQL_get_str(mysql_frida, 0);

return count;

}

}

}

return 0;

}

// 角色登入登出处理

function hook_user_inout_game_world() {

Interceptor.attach(ptr(0x86C4E50),

{

onEnter: function (args) {

this.user = args[1];

},

onLeave: function (retval) {

// 多买多送账号

rewards_for_bundle_purchase_(this.user);

}

});

//角色退出时处理函数

Interceptor.attach(ptr(0x86C5288),

{

onEnter: function (args) {

var user = args[1];

//console.log('[GameWorld::leave_game_world] user=' + user);

},

onLeave: function (retval) {

}

});

}

// 挂载 到start()

// 登入

hook_user_inout_game_world()
