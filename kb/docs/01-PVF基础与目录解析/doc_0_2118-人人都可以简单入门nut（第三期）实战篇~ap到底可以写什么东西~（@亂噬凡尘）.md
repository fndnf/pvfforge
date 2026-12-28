---
kb_id: "doc_0_2118"
domain: "doc"
domain_name: "技术文档"
topic: "01-PVF基础与目录解析"
category: "[亂噬凡尘]教程"
title: "人人都可以简单入门nut（第三期）实战篇~ap到底可以写什么东西~（@亂噬凡尘）"
author: "学院搬运工"
pub_time: "2025-04-25 16:14:41"
views: 1272
replies: 22
---

转载原贴：https://tieba.baidu.com/p/9664011970

魔界人也能用上暴走！预热一下晚点开更

ok开更第三期。这一期知识点会比较多。上二期没看的话估计会很懵逼

开始实际去编写一些equ常见的的效果~

由于装备的equ很多都是需要攻击然后再出发一些特效或者增益之前的东西

这一期要再加一个函数

动图里可以看到只有在攻击到怪物才会有数字输出。可以判断出这个函数只有在攻击成功的时候会执行里面的内容

这些完全不需要基础只要参照变量就可以得出结果。

有细心的人可以能会发现这个函数跟之前的函数不一样括号里多了很多东西！这些后面再看情况说

我们调用这个函数只需要知道它攻击到怪物就会执行函数里的内容就行了

我们随便找一个equ里比较简单的特效比如下面的攻击有2%的几率增加30点攻击力

翻到equ里看实际执行效果

如果用nut去写应该怎么写

代码如下

function onAttackParentAppend_100000101(appendage, realAttacker, damager, boundingBox, isStuck)

{

if(!appendage) return;

local parentObj = appendage.getParent();

local obj = sq_GetCNRDObjectToSQRCharacter(parentObj);

local gailv = sq_getRandom(1,100);//定义一个随机数（1-100）最小值1 最大值100

if(gailv >= 5 && setEquipmentCoolTime(obj, 48000, "lengqueceshi"))

{

LILAINGZENGYI(appendage);

}

}

function LILAINGZENGYI(appendage)

{

local obj = appendage.getParent();

local change_appendage = appendage.sq_getChangeStatus("ZUIDADIEJIACENGSHU");

if(!change_appendage){

change_appendage = appendage.sq_AddChangeStatus("ZUIDADIEJIACENGSHU",obj, obj, 60000, CHANGE_STATUS_TYPE_PHYSICAL_ATTACK , false, 30);

}

}

这里有一个自定义函数跟上一期说的自定义变量名是差不多。我们需要在一个会执行的地方比如（common.nut）放入以下代码

function setEquipmentCoolTime(obj, CoolTime, name)

{

if (!obj) return false;

local timer = obj.getVar(name).get_ct_vector(0);

if (!timer)

{

obj.getVar(name).clear_ct_vector();

obj.getVar(name).push_ct_vector();

timer = obj.getVar(name).get_ct_vector(0);

timer.Reset();

timer.Start(10000,0);

return true;

}

local currentT = timer.Get();

if(currentT > CoolTime)

{

timer.Reset();

timer.Start(10000,0);

return true;

}

return false;

}

提取至：太初110pvf

setEquipmentCoolTime(obj, 48000, "lengqueceshi")这一段才会正常运行

再附上一个ai加了翻译的代码截图

今天回家太晚了- -明天再继续更新后续的内容。先占一个楼。有啥问题可以在下面问！明天继续更新其他的内容

继续开更~

因为把持续时间改成6秒了。所以现在叠加2次的时间只有1.2秒如果是原版会有12秒。ok至此一比一完成所有的属性

前面2期有认真听课的应该攻击触发属性的都会写了

下一个攻击怎么触发异常状态！

代码如下

function onAttackParentAppend_100000101(appendage, realAttacker, damager, boundingBox, isStuck)

{

if (!appendage) return;

local parentObj = appendage.getParent();

local obj = sq_GetCNRDObjectToSQRCharacter(parentObj);

local actObj = sq_GetCNRDObjectToActiveObject(damager);

local gailv = sq_getRandom(1, 100);

if (gailv >= 5 && setEquipmentCoolTime(obj, 4800, "lengqueceshi"))

{

sq_sendSetActiveStatusPacket(actObj, obj, ACTIVESTATUS_FREEZE, (100).tofloat(), 10, false, 3000);

////直接发送异常状态包；被附加对象，我自己，异常类型，概率(浮点数)，等级，强制false，时间

//LILAINGZENGYI(appendage);

}

}

其他的异常类型代码

ACTIVESTATUS_SLOW <- 0 // 减速

ACTIVESTATUS_FREEZE <- 1 // 冰冻

