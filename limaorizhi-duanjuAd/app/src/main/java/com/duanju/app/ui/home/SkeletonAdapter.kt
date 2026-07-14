package com.duanju.app.ui.home

import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import androidx.recyclerview.widget.RecyclerView
import com.duanju.app.R

/**
 * 骨架屏适配器
 *
 * 在数据加载前展示 shimmer 骨架卡片占位
 */
class SkeletonAdapter(private val count: Int = 6) : RecyclerView.Adapter<SkeletonAdapter.VH>() {

    class VH(view: View) : RecyclerView.ViewHolder(view)

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): VH {
        val view = LayoutInflater.from(parent.context)
            .inflate(R.layout.item_drama_card_skeleton, parent, false)
        return VH(view)
    }

    override fun onBindViewHolder(holder: VH, position: Int) {
        // 骨架屏无需绑定数据
    }

    override fun getItemCount() = count
}
