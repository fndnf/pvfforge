---
kb_id: "doc_0_2137"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "局域网部署"
title: "Mac本地搭建单机版"
author: "一剑霜寒"
pub_time: "2025-09-15 10:11:08"
views: 838
replies: 8
---

Mac本地搭建单机版DNF

搭建环境：Mac mini M4

Mac端需要用到的软件：UTM（官网免费），Parallels Desktop（自行准备win11）

Win11端需要用到的软件：FinalShell

需要用到的资源：DP一键端， 自己喜欢的版本

因为Mac无法直接安装VMware Workstation,即使Mac上有VMware Fusion版本，但仍然不能运行已经设置好的VMDK虚拟机。搜索了很久在B站上找到Z-Gting 大佬的arm版mac dnf单机版安装教程，视频号为BV1tSzmYpEYd，评论区有大佬打包好的DNF服务端UTM虚拟机。建议先看一遍大佬的视频，请给大佬一键三连！这里用DP一键端可以免网关，更简单了。

安装流程：

 用UTM安装解压出来的dnfserver.utm（选择linux），启动后需要在win11 cmd下查看ping192.168.4.12，如果不行需要更改虚拟机ip

 在虚拟机下输入用户名root，密码是隐藏的，键盘输入123456回车即可

输入nmtui进入图形化更改ip地址页面，把地址改成192.168.64.12/24和192.168.64.1 保存退出后输入systemctl restart network刷新网络配置，再输入ip addr查看是否改成功。 在Win11下ping通即可。

 用finalshell连接服务端，回到根目录，根目录是“/”，把DP一键端里提到的4个文件拖进去，运行该命令。按照提示一步一步安装一键端，注意ip需要选择虚拟机ip。选择完以后静待，完成后重新连接（命令行右边闪电）
 生成Publickey是打开软件输入数据库用户名和密码（不是虚拟机的用户和密码）。把自己喜欢版本的服务端pvf，等级补丁df_game_r和DP无脑登录器生成的publickey 丢进home/neople/game里面。在DNF.toml里把ip改成192.168.64.12并且查看等级是否一致。

 挂载dp插件，

5.1如果下的资源里有，那把解压后的dp2文件夹丢入根目录，确定好自己的客户端的等级补丁需要把df_game_r.js,包括dp2里能打开的js ,json和cfg都要把127.0.0.1全部替换成192.168.64.12，。

5.2 如果资源里只有服务端的vmdk文件，那需要找window电脑VMware workstation运行这个服务端后用finalshell提取里面的dp2文件夹丢进根目录，等级补丁df_game_r丢进home/neople/game然后重复5.1流程。

6.准备好以后就可以在final shell里输入 ./run,如果有问题跑不出五国，可以尝试一下./stop 然后./run_low
