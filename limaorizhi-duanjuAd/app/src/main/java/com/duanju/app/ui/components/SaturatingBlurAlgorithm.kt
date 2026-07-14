package com.duanju.app.ui.components

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.ColorMatrix
import android.graphics.ColorMatrixColorFilter
import android.graphics.Paint
import eightbitlab.com.blurview.BlurAlgorithm

/**
 * 模糊+饱和度 装饰器
 *
 * 复刻 Twitter/X 的 CSS: backdrop-filter: blur(12px) saturate(180%);
 *
 * eightbitlab:blurview 库只支持 blur 不支持 saturate，这个装饰器
 * 在模糊后对 bitmap 叠加 ColorMatrix 饱和度滤镜，补上缺失的那一半效果。
 *
 * @param delegate 被包装的真实模糊算法（如 RenderScriptBlur）
 * @param saturation 饱和度倍率，1.0 = 原始，1.8 = Twitter 风格
 */
class SaturatingBlurAlgorithm(
    private val delegate: BlurAlgorithm,
    private val saturation: Float = 1.8f
) : BlurAlgorithm {

    /** 带饱和度滤镜的 Paint */
    private val saturationPaint = Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG).apply {
        colorFilter = ColorMatrixColorFilter(
            ColorMatrix().apply { setSaturation(saturation) }
        )
    }

    /** 复用的缓存 bitmap，避免每帧分配 */
    private var cacheBitmap: Bitmap? = null

    override fun blur(bitmap: Bitmap, blurRadius: Float): Bitmap {
        // 1. 先执行真实模糊
        val blurred = delegate.blur(bitmap, blurRadius)

        // 2. 复用或创建缓存 bitmap
        val cache = cacheBitmap?.takeIf {
            it.width == blurred.width &&
                it.height == blurred.height &&
                !it.isRecycled
        } ?: Bitmap.createBitmap(
            blurred.width, blurred.height,
            blurred.config ?: Bitmap.Config.ARGB_8888
        ).also { cacheBitmap = it }

        // 3. 用饱和度 Paint 把模糊后的 bitmap 画到缓存上
        val canvas = Canvas(cache)
        canvas.drawBitmap(blurred, 0f, 0f, saturationPaint)

        return cache
    }

    override fun destroy() {
        delegate.destroy()
        cacheBitmap?.recycle()
        cacheBitmap = null
    }

    /**
     * 返回 false — 我们返回的不是传入的 bitmap，而是自己的缓存 bitmap
     */
    override fun canModifyBitmap(): Boolean = false

    override fun getSupportedBitmapConfig(): Bitmap.Config =
        delegate.getSupportedBitmapConfig()
}