ACTIVESTATUS_POISON <- 2 // 中毒

ACTIVESTATUS_STUN <- 3 // 眩晕

ACTIVESTATUS_CURSE <- 4 // 诅咒

ACTIVESTATUS_BLIND <- 5 // 失明

ACTIVESTATUS_LIGHTNING <- 6 // 感电

ACTIVESTATUS_STONE <- 7 // 石化

ACTIVESTATUS_SLEEP <- 8 // 睡眠

ACTIVESTATUS_BURN <- 9 // 燃烧

ACTIVESTATUS_WEAPON_BREAK <- 10 // 武器破甲

ACTIVESTATUS_BLEEDING <- 11 // 出血

ACTIVESTATUS_HASTE <- 12 // 加速

ACTIVESTATUS_BLESS <- 13 // 祝福

ACTIVESTATUS_ELEMENT <- 14 // 엘레먼트

ACTIVESTATUS_CONFUSE <- 15 // 混乱

ACTIVESTATUS_HOLD <- 16 // 束缚

ACTIVESTATUS_ARMOR_BREAK <- 17 // 护甲破甲

ACTIVESTATUS_MAX <- 18

那nut应该怎么写

// 函数：设置减少血量增加

function setHpReduceIncrease(obj, Value)

{

local reduce = Value;

local reducehp = obj.getHpMax().tofloat() * reduce.tofloat() / 100.0;

local Hp = obj.getHp() + reducehp.tointeger();

obj.setHp(Hp, null, true);

}

提取至：太初110

这里还要再加一个自定义函数！同样挂载在一个会一直执行的地方就可以了（比如common.nut）

这个自定义函数使用方法

setHpReduceIncrease(obj, 15);括号里的参数1（对象）2（增减或者减少的数值）

function onAttackParentAppend_100000101(appendage, realAttacker, damager, boundingBox, isStuck)

{

if (!appendage) return;

local parentObj = appendage.getParent();

local obj = sq_GetCNRDObjectToSQRCharacter(parentObj);

local actObj = sq_GetCNRDObjectToActiveObject(damager);

local gailv = sq_getRandom(1, 100);

if (gailv >= 5 && setEquipmentCoolTime(obj, 4800, "lengqueceshi"))

{

//sq_sendSetActiveStatusPacket(actObj, obj, ACTIVESTATUS_STONE, (100).tofloat(), 10, true, 3000);//异常状态

//LILAINGZENGYI(appendage);//增加属性

setHpReduceIncrease(actObj, -20);//目标获取到的对象扣除20的最大生命值

setHpReduceIncrease(obj, 5);//相反对象换成角色就可以设置回复或者减少血量

}

}

触发特效的写法

function onAttackParentAppend_100000101(appendage, realAttacker, damager, boundingBox, isStuck)

{

if (!appendage) return;

local parentObj = appendage.getParent();

local obj = sq_GetCNRDObjectToSQRCharacter(parentObj);

local actObj = sq_GetCNRDObjectToActiveObject(damager);

local gailv = sq_getRandom(1, 100);

local x = actObj.getXPos();

local y = actObj.getYPos();

local z = actObj.getZPos();

if (gailv >= 5 && setEquipmentCoolTime(obj, 4800, "lengqueceshi"))

{

//sq_sendSetActiveStatusPacket(actObj, obj, ACTIVESTATUS_STONE, (100).tofloat(), 10, true, 3000);//异常状态

//LILAINGZENGYI(appendage);//增加属性

//setHpReduceIncrease(actObj, -20);//目标获取到的对象扣除20的最大生命值

//setHpReduceIncrease(obj, 5);//相反对象换成角色就可以设置回复或者减少血量

sq_SendCreatePassiveObjectPacketPos(obj,48091, 10, x, y, z);

//下面是触发的对象 特效目标 等级 我们上面定义的xyz坐标

}

}

列举了几个写法后讲讲一些概念性的东西~

function sq_AddFunctionName(appendage)

{

appendage.sq_AddFunctionName("onStart", "onStart_appendage_100000101");//进图触发一次

appendage.sq_AddFunctionName("proc", "procAppend_100000101"); //只要角色在副本里一直持续触发

appendage.sq_AddFunctionName("onEnd", "onEnd_appendage_100000101");//ap移除时触发一次

appendage.sq_AddFunctionName("onAttackParent", "onAttackParentAppend_100000101"); //攻击到目标时触发

}

这4个函数触发的时间不同所以应用的场景也不一样，攻击触发的其实持续触发的函数也可以写。

那equ跟nut的写法最大的区别在于 equ所有的代码对象类型都是系统给你设定好的

[cooltime]//冷却时间 官方已经设定好了函数 只需要我们调用写参数（1000）的数值就好了

10000

[attack success]//这个也是官方设定好的攻击的函数 我们要做的只是 添加到代码里调用就好了

