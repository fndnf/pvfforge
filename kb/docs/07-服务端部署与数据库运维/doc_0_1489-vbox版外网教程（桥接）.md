---
kb_id: "doc_0_1489"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "外网教程"
title: "vbox版外网教程（桥接）"
author: "学院搬运工"
pub_time: "2023-05-11 21:55:18"
views: 1046
replies: 0
---

By:FC杀手

http://tieba.baidu.com/p/4380519562

1,修改路由器中,子网掩码.改成255.255.0.0

2,静态地址分配

{

首先在vbox输入ifconfig 查看网卡mac地址

然后在路由器中静态分配IP地址.

}

添加后,务必要点[保存并应用]按钮

3,将Vbox版,设置--网络设置 修改为桥接网卡.

蔷薇季er: 友情提示 禁用vb host-only 那个 网卡。。。

蔷薇季er: 友情提示+1 置顶的vbox服务器配置： IP：192.168.56.10 用户名 root 密码 123123

vi /etc/sysconfig/network-scripts/ifcfg-eth0

编辑这个文件

将网络获取访问改为dhcp (按上面的图输入即可.)

蔷薇季er: 友情提示 vi i键进入编辑模式 编辑完成后 esc键 :wq保存退出

在Vbox上重启网络服务.(service network restart)

然后查看下新IP (ifconfig)

ping下路由器,或者ping下百度之类的.看看是否能通 能通表示OK

蔷薇季er: 友情提示 ctrl+c 停止ping

到这步已经能实现单机玩了.

要实现外网,只需要一步.

在路由器中将vbox设置为DMZ主机或者端口映射

只需要映射

7001

10013

两个端口即可.

需要那种账号密码登录器登录的,需要额外转发mysql的端口3306.

如果通过bat登录则不需要.

如果不会linux 命令vi编辑.那么用winscp或者filezilla 把服务器文件复制到本地,编辑后上传覆盖.网上有很多教程.不多言

补充

第一步,如果路由器没办法改子网掩码(该考虑换路由了)

那么将路由器的IP地址修改为192.168.56.1不改子网掩码. 后续步骤一样!
