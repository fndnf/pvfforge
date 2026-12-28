---
kb_id: "doc_0_1473"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "服务器部署"
title: "centos5.8物理机服务器部署成功"
author: "学院搬运工"
pub_time: "2023-05-10 13:04:27"
views: 5072
replies: 0
---

By：anodynee

http://tieba.baidu.com/p/4243600548

以前一直在吧里做伸手党来着，主要是没有实战经验。这次架设服务器成功后和大家分享一下，胜利的成果。

首先精简系统(忘了那个大神教程里的东西了,可做可不做,机器好的可以略过此步骤)

yum remove Deployment_Guide-en-US finger cups-libs cups ypbind

yum remove bluez-libs desktop-file-utils ppp rp-pppoe wireless-tools irda-utils

yum remove sendmail* samba* talk-server finger-server bind* xinetd

yum remove nfs-utils nfs-utils-lib rdate fetchmail eject ksh mkbootdisk mtools

yum remove syslinux tcsh startup-notification talk apmd rmt dump setserial portmap yp-tools

yum groupremove "Mail Server" "Games and Entertainment" "X Window System" "X Software Development"

yum groupremove "Development Libraries" "Dialup Networking Support"

yum groupremove "Games and Entertainment" "Sound and Video" "Graphics" "Editors"

yum groupremove "Text-based Internet" "GNOME Desktop Environment" "GNOME Software Development"

yum clean all #清理全部缓存文件

chkconfig iptables off 关闭防火墙

改IP 步骤请自行度娘(建议:和纯端默认Ip相同)

sestatus #先执行看seLinux状态，如果不是disabled，就需要执行下面步骤，否则不要执行

vi /etc/selinux/config

SELINUX=disabled #禁用SeLinux

SELINUX=enforcing #使用SeLinux

vi /etc/modprobe.conf #打开文件，把下面两行加到最后

alias net-pf-10 off

alias ipv6 off

改完之后不会退出的.友情提示:按ESC.输入:WQ 是在弄不明白的 直接用winscp修改

reboot 重启

系统搞定下面开始安装服务端相关软件

安装32位支持库

yum install xulrunner.i686

yum install libXtst.i686

本人亲测5.8不需要安装这个,系统本身自带.可略过此步骤.

附:终于知道为啥都用5.8了.其他系统可能需要安装,我试过6.3是需要安装的.

安装GCC

yum -y install gcc

yum -y install gcc-c++

yum install make

-- 或者 yum groupinstall "Development Tools"

-- 或者 yum install gcc gcc-c++ kernel-devel

安装 lnmp

tar zxf lnmp1.2-full.tar.gz && cd lnmp1.2-full && ./install.sh lnmp

百度 lnmp1.2-full.tar.gz 下载之后 上传到服务器中。运行上面 步骤

所有提示一路回车.(都是默认选项)

看网速快慢.本人30兆宽带,下载更新时间大概40分钟左右.安装完成

完成之后打开IE浏览器输入服务器IP地址。如果出PHP探针了，恭喜，表示安装成功。这个探针很有用在后面还可以用的到哦。

注:LNMP安装完成之后数据库的默认路径为/usr/local/mysql/var

lnmp stop 停止服务

chkconfig iptables off 关闭防火墙

上传数据库 服务端 别的教程都有方法。

修改my.cnf

[mysqld] 后加入

vi my.cnf

default-storage-engine=InnoDB这行代码要和你原先MY.cnf的一致。对比一下就知道了

解压覆盖数据库

重复点

cd /usr/local/mysql

chown -R mysql.mysql .

su - mysql

cd /usr/local/mysql

scripts/mysql_install_db

/usr/local/mysql/bin/mysqld_safe --user=mysql & [1] 11767

lnmp mysql start 启动数据库

如果出现什么什么 错误 请重复上面代码，各种方法重复，比如重启之后。

lnmp mysql start 启动数据库

成功启动之后。可以利用PHP探针页面最后 MySQL数据库连接检测 一栏测试连接是否成功，账号密码都烂大街了。请自行复制粘贴.

解压服务端至HOME文件夹内

安装GeoIP

进入GeoIP-1.4.8目录

cd /home/GeoIP-1.4.8

执行

./configure

make

make check

make install

安装后 用winscp链接

将 usr/local/lib下面的

libGeoIP.so.1

libGeoIP.so.1.4.8

libGeoIP.so

删除

ps.三个文件变成链接的了 全部删掉 重新拉进去相应文件

纯端目录

lib下

libnxencryption.so

这三个是链接文件

名字libGeoIP.so.1 位置 /usr/local/lib/libGeoIP.so.1

名字libGeoIP.so.1.4.8 位置 /usr/local/lib/libGeoIP.so.1.4.8

名字libGeoIP.so 位置 /usr/local/lib/libGeoIP.so

/usr/local/lib

libGeoIP.so.1 libGeoIP.so.1.4.8 libGeoIP.so

三个正常文件 不是链接

/usr/local/share/GeoIP

GeoIP.dat 这个也是原样拉过来

重点来了,为了保证程序执行时对库的定位，在 /etc/ld.so.conf 中进行了库搜索路径的设置之后，还必须要运行 /sbin/ldconfig 命令更新 /etc/ld.so.cache 文件之后才可以。ldconfig ,简单的说，它的作用就是将/etc/ld.so.conf列出的路径下的库文件缓存到/etc/ld.so.cache 以供使用。因此当安装完一些库文件，(例如刚安装好glib)，或者修改ld.so.conf增加新的库路径后，需要运行一下 /sbin/ldconfig使所有的库文件都被缓存到ld.so.cache中，如果没做，即使库文件明明就在/usr/lib下的，也是不会被使用的，结果编译过程中报错.

别忘了 修改文件夹权限为777

好的 祝大家元旦快乐.

感觉2G内存已经是最低配置了，服务端运行时就已经用去80%内存了。服务器启动时大概用90%多

08年的联想笔记本......

上面有段错误在这里更改一下。

改完之后不会退出的朋友.友情提示:按ESC.输入:wq （看好是 冒号 丘 达不溜 LINUX是区分大小写的）实在弄不明白的 直接用winscp修改
