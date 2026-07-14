package com.duanju.app.ui.components

import android.content.Context
import android.content.res.Configuration
import android.graphics.Color
import android.graphics.drawable.Drawable
import android.graphics.drawable.GradientDrawable
import android.view.View
import android.view.ViewGroup
import eightbitlab.com.blurview.BlurView
import eightbitlab.com.blurview.RenderScriptBlur

/**
 * 毛玻璃效果工具 — X 推特风格
 *
 * Twitter/X CSS 参数：
 *   backdrop-filter: blur(12px) saturate(180%);
 *   background-color: rgba(247, 249, 249, 0.8);
 *
 * 注意：Coil ImageLoader 必须配置 allowHardware(false)，
 * 否则硬件位图会导致 BlurView 的软件 Canvas 崩溃。
 */
object GlassView {

    /** Twitter light mode overlay: rgba(247,249,249,0.8) */
    private val LIGHT_OVERLAY = 0xCCF7F9F9.toInt()

    /** Twitter dark mode overlay */
    private val DARK_OVERLAY = 0xCC15181C.toInt()

    /** CSS blur(12px) 对应的 dp 值 */
    private const val BLUR_RADIUS_DP = 12f

    /** 饱和度倍率（对应 CSS saturate(180%)） */
    private const val SATURATION = 1.8f

    private fun isDarkMode(context: Context): Boolean =
        (context.resources.configuration.uiMode and Configuration.UI_MODE_NIGHT_MASK) ==
            Configuration.UI_MODE_NIGHT_YES

    private fun calcBlurRadius(context: Context): Float {
        val density = context.resources.displayMetrics.density
        return minOf(BLUR_RADIUS_DP * density, 25f)
    }

    fun applyXStyle(blurView: BlurView, context: Context, rootView: View) {
        val overlay = if (isDarkMode(context)) DARK_OVERLAY else LIGHT_OVERLAY
        val blurRadius = calcBlurRadius(context)

        try {
            val rsBlur = RenderScriptBlur(context)
            val saturatingBlur = SaturatingBlurAlgorithm(rsBlur, SATURATION)

            blurView.setupWith(rootView as? ViewGroup ?: return)
                .setBlurAlgorithm(saturatingBlur)
                .setBlurRadius(blurRadius)
                .setBlurAutoUpdate(true)
            blurView.setOverlayColor(overlay)
        } catch (e: Exception) {
            blurView.background = createGlassFallback(context)
            blurView.setOverlayColor(Color.TRANSPARENT)
        }
    }

    private fun createGlassFallback(context: Context): Drawable {
        val dark = isDarkMode(context)
        return GradientDrawable().apply {
            orientation = GradientDrawable.Orientation.TOP_BOTTOM
            if (dark) {
                colors = intArrayOf(
                    Color.parseColor("#CC15181C"),
                    Color.parseColor("#F015181C")
                )
            } else {
                colors = intArrayOf(
                    Color.parseColor("#CCF7F9F9"),
                    Color.parseColor("#F0F7F9F9")
                )
            }
            setStroke(
                1,
                if (dark) Color.parseColor("#1AFFFFFF") else Color.parseColor("#14000000")
            )
        }
    }
}
