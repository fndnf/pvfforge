---
kb_id: "doc_0_2063"
domain: "doc"
domain_name: "技术文档"
topic: "06-NUT脚本与Frida插件开发"
category: "frida插件"
title: "frida插件如何配置及使用"
author: "玲珑"
pub_time: "2024-04-20 21:40:18"
views: 7881
replies: 8
---

插件资源：

https://pan.baidu.com/s/1976kaAj4iDfEQbO7wDkjpA?pwd=dkz2

感谢神牛、茉莉、清风等大佬编写的此插件！！下面是教程和部分功能！！

如何安装：

 "frida_config.json"

 "frida-gadget-15.2.1-linux-x86.config"

 "frida-gadget-15.2.1-linux-x86.so"

 "server_helper.js"

 1.将以上四个文件上传至服务端game文件夹

 2.打开"frida_config.json"，将里面的数据库账号密码改成自己的数据库账号密码（一定要改，不然部分功能会时效）。

 3.打开"server_helper.js"，用搜索功能找到所有"192.168.200.131"这个IP，改成自己服务器的IP（一定要改，不然部分功能会时效）。

 4.在服务端根目录（/<root>)找到root文件夹，打开后找到"run"文件（部分是dprun文件）。

 5.打开或右键编辑"run"文件（部分是dprun），翻到最下面一栏。

 将“./df_game_r siroco11 start &”

改成"LD_PRELOAD="/home/neople/game/frida-gadget-15.2.1-linux-x86.so" ./df_game_r siroco11 start &”（siroco11是你服务器的频道）

 如果装了DP插件。

改成"LD_PRELOAD="/dp2/libdp2pre.so ./frida-gadget-15.2.1-linux-x86.so" ./df_game_r siroco11 start &”

（这样写老版本2.5DP可用，新版本自行研究测试）

 6.以上步骤完成，重跑五国上线测试即可。

热重载开启：

 打开root文件夹，找到"stop"文件并打开或右键编辑，全部带有 *pid 这样得字符的一行删除。

删除后就不用跑五国，可以直接修改frida插件内容了

"server_helper.js"文件：

 里面的代码功能能看懂的可以自己尝试改，看不懂就不管直接用即可。

目前已知功能：

 每晚8点开启怪物攻城（轻量云可能不行）

 时装镶嵌（需要0725exe）

 幸运点1-99999开启

 解除每日创建角色数量限制

 绝望塔金币修复

 赛丽亚房间互通

 在线泡点功能

 离线奖励功能（金币+经验）

 自定义GM指令:[已开启 完成已接任务(//rwwc) 重置任务(//czrw) 获得物品(//item 物品代码 数量) 城镇瞬移(//move 地图代码 城镇代码 x轴 y轴) 自定义等级(//lv 等级)]

 全员开启GM权限

 （应该还有其他小功能，自行发掘）
