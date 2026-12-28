---
kb_id: "doc_0_1496"
domain: "doc"
domain_name: "技术文档"
topic: "07-服务端部署与数据库运维"
category: "服务器部署"
title: "DAF网站系统"
author: "学院搬运工"
pub_time: "2023-05-11 22:11:50"
views: 1771
replies: 0
---

By:2wzx

http://tieba.baidu.com/p/4213781097

数据库IP:192.168.200.131

用户名:game

密码:uu5!^%jg

1.帐号表accounts 增加点卷字段 payrate 字段类型 int 长度11 小数点0 不允许为空 默认为0。

2.点taiwan_cain_web 数据库，右键导入 dnf_shopitem.sql dnf_shopgiveitem 两个表。

3.安装装Mysql ODBC数据源.

4.架设好网站,asp启用父路径.运行商城网站系统中的 AspCoding_DLL 文件夹里的DLLReg.BAT注册.打开网站访问即可。

数据库导入和添加字段用Navicat工具即可。

商城物品添加删除用HeidiSql工具。在数据库里修改.数据库改完后商城系统直接读取。

item_id 物品ID

item_name 商城物品名字(不需要和游戏内名字一样)

mai 是否出售,1出售,0不出售

fatherid 父ID 填写物品ID即可

leibie 相同大类的物品如果这里设置一样,它们会靠在一起显示

jiage 售价

shuliang 数量

dalei 大类 商城上方菜单显示的类别

shuxing 商品文字介绍,如果有游戏截图介绍，这里留空。

pic 商品图标,格式/pic/a.jpg 将a.jpg复制到pic目录下

bigpic 商品介绍大图 格式/bigpic/b.jpg 鼠标放商品上显示的大图,将b.jpg复制到Bigpic文件夹下

编码问题不支持Navicat添加修改商城表，用HeidiSql工具修改。
