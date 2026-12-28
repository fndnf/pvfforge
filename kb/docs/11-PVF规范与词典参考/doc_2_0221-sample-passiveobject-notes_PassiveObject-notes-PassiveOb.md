---
kb_id: "doc_2_0221"
domain: "doc"
domain_name: "技术文档"
topic: "11-PVF规范与词典参考"
category: "21_文件格式参考"
title: "sample-passiveobject-notes_PassiveObject-notes-PassiveObject_obj_file_format"
author: ""
pub_time: ""
views: 0
replies: 0
---

// 手动被动对象脚本文件示例 //

[name] (字符串索引)            // 对象的名称
[width] 40 10               // 怪物的碰撞检测范围

[layer] `[bottom]`          // 绘制图层。从 `[close]` `[normal]` `[bottom]` `[closeback]` `[middleback]` `[distantback]` 中选择
[layer level] -500          // 图层等级。该数值越高越靠前，即数值低会被数值高的遮挡
[pass type] `[pass all]`    // 通行类型。`[pass all]` `[pass only float type]` `[do not pass]` 中选择，新增 `[pass only red team]`、`[pass only blue team]`（势力战用）
[piercing power] 50         // 攻击时的贯穿力。攻击成功时计算概率，失败则对象消失
[piercing tolerance] 1      // 贯穿抗性

[hp max] 5000               // 被动对象的HP值，没有则不受伤（障碍物概念）
[hp destroy] 1              // HP耗尽是否破坏。0=不破坏，1=破坏
// 想制作有打击感但不被破坏的对象时，将[hp max]设为0以上的适当值，[hp destroy]设为0即可

[vanish on move collision] 1    // 碰撞时是否消失（1:消失[默认] 0:不消失）

[category]                  // 该对象所属分类列表
`[undead]`
[/category]
// 分类列表
// 种族: `[human]``[beast]``[plant]``[insect]``[machine]``[hybrid]``[undead]``[devil]``[spirit]``[dragon]`
// AI: `[melee combat]``[range combat]``[close-passive]``[close-carefully]``[close-tough]``[close-manace]`
// 护甲: `[human armor]``[fort armor]``[divine armor]`
// 其他: `[goblin]``[tau]``[lugaru]` , `[fixture]`, `[stay]` 新增 [stay] 表示不离开初始位置

// 动画列表。没有的可不写，或用``表示无 //
[basic motion] `Lawn.ani`               // 基本动作动画文件名
[etc motion]                            // 硬编码用动作动画文件名列表（顺序重要）
`Burn.ani`
[/etc motion]                           // 必须以此关闭

[basic action] `blah/basic.act`         // 基本动作的路径和文件名

[etc action]            // 对象默认无攻击，因此不使用[action list]标签，仅使用[etc action]标签
`blah/action1.act`      // 自定义动作 - 可通过动作文件的[SET ACTION] [CUSTOM]访问，从0、1开始顺序
`blah/action2.act`      // 自定义动作
[/etc action]

[team] 0                // 队伍编号 0~: 角色队 100~: 怪物队 200~: 中立队
[trap] 1                // 是否陷阱。1表示必须破坏才能通关
[last action] `pangya.act`  // 被破坏前必须执行一次的动作文件路径

[destroy particle]
    `Particle/Destroy.ptl`  // 破坏时生成的（一次）粒子的脚本文件名，相对路径
[/destroy particle]

// 诱导功能
[homing]
    [homing use] 1
    [homing follow] `[ENEMY]`       // `[ME]` `[ENEMY]`  //`[CHARACTER]` 0 - 角色时填入队伍索引
                         // `[MONSTER]` 1 - 为了跟随特定怪物，数字为索引
    [homing velocity] 100 50        // 速度, 加速度
    [homing check gap] 200          // 追踪中目标位置检查时间间隔(1/1000)秒
    [sync animation rotation] 1     // 是否根据移动方向对齐动画（默认值0）
    [max rotation] 200              // 每秒最大可旋转角度（0表示无限旋转）
    [init rotation] 0               // 对象生成时的旋转角度（默认值0）
    [diff rotation] 100             // 可识别目标的角度（默认值180）- 当[max rotation]不为0时生效
    [homing time] 10000             // 诱导功能生效时间（0表示无限，默认值0）
    [sync target move]              // 诱导功能期间目标移动时，实时移动相应距离以保持诱导轨迹不变的功能
[/homing]

[sound category]
`[after object create]` `ZOMBIE_EYEROLLING_LOOP` 43739   // 对象创建后立即播放声音时
`[on frame]` `ZOMBIE_EYEROLLING_LOOP` 43739 1           // 对象经过一定帧以上时，最后为开始帧编号
`[on attack]` `ZOMBIE_EYEROLLING_LOOP` 43739            // 与其他对象碰撞时
`[on damage]``ZOMBIE_EYEROLLING_LOOP` 43739              // 对象受到伤害时
`[on destroyobject]` `ZOMBIE_EYEROLLING_LOOP` 43739     // 对象被破坏时
// `[类别]` `音效标签名` [对象索引]（循环音效只播放一次时填-1，无条件时填-2）
// 破坏音效不要循环
[/sound category]

[add object effect]
`Ani/ZEyeBallGlow.ani` 100   // layer文件名, 附加顺序
[/add object effect]

