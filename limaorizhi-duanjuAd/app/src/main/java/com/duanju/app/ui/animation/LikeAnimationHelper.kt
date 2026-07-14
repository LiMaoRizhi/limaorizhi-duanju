package com.duanju.app.ui.animation

import android.animation.ObjectAnimator
import android.animation.PropertyValuesHolder
import android.view.View
import android.widget.ImageButton
import android.view.animation.OvershootInterpolator

/**
 * 点赞心形动画
 *
 * 效果：心形缩放弹跳 1→1.35→0.9→1
 * 配合 ParticleLikeView 粒子扩散使用
 */
object LikeAnimationHelper {

    /**
     * 播放点赞弹跳动画
     * @param button 点赞按钮
     * @param isLiked 是否为点赞状态（取消点赞不播动画）
     */
    fun playLikeAnimation(button: ImageButton, isLiked: Boolean) {
        if (!isLiked) return

        val scaleX = PropertyValuesHolder.ofFloat(View.SCALE_X, 1f, 1.35f, 0.9f, 1f)
        val scaleY = PropertyValuesHolder.ofFloat(View.SCALE_Y, 1f, 1.35f, 0.9f, 1f)

        ObjectAnimator.ofPropertyValuesHolder(button, scaleX, scaleY).apply {
            duration = 400
            interpolator = OvershootInterpolator(2f)
            start()
        }
    }
}