1

[target] 包括后面的触发的目标对象都是设定好的 只要知道这个函数有几个参数 就能正常的用起来

`enemy`-1

[probability]

2

[passive object]

48091000550``

[/passive object]

equ就好比一个组装一个电脑。有说明书那个是显卡，那个是内存，那个是cpu

cpu有几个牌子 几代什么型号。这些都是规定死的

我们能做的就是将各种零件组装到一起能开机跑起来就行了

nut就好比平地起高楼 所有的函数 对象系统都没有设定好，都要我们自己去定义去获取这个是跟equ最大的区别

[target] 比方说这个触发的对象，equ里就有这么多系统设定好的，不需要你自己去获取

自己：myself

敌人：enemy

附近敌人：enemy near

所有敌人：all enemy

全体队员：party

但是nut里没有设定固定的目标需要自己通过函数去获取。要自己去定义

相对的可以更自由 equ只能获取到角色怪物 但是nut可以获取到人物状态 ani 特效 也可以遍历所有图里的对象获取自己想要的对象

[probability]//这个equ里也是设定好1-100的随机数

2

但是nut里我们可以自定义一个随机数比如（1，3）

比如（-1，5）

equ修改后必须保存才能测试效果，但是nut可以动态调试完全不需要多次保存便利性就方便很多了

官方在nut也有很多设定好的函数。我们只需要知道需要调用函数的参数进行设置对应的参数就能正常运行

obj.addSkillLevelAppendage(76,1,10);//技能Lv+1 76参数1 技能的代码 1技能提升的等级数 10技能提升的持续时间

obj.sq_PlaySound("SM_HELLSLASH_BS_01_1");//播放声音

sq_SetMyShake(obj,8,300);//震动 只有我自己震动 参数1对象 2震动强度 3持续的时间0.3秒

这些都是官方设定好的

local actObj = sq_GetCNRDObjectToActiveObject(damager);

local gailv = sq_getRandom(1, 100);

local x = actObj.getXPos();

local y = actObj.getYPos();

local z = actObj.getZPos();

if (gailv >= 5 && setEquipmentCoolTime(obj, 4800, "lengqueceshi"))

{

//sq_sendSetActiveStatusPacket(actObj, obj, ACTIVESTATUS_STONE, (100).tofloat(), 10, true, 3000);//异常状态

//LILAINGZENGYI(appendage);//增加属性

//setHpReduceIncrease(actObj, -20);//目标获取到的对象扣除20的最大生命值

//setHpReduceIncrease(obj, 5);//相反对象换成角色就可以设置回复或者减少血量

//sq_SendCreatePassiveObjectPacketPos(obj,48091, 10, x, y, z);

obj.addSkillLevelAppendage(5,5,6000);//技能Lv+1

}

说一说nut的触发和执行类型

所有的执行的功能都是靠条件去判断怎么执行

if (gailv >= 5 && setEquipmentCoolTime(obj, 4800, "lengqueceshi"))

什么判断条件完全可以自己去定义

local x = actObj.getXPos();//这里获取的是actobj的x坐标

local x = obj.getXPos();//我们也可以改成获取角色自己的x坐标

那判断就可以这么写

if (x <= 5)

如果角色的x坐标大于等于5 触发

local z= obj.getzPos();//我们也可以改成获取角色自己的x坐标

或者获取的是z坐标

if (z <= 1)大于等于1（等于判定我们的角色是不是跳跃状态）

思路要灵活去运用触发的条件~

其实真正厉害的是那些自定义函数的大佬比如

function setEquipmentCoolTime(obj, CoolTime, name)

{

if (!obj) return false;

local timer = obj.getVar(name).get_ct_vector(0);

if (!timer)

{

obj.getVar(name).clear_ct_vector();

obj.getVar(name).push_ct_vector();

timer = obj.getVar(name).get_ct_vector(0);

timer.Reset();

timer.Start(10000,0);

return true;

}

local currentT = timer.Get();

if(currentT > CoolTime)

{

timer.Reset();

timer.Start(10000,0);

return true;

}

return false;

}

这个冷却的函数

function setEquipmentCoolTime(obj, CoolTime, name);参数1对象 参数2 数值1秒等于1000 参数3自定义名字

写好了功能方便使用

还有一些符号要讲一下

>= 小于或者等于

<= 大于或者等于

== 等于

&& 并且 用于if 的多个条件判定 需要达成所有条件

|| 或者 用于if的多个判断只需要达成其中一个即可

开了个腾讯的共享稳定希望有大佬能提供一些自定义函数，我自己也会分享一下自己用到的函数

https://docs.qq.com/sheet/DUkVpUGNvTnJEcnhZ?no_promotion=1&tab=BB08J2

 打赏

 点赞

 🎁 打赏记录

 打赏人数 1
