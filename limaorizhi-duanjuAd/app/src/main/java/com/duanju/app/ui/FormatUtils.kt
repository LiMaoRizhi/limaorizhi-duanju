package com.duanju.app.ui

import java.text.DecimalFormat

/**
 * UI 通用格式化工具
 */
private val decimalFormat = DecimalFormat("#.##")

/** 播放量/点赞数等长整数的中文友好显示：1.2亿 / 3.5万 / 999 */
fun formatCount(count: Long): String {
    return when {
        count >= 100000000 -> decimalFormat.format(count / 100000000.0) + "亿"
        count >= 10000 -> decimalFormat.format(count / 10000.0) + "万"
        else -> count.toString()
    }
}
