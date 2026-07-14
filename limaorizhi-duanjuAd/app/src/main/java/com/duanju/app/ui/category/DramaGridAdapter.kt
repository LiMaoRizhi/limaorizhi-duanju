package com.duanju.app.ui.category

import android.view.LayoutInflater
import android.view.ViewGroup
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.RecyclerView
import coil.load
import com.duanju.app.R
import com.duanju.app.databinding.ItemDramaGridBinding
import com.duanju.app.network.Drama
import com.duanju.app.network.UrlResolver
import com.duanju.app.ui.formatCount

/**
 * 短剧网格适配器 — 2 列瀑布卡片
 *
 * 每张卡片:竖向封面(3:4) + 左上角分类标签 + 底部渐变叠加标题/播放量
 */
class DramaGridAdapter(
    private val onItemClick: (Drama) -> Unit
) : ListAdapter<Drama, DramaGridAdapter.GridVH>(DIFF) {

    inner class GridVH(val binding: ItemDramaGridBinding) : RecyclerView.ViewHolder(binding.root) {
        init {
            binding.root.setOnClickListener {
                val pos = bindingAdapterPosition
                if (pos != RecyclerView.NO_POSITION) onItemClick(getItem(pos))
            }
        }

        fun bind(drama: Drama) {
            binding.ivCover.load(UrlResolver.resolve(drama.coverUrl)) {
                crossfade(true)
                placeholder(R.color.surface_variant)
                error(R.color.surface_variant)
            }
            binding.tvTitle.text = drama.title
            binding.tvPlayCount.text = "${formatCount(drama.playCount)}播放"
            binding.tvCategoryTag.text = drama.category?.name ?: ""
            binding.tvCategoryTag.visibility =
                if (drama.category?.name.isNullOrEmpty()) android.view.View.GONE else android.view.View.VISIBLE
        }
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): GridVH {
        val binding = ItemDramaGridBinding.inflate(LayoutInflater.from(parent.context), parent, false)
        return GridVH(binding)
    }

    override fun onBindViewHolder(holder: GridVH, position: Int) {
        holder.bind(getItem(position))
    }

    companion object {
        private val DIFF = object : DiffUtil.ItemCallback<Drama>() {
            override fun areItemsTheSame(a: Drama, b: Drama) = a.id == b.id
            override fun areContentsTheSame(a: Drama, b: Drama) = a == b
        }
    }
}