[add particles]

    [particle]
        [file]`a.ptl`                   // 粒子的生成位置 = 被动对象的生成位置 + 粒子脚本的生成位置
    [/particle]

    [particle]
        [file] `b.ptl`
        [create delay] 1000             // 被动对象生成后到粒子效果出现的延迟
        [create sound] `SOUND_TAG`      // 粒子生成时播放的音效（不支持循环）
        [follow parent]  10 10 10       // 将粒子的生成位置改为被动对象偏移特定距离的位置 <移动类型: 仅最后声明的移动类型有效>
    [/particle]

[/add particles]

[object destroy condition]
    `[destroy condition]` `[time limite]` 4000

    // [on end of animation] 表示动画结束后删除对象，无其他输入
    // 例>>[on end of animation]
    // [z pos equal zero] 表示触地时删除对象，无其他输入
    // 例>>[z pos equal zero]
    // [time limite] 表示时间过后删除，仅在[time limite]输入时间
    // 例>>[time limite] 400

    `[destroy action]` `[only destroy]`
    // [only destroy] 表示破坏自身
    // [object create after destroy] 表示破坏自身后生成其他对象
    `[add object index]`
    1
    30005       // 新生成的对象索引

    // 对象碰撞时处理，附加选项，没有可不加
    `[on attack]` `[object create after destroy]`
    `[add object index on attack]`
    1
    30005       // 新生成的对象索引
[/object destroy condition]

[is blocking obj] 1    // 设为1并放在门前时门无法打开
[is hp by difficulty] 1 // 1表示根据难度改变HP：普通*1.0 - 专家*2.0 - 大师*3.0 - 王者*4.0 - 英雄*5.0

[hp gage] 1             // 1表示绘制HP条

[burning death path] `PassiveObject/Common/Animation/SunkenRock.ani` // 被火属性武器终结时播放的效果路径（填写本标签时仅火属性死亡）

[can beat index]        // 仅拥有本标签内索引的怪物攻击时才受到伤害
65523
61902
[/can beat index]

[apply physics] 1500    // 应用动力学，刚体的牛顿值（默认1500N）

[follow parent] `[from parent]`    // `[path gate]` 进入门时随机位置
                       // `[parent]`      与PARENT精确重叠的位置
                       // `[from parent]` 保持与PARENT的相对位置
                       // `[keep position]` 保持坐标
                       // `[none]`        默认值。不跟随

// 恶灵之云用速度控制被动对象（顺序无关，可注册多个[passive object]）
// 恶灵之云的[int data]中速度增加键对象索引（第4个）、速度减少键对象索引（第6个）均为-1时本标签生效
[speed control passive objects]
[passive object]
    [index] 9165        // 控制速度的对象索引
    [speed] `[up]`      // 速度增加
[/passive object]
[passive object]
    [index] 51332       // 控制速度的对象索引
    [speed] `[down]`    // 速度减少
[/passive object]
[/speed control passive objects]

// 用于周期性生成被动对象的被动对象生成器的标签 //////////////
// 注册要生成的对象
[objects]
    [object]
        [id] 1          // [data]模式中使用的ID。用于区分模式中出现的对象
        [index] 9974    // 要生成的对象索引
        [probability] 0.25  // 对象生成概率
        [warning] `true`    // 是否显示警告标记
    [/object]
[/objects]
// 在[patterns]中按类型记录模式，在[sequences]中指定这些模式的出场顺序
[patterns]
    [pattern]           // 可指定多个模式
        [name] `A`      // 模式的唯一名称
        [interval] 500  // 对象生成的时间周期，单位ms
        [columns] 3     // 一个周期内生成的模式单位数量
        [data]          // 在此指定模式数据。0为空位，1表示要生成的被动对象
            0 1 1       // 省略[data]标签时对象随机出现
            0 1 0       // [columns]值为3时将数据每3个一组生成模式
            1 0 1       // 因此数据数量必须是column的倍数
            0 1 1
            1 0 1
        [/data]
    [/pattern]          // 至此为一个模式
[/patterns]
[sequences]                 // 按顺序播放上述指定的模式
    [pattern] `A` 3000 [/pattern]  // 第一个参数为模式名称，必须是上述[patterns]标签中指定的名称
    [pattern] `B` 3000 [/pattern]  // 第二个参数为模式持续时间，单位ms
    [pattern] `A` 3000 [/pattern]  // 示例中以3秒间隔按A-B-A-A-B-R-A的顺序切换模式
    [pattern] `A` 3000 [/pattern]  // 模式全部结束后从头重复
    [pattern] `B` 3000 [/pattern]
    [pattern] `R` 3000 [/pattern]
    [pattern] `A` 3000 [/pattern]
[/sequences]

// mkjung 120627
[string data]           // 似乎是放置音效等的空间
``
``
``
`WOOD_HIT`
`WOOD_CRASH`
[/string data]

[under gravity] 1

[transparent on meet player] 1

[pvp room transparent value for observer] 100    // 有本标签时对象仅对观察者以该数值透明显示

[SNIPER TYPE]
    [WAIT TIME] 12000
    [INVOKE TIME] 20000
    [INIT VELOCITY] 700
    [INVOKE CHECK TIME] 250
    [INVOKE DELAY TIME] 2000
    [SHOT DISTANCE] 10
[/SNIPER TYPE]

[warning]
    [min distance] 0 0 500
    [max distance] 0 0 1500
[/warning]

[quest type][must be destroyed]

[for tournament] 1

[create sound] `CROSSCRASH`
