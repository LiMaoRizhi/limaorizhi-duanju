package com.duanju.app.ui.home

import android.content.Context
import android.graphics.drawable.GradientDrawable
import android.view.LayoutInflater
import android.view.ViewGroup
import androidx.core.content.ContextCompat
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.RecyclerView
import coil.load
import com.duanju.app.R
import com.duanju.app.databinding.ItemDramaCardBinding
import com.duanju.app.network.Drama
import com.duanju.app.network.UrlResolver
import com.duanju.app.ui.animation.BookmarkAnimationHelper
import com.duanju.app.ui.animation.CardEnterAnimator
import com.duanju.app.ui.animation.LikeAnimationHelper
import com.duanju.app.ui.components.ParticleLikeView
import com.duanju.app.ui.formatCount

/**
 * 短剧卡片适配器 — X 推特信息流风格
 *
 * 动画特效：
 * 1. 卡片入场动画（渐入+上滑+错开延迟）
 * 2. 点赞心形弹跳 + 粒子扩散
 * 3. 收藏书签弹跳 + 颜色渐变
 */
class DramaCardAdapter(
    private val onItemClick: (Drama) -> Unit,
    private val onLikeClick: ((Drama, Boolean) -> Unit)? = null,
    private val onBookmarkClick: ((Drama, Boolean) -> Unit)? = null,
    private val onShareClick: ((Drama) -> Unit)? = null
) : ListAdapter<Drama, DramaCardAdapter.ViewHolder>(DiffCallback) {

    private val enterAnimator = CardEnterAnimator()
    // 使用 LruCache(200) 而非 Set，避免长时间浏览后无界增长导致内存泄漏
    private val likedIds = object : androidx.collection.LruCache<Long, Boolean>(200) {}
    private val bookmarkedIds = object : androidx.collection.LruCache<Long, Boolean>(200) {}
    // 用户手动操作过的 ID 集合，避免 bind 时被后端状态覆盖
    private val manuallyTouchedLikes = object : androidx.collection.LruCache<Long, Boolean>(200) {}
    private val manuallyTouchedBookmarks = object : androidx.collection.LruCache<Long, Boolean>(200) {}

    inner class ViewHolder(
        val binding: ItemDramaCardBinding
    ) : RecyclerView.ViewHolder(binding.root) {

        init {
            binding.root.setOnClickListener {
                val position = bindingAdapterPosition
                if (position != RecyclerView.NO_POSITION) {
                    onItemClick(getItem(position))
                }
            }

            // 点赞按钮
            binding.btnLike.setOnClickListener {
                val position = bindingAdapterPosition
                if (position == RecyclerView.NO_POSITION) return@setOnClickListener
                val drama = getItem(position)
                val isLiked = toggleLike(drama.id)
                manuallyTouchedLikes.put(drama.id, true)
                binding.btnLike.isSelected = isLiked
                LikeAnimationHelper.playLikeAnimation(binding.btnLike, isLiked)
                if (isLiked) {
                    ParticleLikeView.burstAt(binding.root, binding.btnLike)
                }
                onLikeClick?.invoke(drama, isLiked)
            }

            // 收藏按钮
            binding.btnBookmark.setOnClickListener {
                val position = bindingAdapterPosition
                if (position == RecyclerView.NO_POSITION) return@setOnClickListener
                val drama = getItem(position)
                val isBookmarked = toggleBookmark(drama.id)
                manuallyTouchedBookmarks.put(drama.id, true)
                binding.btnBookmark.isSelected = isBookmarked
                BookmarkAnimationHelper.playBookmarkAnimation(binding.btnBookmark, isBookmarked)
                onBookmarkClick?.invoke(drama, isBookmarked)
            }

            // 分享按钮
            binding.btnShare.setOnClickListener {
                val position = bindingAdapterPosition
                if (position != RecyclerView.NO_POSITION) {
                    onShareClick?.invoke(getItem(position))
                }
            }
        }

        fun bind(drama: Drama) {
            // 封面图 — 加占位色和错误图，避免纯黑
            binding.ivCover.load(UrlResolver.resolve(drama.coverUrl)) {
                crossfade(true)
                placeholder(R.color.surface_variant)
                error(R.color.surface_variant)
            }

            // 标题
            binding.tvTitle.text = drama.title

            // 集数
            binding.tvEpisodes.text = "共${drama.totalEpisodes}集"

            // 播放量
            binding.tvPlayCount.text = "${formatCount(drama.playCount)}播放"

            // 标签
            val tags = drama.tags?.split(",")
            binding.tvTags.text = tags?.joinToString(" ") { "#$it" } ?: ""

            // 发布状态徽章
            bindStatusBadge(drama.status)

            // 同步后端返回的点赞/收藏状态到本地集合
            // 已在本地手动操作过的 ID 不覆盖（避免覆盖用户刚刚的点击）
            if (manuallyTouchedLikes.get(drama.id) == null) {
                if (drama.isLiked) likedIds.put(drama.id, true) else likedIds.remove(drama.id)
            }
            if (manuallyTouchedBookmarks.get(drama.id) == null) {
                if (drama.isCollected) bookmarkedIds.put(drama.id, true) else bookmarkedIds.remove(drama.id)
            }

            // 恢复点赞/收藏按钮状态
            binding.btnLike.isSelected = likedIds.get(drama.id) != null
            binding.btnBookmark.isSelected = bookmarkedIds.get(drama.id) != null
        }

        /** 绑定发布状态徽章 */
        private fun bindStatusBadge(status: Int) {
            val (text, colorRes) = when (status) {
                0 -> "即将上线" to R.color.status_upcoming
                1 -> "连载中" to R.color.status_ongoing
                2 -> "已下架" to R.color.status_offline
                else -> "连载中" to R.color.status_ongoing
            }
            binding.tvStatusBadge.text = text
            val drawable = binding.tvStatusBadge.background as? GradientDrawable
            drawable?.setColor(ContextCompat.getColor(itemView.context, colorRes))
        }
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): ViewHolder {
        val binding = ItemDramaCardBinding.inflate(
            LayoutInflater.from(parent.context),
            parent,
            false
        )
        return ViewHolder(binding)
    }

    override fun onBindViewHolder(holder: ViewHolder, position: Int) {
        holder.bind(getItem(position))
        // 卡片入场动画
        enterAnimator.playEnterAnimation(holder.itemView, getItem(position).id, position)
    }

    /** 切换点赞状态 */
    private fun toggleLike(dramaId: Long): Boolean {
        return if (likedIds.get(dramaId) != null) {
            likedIds.remove(dramaId)
            false
        } else {
            likedIds.put(dramaId, true)
            true
        }
    }

    /** 切换收藏状态 */
    private fun toggleBookmark(dramaId: Long): Boolean {
        return if (bookmarkedIds.get(dramaId) != null) {
            bookmarkedIds.remove(dramaId)
            false
        } else {
            bookmarkedIds.put(dramaId, true)
            true
        }
    }

    /**
     * API 调用失败时回滚点赞状态。
     * 调用方应在 onLikeClick 回调中捕获异常后调用此方法。
     */
    fun rollbackLike(dramaId: Long) {
        toggleLike(dramaId) // 反向切回原状态
        manuallyTouchedLikes.remove(dramaId)
        notifyItemChangedById(dramaId)
    }

    /** API 调用失败时回滚收藏状态 */
    fun rollbackBookmark(dramaId: Long) {
        toggleBookmark(dramaId)
        manuallyTouchedBookmarks.remove(dramaId)
        notifyItemChangedById(dramaId)
    }

    private fun notifyItemChangedById(dramaId: Long) {
        val position = currentList.indexOfFirst { it.id == dramaId }
        if (position >= 0) notifyItemChanged(position)
    }

    /** 重置入场动画（下拉刷新时调用） */
    fun resetEnterAnimator() {
        enterAnimator.reset()
    }

    /** 下拉刷新时清空本地状态，让后端返回的状态重新生效 */
    fun resetLocalState() {
        likedIds.evictAll()
        bookmarkedIds.evictAll()
        manuallyTouchedLikes.evictAll()
        manuallyTouchedBookmarks.evictAll()
    }

    companion object DiffCallback : DiffUtil.ItemCallback<Drama>() {
        override fun areItemsTheSame(oldItem: Drama, newItem: Drama): Boolean {
            return oldItem.id == newItem.id
        }

        override fun areContentsTheSame(oldItem: Drama, newItem: Drama): Boolean {
            return oldItem == newItem
        }
    }
}
