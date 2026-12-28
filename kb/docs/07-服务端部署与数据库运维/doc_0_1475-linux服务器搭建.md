---
kb_id: "doc_0_1475"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "服务器部署"
title: "linux服务器搭建"
author: "学院搬运工"
pub_time: "2023-05-10 13:05:07"
views: 3674
replies: 1
---

By:小巴1996

http://tieba.baidu.com/p/4211925424

安装 centos 6.5

安装winscp 上传端文件 安装putty

安装mysql数据库 yum install -y mysql mysql-server mysql-devel

重启数据库service mysqld restart

检查端口 3306 netstat -an | grep tcp

登陆 mysql 账号game 密码空 mysql -u game -p

解压端文件

修改权限

chmod -R 777 /var/lib/mysql

chmod -R 777 /home

数据库开机启动 chkconfig mysqld on

关闭防火墙 chkconfig iptables off

安装navicat

登录数据库 game uu5!^%jg

修改d taiwan-》db connect ip为本机ip

geo allow 修改允许ip * CN auto

安装geoip yum -y install gcc gcc-c++ make zlib-devel

进入Geo-1.4.8文件夹 cd /home/GeoIP-1.4.8

./configure

make

make check

make install

安装成功后上传端文件 /usr/local/lib 添加捷径

chmod -R 777 /usr/local/lib

libnxencryption.so文件放入lib文件夹

修改服务端的ip

\home\dxf\auction\cfg \ auction_cain.cfg

\home\dxf\bridge\cfg \bridge.cfg

\home\dxf\dbmw_guild\cfg\dbmw_gld_cain.cfg

\home\dxf\dbmw_guild\table\server_config.tbl

\home\dxf\dbmw_mnt\cfg\dbmw_mnt_cain.cfg

\home\dxf\dbmw_mnt\table\server_config.tbl

\home\dxf\dbmw_stat\cfg\dbmw_stat_cain.cfg

\home\dxf\dbmw_stat\table\server_config.tbl

\home\dxf\game\cfg\cain01.cfg

\home\dxf\game\cfg\db_info_tw.cfg

\home\dxf\guild\cfg\gld_cain.cfg

\home\dxf\guild_P\cfg\gld_cain.cfg

\home\dxf\manager\table\server_config.tbl

\home\dxf\monitor\cfg\mnt_cain.cfg

\home\dxf\monitor_P\cfg\mnt_cain.cfg

\home\dxf\point\cfg\point_cain.cfg

\home\dxf\relay\cfg\relay_200.cfg

\home\dxf\relay\cfg\relay_201.cfg

\home\dxf\relay\cfg\relay_202.cfg

\home\dxf\relay\cfg\relay_203.cfg

\home\dxf\relay\cfg\relay_204.cfg

\home\dxf\relay\cfg\relay_205.cfg

\home\dxf\relay\cfg\relay_777.cfg

\home\dxf\statics_P\table\server_config.tbl

改192.168.200.131为本机ip

上传run和stop文件到root文件夹

chmod -R 777 /root

替换登录器 oemkey

重启 reboot

./run

有的centos 缺少相应支持库

缺少ld-linux.so.2库 yum install glibc.i686

缺少zlib库 yum install zlib.i686

缺少so6库 yum whatprovides libstdc++.so.6 yum install libstdc++-4.4.7-xx.el6.i686

vi /etc/sysconfig/network-scripts/ifcfg-eth0

DEVICE=eth0

BOOTPROTO=static

BROADCAST=192.168.0.255

HWADDR=00:07:E9:05:E8:B4

IPADDR=12.168.0.33

NETMASK=255.255.255.0
