---
kb_id: "doc_0_2026"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "服务器部署"
title: "服务端CPU占用过高的优化 （centos7.9 亲测有效）"
author: "玲珑"
pub_time: "2024-02-05 10:14:03"
views: 2075
replies: 0
---

前提：常见的服务端一键端跑run后，CPU总是占用过高，想在服务器上搞点别的服务但是卡的不行

参考帖子（@NIKOLAI82）：https://tieba.baidu.com/p/8091187609?pid=145832227388&cid=148671874604#145832227388l

服务端优化包

链接: https://pan.baidu.com/s/18O6kCjrED6bP23oFQuRvjg?pwd=3i3c 提取码: 3i3c 复制这段内容后打开百度网盘手机App，操作更方便哦

--来自百度网盘超级会员v4的分享

操作说明

无DP：libhook.so 放在/lib文件夹下，然后把runC放在/root下，记得两个文件都给下权限，然后跑./runC

有DP:多了一步，把dp2文件夹的libGeoIP.so.1放/lib下，然后跟无DP操作一样

优化之后的服务器资源占用

我的是2h2g的，centos7.9，台服置顶教程安装。

优化之前，跑完cpu一直都是满的，优化之后 CPU占用降到了20%左右

有用的评论

 Moccamori: 回复 NIKOLAI82 :问下大佬是用加载器一还是加载器？前者是说LD_PRELOAD注入，后者是替换文件
 Moccamori: 回复 Moccamori :跟dp和frida同时加载run脚本写法的帖子一样，官方安装教程哪里替换为LD_PRELOAD="/dp2/libdp2pre.so ./libhook.so" ./df_game_r siroco11 start &。56频道记得也照葫芦画瓢

 NIKOLAI82: 回复 Moccamori :frida是只注入频道的话，频道用frida就行，频道的占用不高，可以不用libhook，前面的服务不用动

 Moccamori: 回复 NIKOLAI82 :感谢大佬，三者可以共存嘛
 NIKOLAI82: 可以的，不影响，在频道注入frida就可以
 Moccamori: 回复 NIKOLAI82 :问下，频道是channel嘛

 NIKOLAI82: 就最下面那两行，你可以用frida的，上面的LD不用改就行

 可欲不可及: 大佬，无DP放进去那两个文件后，启动还需要./run吗？还是直接用./runC启动服务端？
 NIKOLAI82: 回复 可欲不可及 :runC那个跑服务端就可以
 星空闪耀º: 回复 Moccamori :我照着操作做了，但是runC后cpu峰值没降下去，是因为5.8的不能用吗
 星空闪耀º: 另外 LD_PRELOAD 我看除了最下面的是LD_PRELOAD="/dp2/libdp2pre.so ./libhook.so" ./df_game_r siroco11 start &之外，别的都是LD_PRELOAD=/lib/libhook.so ./df_coserver_r coserver start &，那些需要改嘛，引文件时候路径也不一致，需要改吗

 NIKOLAI82: 回复 星空闪耀º :不用改，相对路径和绝对路径，都是指向一个文件。没在5.8试验过，我用7.9测试的，1h2g服务器

其他方法（未测试）

1、第一个是在开机时内核参数加一句highres=off

如何修改，用vi命令打开启动参数配置，在里面增加一行highres=off

vi /etc/sysctl.conf

然后按esc键。输入 :wq! 然后按回车

或者直接利用winscp 或者xftp等工具进行修改

2、解决7系跑五国慢的问题，CentOS 7.x 内核优化

按顺序一条一条执行即可

rpm --import https://gitee.com/yinghua8wu/Linux-NetSpeed/raw/master/lotserver/centos/RPM-GPG-KEY-elrepo.org >/dev/null 2>&1

yum install git -y >/dev/null 2>&1

git clone https://gitee.com/unmen/centoskernel.git /data >/dev/null 2>&1

cd /data/kernel;rpm -ivh kernel-3.10.0-327.el7.x86_64.rpm --force >/dev/null 2>&1

awk -F\' '$1=="menuentry " {print $2}' /etc/grub2.cfg

grub2-set-default 1

grub2-mkconfig -o /boot/grub2/grub.cfg

。

安装结束后重启(reboot)即可生效

3、用cpulimit限制一下等级补丁的占用

先要安装cpulimit

# yum install epel-release
# yum install cpulimit

在使用cpulimit限制等级补丁的占用（或者哪个进程占用高你就限制哪个）

#比如：限制等级补丁占用
cpulimit -i -e df_game_r -l 10

# 比如：限制df_coserver_r占用
cpulimit -i -e df_coserver_r -l 10

解释：
-i:同时限制子进程
-e df_game_r:限制df_game_r进程
-l 10:限制df_game_r进程最高cpu占用率10%
