package com.duanju.app.ui.animation

import android.view.View
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView

/**
 * 封面视差滚动监听器
 *
 * 滚动时封面图有轻微视差移动效果
 * 仅平移 ivCover（一个 ImageView），不触发布局重算
 */
class ParallaxScrollListener(
    private val recyclerView: RecyclerView,
    private val parallaxRatio: Float = 0.3f
) : RecyclerView.OnScrollListener() {

    override fun onScrolled(rv: RecyclerView, dx: Int, dy: Int) {
        val layoutManager = rv.layoutManager as? LinearLayoutManager ?: return
        val firstVisible = layoutManager.findFirstVisibleItemPosition()
        val lastVisible = layoutManager.findLastVisibleItemPosition()

        // 限制视差移动范围（像素）
        val maxOffset = 50 * rv.resources.displayMetrics.density

        for (pos in firstVisible..lastVisible) {
            val holder = rv.findViewHolderForAdapterPosition(pos) ?: continue
            val itemView = holder.itemView

            // 找到封面 ImageView（通过 tag 标识）
            val ivCover = itemView.findViewWithTag<View>("ivCover") ?: continue

            // 计算卡片中心相对屏幕中心的偏移
            val cardCenter = (itemView.top + itemView.height / 2).toFloat()
            val screenCenter = rv.height / 2f
            val offset = (cardCenter - screenCenter) * parallaxRatio

            // 平移封面图，限制范围
            ivCover.translationY = offset.coerceIn(-maxOffset, maxOffset)
        }
    }
}
