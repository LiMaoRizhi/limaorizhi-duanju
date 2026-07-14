package com.duanju.app.ui.animation

import android.animation.ObjectAnimator
import android.animation.PropertyValuesHolder
import android.animation.ValueAnimator
import android.content.res.ColorStateList
import android.graphics.Color
import android.view.View
import android.widget.ImageButton
import android.view.animation.OvershootInterpolator

/**
 * 收藏书签动画
 *
 * 效果：
 * 1. 弹跳缩放 1→0.7→1.25→1
 * 2. 颜色渐变 灰→蓝
 */
object BookmarkAnimationHelper {

    private const val COLOR_UNSELECTED = "#536471"
    private const val COLOR_SELECTED = "#1d9bf0"

    /**
     * 播放收藏弹跳动画
     * @param button 收藏按钮
     * @param isBookmarked 是否为收藏状态（取消收藏不播动画）
     */
    fun playBookmarkAnimation(button: ImageButton, isBookmarked: Boolean) {
        if (!isBookmarked) return

        // 弹跳缩放：1.0 → 0.7 (按压) → 1.25 (弹起) → 1.0
        val scaleX = PropertyValuesHolder.ofFloat(View.SCALE_X, 1f, 0.7f, 1.25f, 1f)
        val scaleY = PropertyValuesHolder.ofFloat(View.SCALE_Y, 1f, 0.7f, 1.25f, 1f)

        ObjectAnimator.ofPropertyValuesHolder(button, scaleX, scaleY).apply {
            duration = 350
            interpolator = OvershootInterpolator(3f)
            start()
        }

        // 颜色渐变：灰 → 蓝
        ValueAnimator.ofArgb(Color.parseColor(COLOR_UNSELECTED), Color.parseColor(COLOR_SELECTED)).apply {
            duration = 200
            addUpdateListener { animator ->
                button.imageTintList = ColorStateList.valueOf(animator.animatedValue as Int)
            }
            start()
        }
    }
}
