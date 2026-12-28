---
kb_id: "doc_2_0068"
domain: "doc"
domain_name: "技术文档"
topic: "12-NUT脚本与API声明"
category: "Nut引擎函数声明"
title: "Nut API 声明：fe.class.Display"
author: ""
pub_time: ""
views: 0
replies: 0
---

```squirrel
/**
 * Attract-Mode Frontend
 *
 * @package fe.Display
 * @global
 */

/**
 * Display settings, available in `fe.displays[]`
 *
 * @note This class cannot be instantiated.
 * @ignore
 * @class
 * @type {feDisplay}
 * @alias fe.Display
 * @version AM_2.0.0-rc1 https://github.com/mickelson/attract/blob/v2.0.0-rc1/Layouts.md?plain=1#L1231
 */
class feDisplay {
    /**
     * @ignore
     *
     * @property {string} name
     * The name of the Display.
     * @version AM_2.0.0-rc1 https://github.com/mickelson/attract/blob/v2.0.0-rc1/Layouts.md?plain=1#L1239
     *
     * @property {string} layout
     * The Layout used by this Display.
     * @version AM_2.0.0-rc1 https://github.com/mickelson/attract/blob/v2.0.0-rc1/Layouts.md?plain=1#L1240
     *
     * @property {string} romlist
     * The romlist used by this Display.
     * @version AM_2.0.0-rc1 https://github.com/mickelson/attract/blob/v2.0.0-rc1/Layouts.md?plain=1#L1241
     *
     * @property {boolean} in_cycle
     * Whether the Display appears in the `prev_display` / `next_display` cycle.
     * @version AM_2.0.0-rc1 https://github.com/mickelson/attract/blob/v2.0.0-rc1/Layouts.md?plain=1#L1242
     *
     * @property {boolean} in_menu
     * Whether the Display appears in the custom `Displays Menu` Overlay.
     * @version AM_2.0.0-rc1 https://github.com/mickelson/attract/blob/v2.0.0-rc1/Layouts.md?plain=1#L1244
     */
    function _get() {}
}
```
