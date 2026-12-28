---
kb_id: "doc_0_1490"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "外网教程"
title: "基于完美DAF Vbox版本单库外网教程"
author: "学院搬运工"
pub_time: "2023-05-11 21:57:20"
views: 1211
replies: 0
---

By:捥她手

http://tieba.baidu.com/p/4152761359?share=9105&fr=share

1：登录你的路由器

2：找到LAN口设置 修改LAN口参数 为 192.168.56.1 保存 重启路由器

3：检查本地连接IP 是否修改成功为 192.168.56.xx 不要在意xx 成功就是修改ok

温馨提示：我在测试的时候修改 LAN口参数 成 192.168.56.1 导致无法登录进入路由器设置

所以请把端口映射提前搞好！我不知道你会不会出现和我相同的问题

我的解决办法是！我的路由器有配套的安卓应用！我登录器进去从中修改映射IP

如果实在弄不好！就请放弃! 然后恢复路由器出厂设置

4：设置桥接网络

5：启动你的虚拟机

温馨提示：如果出现无法创建任务请下载 稳定版 VirtualBox

打开箭头所指这些工具哪位放 VirtualBox端的已经打包好了请自己下载不要问我要

7：打开这个文件

8：登录进去 如果登录不进去请看 第三 四 俩步

9：找到/etc/sysconfig 这个目录下的 network 这个文件将其打开

吧里面的内容全部删除然后修改成

NETWORKING=yes

NETWORKING_IPV6=no

HOSTNAME=www.abc.com

GATEWAY=192.168.56.1 （路由器IP）就是上面修改的 LAN口 的IP参数

10：找到 /etc/sysconfig/network-scripts 目录下的 ifcfg-eth0 这个文件打开

删除里面所有内容修改成

# Intel Corporation 82540EM Gigabit Ethernet Controller

DEVICE=eth0

BOOTPROTO=static

BROADCAST=192.168.56.255

IPADDR=192.168.56.10

NETMASK=255.255.255.0

NETWORK=192.168.56.0

GATEWAY=192.168.56.1

ONBOOT=yes

USERCTL=yes

11：因为我做的是单库 所以请 找到 /home/neople/channel/cfg 目录下的 channel 这个文件打开并修改

12：找到 /home/neople/game/cfg 这个目录 siroco11 这个文件 siroco52 这个文件 我不使用56线所以就不用修改 修改方法和 前俩个一样

打开siroco11.cfg siroco52.cfg 同理 56 也同理

修改 看仔细找对了

ip=

udp_ip_of_hades = 你外网的IP

ipg_ip = 你外网的IP

nxj_ipg_ip = 你外网的IP

relay_ip = 你外网的IP

stun_ip= 你外网的IP

stun_ip= 你外网的IP

stun_ip= 你外网的IP 外面ip怎么查上面教过了

13：然后就是在game 目录下 替换你要用到的 秘钥 PVF 这些都懂吧？？？？ 不用多说吧

然后 找到这个目录 /home/neople 拉到最下面 有个run的 文件打开他 拉到最下面

rm -rf /home/neople/game/log/*

sleep 2

./df_game_r siroco11 start & 启动11线

sleep 2

./df_game_r siroco52 start & 启动52线

sleep 2

./df_game_r siroco56 start & 启动56线

不用的直接删除掉

然后保存

在第一次做的时候我发现我以前接触到的都是

1 1

2 2

3 3

4 4

我不知道这个为什么不同！

都是

2

2

2

然后我就给修改成了

rm -rf /home/neople/game/log/*

sleep 1

./df_game_r siroco11 start & 启动11线

sleep 2

./df_game_r siroco52 start & 启动52线

然后我启动的时候发现只启动了4国 俩线就是8国

在然后我上游戏一切正常 没上面影响

游戏的PKC 工会 等等等我就不多说了 全是修复好的 再次感谢分享此端的大神 万分感谢

14：然后我们回到

点击单库一键 然后他就自己启动了

这个挺简单的也不用 stop stop 在run 点击 一键关闭 在点一次一键关闭 效果和 俩次 stop 一样 然后在点击

单库一键启动 他就自己run 启动了 啰嗦了 哈哈哈

如果你按照我的步骤来 95%成功

不成功的可能就是 你上面地方弄错了 或者你没有公网ip

有什么问题可以提问 我看见了就回答

网卡桥接

ifcfg-eth0的ip 修改为X.X.X.X(你想使用的ip和路由器一个ip段） 网关就是路由器地址

find /home/neople/ -name '*.cfg' -exec sed -i 's/192.168.56.10/X.X.X.X/g' {} \;

find /home/neople/ -name '*.tbl' -exec sed -i 's/192.168.56.10/X.X.X.X/g' {} \;

设置DMZ 即可
