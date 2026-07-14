package com.duanju.app.ui.profile

import android.content.Intent
import android.os.Bundle
import android.view.View
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import com.duanju.app.R
import com.duanju.app.databinding.ActivityDramaListBinding
import com.duanju.app.network.Drama
import com.duanju.app.network.RetrofitClient
import com.duanju.app.ui.home.DramaCardAdapter
import com.duanju.app.ui.player.PlayerActivity
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch

/**
 * 通用短剧列表页 — 观看历史 / 我的收藏 / 我的点赞 / 付费解锁
 *
 * 通过 EXTRA_TYPE 区分加载哪种数据，复用 DramaCardAdapter 保持 UI 一致。
 */
class DramaListActivity : AppCompatActivity() {

    private lateinit var binding: ActivityDramaListBinding
    private lateinit var adapter: DramaCardAdapter
    private val dramaList = mutableListOf<Drama>()

    private var currentPage = 1
    private var isLastPage = false
    private var isLoading = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        WindowCompat.setDecorFitsSystemWindows(window, false)

        binding = ActivityDramaListBinding.inflate(layoutInflater)
        setContentView(binding.root)

        val type = intent.getIntExtra(EXTRA_TYPE, TYPE_FAVORITES)

        binding.tvTitle.text = when (type) {
            TYPE_HISTORY -> getString(R.string.setting_watch_history)
            TYPE_LIKES -> "我的点赞"
            TYPE_PAID -> "付费解锁"
            else -> getString(R.string.setting_favorites)
        }

        setupInsets()
        setupRecyclerView()
        binding.btnBack.setOnClickListener { finish() }

        loadFirstPage(type)
    }

    private fun setupInsets() {
        ViewCompat.setOnApplyWindowInsetsListener(binding.rootLayout) { _, insets ->
            val statusBarHeight = insets.getInsets(WindowInsetsCompat.Type.statusBars()).top
            binding.topBar.setPadding(
                binding.topBar.paddingStart,
                statusBarHeight + binding.topBar.paddingBottom,
                binding.topBar.paddingEnd,
                binding.topBar.paddingBottom
            )
            insets
        }
        ViewCompat.requestApplyInsets(binding.rootLayout)
    }

    private fun setupRecyclerView() {
        adapter = DramaCardAdapter(
            onItemClick = { drama ->
                val intent = Intent(this, PlayerActivity::class.java)
                intent.putExtra(PlayerActivity.EXTRA_DRAMA_ID, drama.id)
                startActivity(intent)
            },
            onShareClick = { drama ->
                val shareText = "${drama.title} - 来看短剧！"
                val intent = Intent(Intent.ACTION_SEND).apply {
                    type = "text/plain"
                    putExtra(Intent.EXTRA_TEXT, shareText)
                }
                startActivity(Intent.createChooser(intent, "分享到"))
            }
        )
        binding.recyclerView.layoutManager = LinearLayoutManager(this)
        binding.recyclerView.adapter = adapter

        // 上拉加载更多
        binding.recyclerView.addOnScrollListener(object : RecyclerView.OnScrollListener() {
            override fun onScrolled(rv: RecyclerView, dx: Int, dy: Int) {
                if (dy <= 0 || isLoading || isLastPage) return
                val layoutManager = rv.layoutManager as? LinearLayoutManager ?: return
                val lastVisible = layoutManager.findLastVisibleItemPosition()
                val total = layoutManager.itemCount
                if (lastVisible >= total - 3) {
                    loadNextPage()
                }
            }
        })
    }

    private fun loadFirstPage(type: Int) {
        isLastPage = false
        fetchData(isRefresh = true, targetPage = 1, type = type)
    }

    private fun loadNextPage() {
        val type = intent.getIntExtra(EXTRA_TYPE, TYPE_FAVORITES)
        fetchData(isRefresh = false, targetPage = currentPage + 1, type = type)
    }

    private fun fetchData(isRefresh: Boolean, targetPage: Int, type: Int) {
        if (isLoading) return
        isLoading = true

        lifecycleScope.launch {
            try {
                val dramas: List<Drama> = when (type) {
                    TYPE_HISTORY -> {
                        val resp = RetrofitClient.api.getHistory(page = targetPage, size = PAGE_SIZE)
                        resp.data?.list?.mapNotNull { it.drama } ?: emptyList()
                    }
                    TYPE_LIKES -> {
                        val resp = RetrofitClient.api.getLikes(page = targetPage, size = PAGE_SIZE)
                        resp.data?.list ?: emptyList()
                    }
                    TYPE_PAID -> {
                        val resp = RetrofitClient.api.getPaidDramas(page = targetPage, size = PAGE_SIZE)
                        resp.data?.list ?: emptyList()
                    }
                    else -> {
                        val resp = RetrofitClient.api.getCollects(page = targetPage, size = PAGE_SIZE)
                        resp.data?.list ?: emptyList()
                    }
                }

                if (isRefresh) {
                    dramaList.clear()
                }
                dramaList.addAll(dramas)
                adapter.submitList(dramaList.toList())

                // 成功后才更新页码，避免失败时跳页
                currentPage = targetPage
                // 返回空列表说明已到最后一页
                isLastPage = dramas.isEmpty()

                updateEmptyState(type)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                if (dramaList.isEmpty()) {
                    binding.recyclerView.visibility = View.GONE
                    binding.layoutEmpty.visibility = View.VISIBLE
                    binding.tvEmptyText.text = "加载失败，请稍后重试"
                }
            } finally {
                isLoading = false
            }
        }
    }

    private fun updateEmptyState(type: Int) {
        if (dramaList.isEmpty()) {
            binding.recyclerView.visibility = View.GONE
            binding.layoutEmpty.visibility = View.VISIBLE
            binding.tvEmptyText.text = when (type) {
                TYPE_HISTORY -> "暂无观看历史"
                TYPE_LIKES -> "暂无点赞"
                TYPE_PAID -> "暂无付费短剧"
                else -> "暂无收藏"
            }
        } else {
            binding.recyclerView.visibility = View.VISIBLE
            binding.layoutEmpty.visibility = View.GONE
        }
    }

    companion object {
        private const val PAGE_SIZE = 20
        const val EXTRA_TYPE = "extra_type"
        const val TYPE_FAVORITES = 0
        const val TYPE_HISTORY = 1
        const val TYPE_LIKES = 2
        const val TYPE_PAID = 3
    }
}
