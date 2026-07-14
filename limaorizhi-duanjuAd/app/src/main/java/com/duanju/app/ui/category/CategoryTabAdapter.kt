package com.duanju.app.ui.category

import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import androidx.core.content.ContextCompat
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.RecyclerView
import com.duanju.app.R
import com.duanju.app.databinding.ItemCategoryTabBinding
import com.duanju.app.network.Category

/**
 * 分类标签适配器 — 横向列表
 *
 * 第一项固定为"全部"(id=0)，后续为后端返回的分类。
 * 选中态:文字高亮色 + 底部圆角指示条。
 */
class CategoryTabAdapter(
    private val onCategorySelected: (Category?) -> Unit
) : ListAdapter<Category, CategoryTabAdapter.TabVH>(DIFF) {

    private var selectedPosition = 0

    fun submitCategories(categories: List<Category>) {
        // id=0 代表"全部",name 在 bind() 中通过字符串资源显示
        val allItem = Category(0, "", null, 0, 1)
        submitList(listOf(allItem) + categories)
    }

    fun selectPosition(position: Int) {
        if (position == selectedPosition) return
        val old = selectedPosition
        selectedPosition = position
        notifyItemChanged(old)
        notifyItemChanged(position)
        val item = getItem(position)
        onCategorySelected(if (item.id == 0L) null else item)
    }

    inner class TabVH(val binding: ItemCategoryTabBinding) : RecyclerView.ViewHolder(binding.root) {
        init {
            binding.root.setOnClickListener {
                selectPosition(bindingAdapterPosition)
            }
        }

        fun bind(category: Category, isSelected: Boolean) {
            binding.tvTabName.text =
                if (category.id == 0L) itemView.context.getString(R.string.category_all)
                else category.name
            binding.tvTabName.setTextColor(
                ContextCompat.getColor(
                    itemView.context,
                    if (isSelected) R.color.tab_selected else R.color.tab_unselected
                )
            )
            binding.tvTabName.textSize = if (isSelected) 16f else 15f
            binding.vIndicator.visibility = if (isSelected) View.VISIBLE else View.GONE
            binding.tvTabName.post {
                binding.vIndicator.layoutParams.width = binding.tvTabName.width.coerceAtLeast(20)
                binding.vIndicator.requestLayout()
            }
        }
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): TabVH {
        val binding = ItemCategoryTabBinding.inflate(LayoutInflater.from(parent.context), parent, false)
        return TabVH(binding)
    }

    override fun onBindViewHolder(holder: TabVH, position: Int) {
        holder.bind(getItem(position), position == selectedPosition)
    }

    companion object {
        private val DIFF = object : DiffUtil.ItemCallback<Category>() {
            override fun areItemsTheSame(a: Category, b: Category) = a.id == b.id
            override fun areContentsTheSame(a: Category, b: Category) = a == b
        }
    }
}
