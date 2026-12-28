---
kb_id: "doc_0_1645"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "频道整合修改"
title: "频道文件(cfg)详细翻译解读"
author: "玲珑"
pub_time: "2023-05-15 18:34:12"
views: 1753
replies: 0
---

gc_no = 3011 游戏SERVER分流(频道)
server_type = 0
channel_no = 11 分流(频道)编号
channel_name = ch.11 分流(频道)名称(在游戏中显示)
ip = 127.1.135.202 游戏SERVER IP
tcp_port = 10011 game server使用的 TCP port
udp_port = 11011 game server使用的 UDP port

udp_ip_of_monitor = 127.0.0.1 monitor server IP
udp_port_of_monitor = 30303
tcp_port_of_monitor = 30303

udp_ip_of_doublecheck = 127.0.0.1 cut off server设定
udp_port_of_doublecheck = 30703

udp_ip_of_statistic = 127.0.0.1 指标server ip
udp_port_of_statistic = 30503

udp_ip_of_guild = 127.0.0.1 公会SERVER IP
udp_port_of_guild = 30403
tcp_port_of_guild = 30403

udp_ip_of_channel = 127.0.0.1 分流中继server IP
udp_port_of_channel = 7000
tcp_port_of_channel = 7000

exchange_server_ip = 127.0.0.1 玩家切换分流时使用
exchange_server_port = 20011

udp_ip_of_hades = 127.1.135.202
udp_port_of_hades = 31003
tcp_port_of_hades = 31003

auction_server_ip = 127.0.0.1
auction_server_port = 30803

cera_auction_server_ip = 127.0.0.1
cera_auction_server_port = 30603

ipg_ip = 125.77.172.150 billing server位置
nxj_ipg_ip = 125.77.172.150
nxj_ipg_port = 9006

relay_ip = 125.77.172.150 relay使用 IP
relay_tcp_port = 7200 relay server使用 TCP port
relay_udp_port = 7200 relay server使用UDP port

stun_ip= 125.77.172.150 stun ip 登录
stun_ip= 125.77.172.150 stun ip 登录
stun_ip= 125.77.172.150 stun ip 登录
stun_port=2311 stun 使用PORT(必须使用2个以上)
stun_port=2312 stun 使用PORT (stun Port 只使用一个时,client Port 无法被传达)
stun_port=2313

lls_keys = 3240332317335214766634233322344377569967 eth Mac 的相关设定– 设定皆为neople提供

//chatting_server_ip = 127.0.0.1
//chatting_server_port = 40404
//social_event_server_ip = 127.0.0.1
//social_event_server_tcp_port = 40405
//mobile_server_ip = 127.0.0.1
//mobile_server_port = 30809
community_server_ip = 127.0.0.1
community_server_port = 31100
//nexon_billing_ip = 127.0.0.1
//nexon_billing_port = 36500

db_thread_count = 300 DB 连结数
master_db_ip = 127.0.0.1
master_db_port = 3306
master_db_acc = game
master_db_pwd = 20e35501e56fcedbe8b10c1f8bc3595be8b10c1f8bc3595b
master_db_name = d_taiwan

server_group = 3 设定游戏SERVER组
fatigue_time = 06 疲劳度重置时间 (早上6点)
avatar_time = 60 不使用
max_user_num = 60000 各分流的玩家数量

db_tbl_file = db_info_tw

header_classification = 0 1
header_msg_no = 5 1
header_sLength = 1 4
//header_garvage = 6 1
header_checksum = 7 4
header_sequence = 11 2
header_load_interval = 10
header_mangled_length = 13

libserverlib_config_name = ServerLab#22001

script_dir = ./Script/
//stand_alone = yes
scriptpacks = yes
process_sequence = 11

//光尘QQ：23496596
