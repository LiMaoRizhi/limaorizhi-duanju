package com.duanju.app.ui.components

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.Path
import android.util.AttributeSet
import android.view.View
import android.view.ViewGroup
import android.view.animation.OvershootInterpolator
import androidx.recyclerview.widget.RecyclerView
import kotlin.math.cos
import kotlin.math.sin
import kotlin.random.Random

/**
 * 粒子扩散自定义 View
 *
 * 点赞时在按钮位置生成 10 个红色小粒子（心形/圆点），向外飞散
 * 动画结束后自动从父布局移除
 */
class ParticleLikeView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = 0
) : View(context, attrs, defStyleAttr) {

    data class Particle(
        var x: Float,
        var y: Float,
        var angle: Double,
        var distance: Float,
        var size: Float,
        var isHeart: Boolean
    )

    private val particles = mutableListOf<Particle>()
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG)
    private var progress = 0f
    private val particleColor = Color.parseColor("#f91880")
    private var animator: ValueAnimator? = null

    private val density = resources.displayMetrics.density

    companion object {
        private const val PARTICLE_COUNT = 10
        private const val ANIMATION_DURATION = 600L

        /**
         * 在指定按钮位置触发粒子扩散
         * @param rootView 卡片根视图
         * @param anchorButton 触发按钮（用于定位）
         */
        fun burstAt(rootView: View, anchorButton: View) {
            // 往上查找合适的父布局（跳过 RecyclerView，避免回收冲突）
            var parent: ViewGroup? = rootView.parent as? ViewGroup
            while (parent != null && parent is RecyclerView) {
                parent = parent.parent as? ViewGroup
            }
            if (parent == null) return

            // 计算按钮在 parent 中的位置
            val loc = IntArray(2)
            anchorButton.getLocationInWindow(loc)
            val parentLoc = IntArray(2)
            parent.getLocationInWindow(parentLoc)

            val cx = (loc[0] - parentLoc[0] + anchorButton.width / 2).toFloat()
            val cy = (loc[1] - parentLoc[1] + anchorButton.height / 2).toFloat()

            val particleView = ParticleLikeView(rootView.context).apply {
                layoutParams = ViewGroup.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT,
                    ViewGroup.LayoutParams.MATCH_PARENT
                )
            }

            parent.addView(particleView)

            // 使用 post 确保 View 已布局
            particleView.post {
                particleView.startBurst(cx, cy)
            }
        }
    }

    fun startBurst(centerX: Float, centerY: Float) {
        particles.clear()
        val densityFactor = density

        repeat(PARTICLE_COUNT) { i ->
            val angle = (2 * Math.PI * i / PARTICLE_COUNT) + Random.nextDouble(-0.3, 0.3)
            val distance = (40 + Random.nextFloat() * 30) * densityFactor
            val size = (3 + Random.nextFloat() * 3) * densityFactor
            particles.add(
                Particle(
                    x = centerX,
                    y = centerY,
                    angle = angle,
                    distance = distance,
                    size = size,
                    isHeart = i % 2 == 0
                )
            )
        }

        val anim = ValueAnimator.ofFloat(0f, 1f).apply {
            duration = ANIMATION_DURATION
            interpolator = OvershootInterpolator(1.2f)
        }
        animator = anim
        anim.addUpdateListener { a ->
            progress = a.animatedValue as Float
            invalidate()
            if (progress >= 1f) {
                (parent as? ViewGroup)?.removeView(this)
                animator = null
            }
        }
        anim.start()
    }

    override fun onDetachedFromWindow() {
        super.onDetachedFromWindow()
        animator?.cancel()
        animator = null
    }

    override fun onDraw(canvas: Canvas) {
        if (particles.isEmpty()) return

        particles.forEach { p ->
            val cx = p.x + (cos(p.angle) * p.distance * progress).toFloat()
            val cy = p.y + (sin(p.angle) * p.distance * progress).toFloat()
            val alpha = (255 * (1f - progress)).toInt()
            val currentSize = p.size * (1f - progress * 0.5f)

            paint.color = particleColor
            paint.alpha = alpha

            if (p.isHeart) {
                drawHeart(canvas, cx, cy, currentSize, paint)
            } else {
                canvas.drawCircle(cx, cy, currentSize, paint)
            }
        }
    }

    /**
     * 绘制小心形
     */
    private fun drawHeart(canvas: Canvas, cx: Float, cy: Float, size: Float, paint: Paint) {
        val path = Path()
        val w = size * 1.5f
        val h = size * 1.5f

        path.moveTo(cx, cy + h * 0.3f)
        path.cubicTo(
            cx, cy,
            cx - w * 0.5f, cy,
            cx - w * 0.5f, cy + h * 0.3f
        )
        path.cubicTo(
            cx - w * 0.5f, cy + h * 0.6f,
            cx, cy + h * 0.8f,
            cx, cy + h
        )
        path.cubicTo(
            cx, cy + h * 0.8f,
            cx + w * 0.5f, cy + h * 0.6f,
            cx + w * 0.5f, cy + h * 0.3f
        )
        path.cubicTo(
            cx + w * 0.5f, cy,
            cx, cy,
            cx, cy + h * 0.3f
        )
        path.close()

        canvas.drawPath(path, paint)
    }
}
