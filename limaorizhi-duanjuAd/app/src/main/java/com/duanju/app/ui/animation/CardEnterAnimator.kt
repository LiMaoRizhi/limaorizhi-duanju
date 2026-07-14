package com.duanju.app.ui.animation

import android.view.View
import androidx.collection.LruCache
import androidx.interpolator.view.animation.FastOutSlowInInterpolator

/**
 * 卡片入场动画控制器
 *
 * 特性：
 * 1. 渐入 + 上滑（alpha 0→1, translationY 80dp→0）
 * 2. 错开延迟（position * 50ms，上限 300ms）
 * 3. 通过 item ID 去重，滚动回来不重复播放
 *
 * 使用 LruCache 而非 Set，避免长时间使用累积所有看过的 ID 导致内存泄漏。
 * 容量 200：足够覆盖一屏 + 上拉加载若干页，超出后自动淘汰最旧记录。
 */
class CardEnterAnimator {

    private val animatedIds = object : LruCache<Long, Boolean>(200) {}

    /**
     * 播放入场动画（仅首次出现时）
     * @param itemView 卡片根视图
     * @param itemId 数据 ID（用于去重）
     * @param position 在列表中的位置（用于错开延迟）
     */
    fun playEnterAnimation(itemView: View, itemId: Long, position: Int) {
        if (animatedIds.get(itemId) != null) return

        animatedIds.put(itemId, true)
        itemView.alpha = 0f
        itemView.translationY = 80f

        val delay = (position * 50L).coerceAtMost(300L)

        itemView.animate()
            .alpha(1f)
            .translationY(0f)
            .setDuration(350)
            .setStartDelay(delay)
            .setInterpolator(FastOutSlowInInterpolator())
            .start()
    }

    /**
     * 重置所有已动画记录（下拉刷新时调用）
     */
    fun reset() {
        animatedIds.evictAll()
    }
}

