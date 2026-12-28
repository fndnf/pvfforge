---
kb_id: "doc_0_2112"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "服务器部署"
title: "使用 Docker 部署服务端"
author: "zenb"
pub_time: "2025-03-15 22:28:16"
views: 1324
replies: 34
---

如标题所说，用 Docker 来跑整个服务，那么就不需要担心你的服务器是不是 CentOS 了。

只需要能安装 Docker 就行。甚至 Arm 的机器安装 Docker 都可以跑。

在线安装 Docker

这些安装的前提是 ubuntu 系统

# Add Docker's official GPG key:
sudo apt-get update
sudo apt-get install ca-certificates curl
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc

# Add the repository to Apt sources:
echo \
 "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu \
 $(. /etc/os-release && echo "${UBUNTU_CODENAME:-$VERSION_CODENAME}") stable" | \
 sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
sudo apt-get update

sudo apt-get install docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

离线安装 Docker

先看看自己的机器的版本：

root@s12633:~# uname -m && cat /etc/*release
x86_64
DISTRIB_ID=Ubuntu
DISTRIB_RELEASE=24.04
DISTRIB_CODENAME=noble
DISTRIB_DESCRIPTION="Ubuntu 24.04.1 LTS"
PRETTY_NAME="Ubuntu 24.04.1 LTS"
NAME="Ubuntu"
VERSION_ID="24.04"
VERSION="24.04.1 LTS (Noble Numbat)"
VERSION_CODENAME=noble
ID=ubuntu
ID_LIKE=debian
HOME_URL="https://www.ubuntu.com/"
SUPPORT_URL="https://help.ubuntu.com/"
BUG_REPORT_URL="https://bugs.launchpad.net/ubuntu/"
PRIVACY_POLICY_URL="https://www.ubuntu.com/legal/terms-and-policies/privacy-policy"
UBUNTU_CODENAME=noble
LOGO=ubuntu-logo

然后去 https://download.docker.com/linux/ 找到对应的离线 docker 包下载地址，例如：https://download.docker.com/linux/ubuntu/dists/jammy/pool/stable/amd64/

需要下载的包都下载最新的版本(这里是列出来需要下载的包，不一定是最新版本)：

- docker-ce-cli_28.0.0-1~ubuntu.22.04~jammy_amd64.deb

- docker-ce_28.0.0-1~ubuntu.22.04~jammy_amd64.deb

- docker-buildx-plugin_0.21.0-1~ubuntu.22.04~jammy_amd64.deb

- docker-compose-plugin_2.33.0-1~ubuntu.22.04~jammy_amd64.deb

可能还需要 containerd.io

- containerd.io_1.7.25-1_amd64.deb

下载好了就通过 dpkg -i *.deb 安装这些包，就可以把 Docker 启动了。 推荐还是通过 apt 或者 yum 这些包管理工具来下载安装。

下载镜像

dnf 的 docker 镜像的话 使用 https://github.com/1995chen/dnf 这个佬提供的 docker 镜像。 已经做好了封装，可以直接使用。

这个镜像使用的是 统一登录器 的网关。镜像地址的话可以去这里看到最新的 https://github.com/1995chen/dnf/blob/main/doc/PrepareLinux.md#%E6%8B%89%E5%8F%96%E9%95%9C%E5%83%8F

每次使用最新的镜像就可以 目前2025-03-15 最新的版本是 ： registry.cn-hangzhou.aliyuncs.com/1995chen/dnf:centos7-2.1.9.fix1

docker pull registry.cn-hangzhou.aliyuncs.com/1995chen/dnf:centos7-2.1.9.fix1 可以直接把镜像拉下来。

启动 DNF

推荐使用 docker-compose 去启动。

在 /root 或者 其他当前用户，或者你认为可以用的 目录新建一个 dnf 的文件夹（命令： mkdir dnf），比如我的就是 /root/dnf 。

然后 cd /root/dnf 新建一个文件 docker-compose.yaml (命令： touch docker-compose.yaml)。

然后在 docker-compose.yaml 里面填入下面的内容：

version: '3.8'

services:
 dnf:
 image: 1995chen/dnf:centos7-2.1.9.fix1
 container_name: dnf
 hostname: dnf
 ipc: host
 privileged: true
 cap_add:
 - NET_ADMIN
 environment:
 - PUBLIC_IP=你的公网IP或者局域网IP
 - WEB_USER=root
 - WEB_PASS=123456
 - DNF_DB_ROOT_PASSWORD=ahTies08
 - GM_ACCOUNT=gmuser
 - GM_PASSWORD=21321313
 - SERVER_GROUP_DB=cain
 volumes:
 - /root/dnf/log:/home/neople/game/log
 - /root/dnf/mysql:/var/lib/mysql
 - /root/dnf/data:/data
 - /root/dnf/root:/root
 ports:
 - "2000:180"
 - "12206:3306"
 - "7600:7600"
 - "881:881"
 - "7001:7001/tcp"
 - "7001:7001/udp"
 - "30011:30011/tcp"
 - "31011:31011/udp"
 - "30052:30052/tcp"
 - "31052:31052/udp"
 - "7200:7200/tcp"
 - "7200:7200/udp"
 - "2311-2313:2311-2313/udp"
 - "8188:8188"

如何写这个内容到 docker-compose.yaml

推荐使用 vim. 关于怎么使用 vim 这里就不说了，google 一下就有了。

如果不想使用 docker-compose 那么也可以通过 docker 命令直接启动：

docker run -d \
--name dnf \
--hostname dnf \
--ipc=host \
--privileged \
--cap-add=NET_ADMIN \
-e PUBLIC_IP=替换成你的IP \
-e WEB_USER=root \
-e WEB_PASS=123456 \
-e DNF_DB_ROOT_PASSWORD=ahTies08 \
-e GM_ACCOUNT=gmuser \
-e GM_PASSWORD=123456 \
-e SERVER_GROUP_DB=cain \
-p 2000:180 \
-p 12206:3306 \
-p 7600:7600 \
-p 881:881 \
-p 7001:7001/tcp \
-p 7001:7001/udp \
-p 30011:30011/tcp \
-p 31011:31011/udp \
-p 30052:30052/tcp \
-p 31052:31052/udp \
-p 7200:7200/tcp \
-p 7200:7200/udp \
-p 2311-2313:2311-2313/udp \
-p 8188:8188 \
-v /root/dnf/log:/home/neople/game/log \
-v /root/dnf/mysql:/var/lib/mysql \
-v /root/dnf/data:/data \
-v /root/dnf/root:/root \
1995chen/dnf:centos7-2.1.9.fix1

关于 DP 和 其他的网关的安装，可以参考 https://github.com/1995chen/dnf/tree/main/plugin/by-gate 暴雨网关的安装方式。

提供一个 偏爱的888网关的安装文件：

链接: https://pan.baidu.com/s/1u1PE0Xb9DIFLAdEu5mIjzg?pwd=8888

有啥问题可以留言，看到了我就会回复
