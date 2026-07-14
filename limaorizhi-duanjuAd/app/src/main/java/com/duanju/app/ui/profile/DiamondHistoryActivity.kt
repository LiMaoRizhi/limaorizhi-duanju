package com.duanju.app.ui.profile

import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import com.duanju.app.databinding.ActivityDiamondHistoryBinding
import com.duanju.app.databinding.ItemDiamondHistoryBinding
import com.duanju.app.network.DiamondTransaction
import com.duanju.app.network.RetrofitClient
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch

/**
 * 钻石明细页 — 展示用户钻石变动记录
 *
 * 数据来源: /api/user/diamond/history
 * 支持分页加载（上拉加载更多）
 */
class DiamondHistoryActivity : AppCompatActivity() {

    private lateinit var binding: ActivityDiamondHistoryBinding
    private lateinit var adapter: DiamondHistoryAdapter

    private val items = mutableListOf<DiamondTransaction>()
    private var currentPage = 1
    private var isLastPage = false
    private var isLoading = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        WindowCompat.setDecorFitsSystemWindows(window, false)

        binding = ActivityDiamondHistoryBinding.inflate(layoutInflater)
        setContentView(binding.root)

        setupInsets()
        setupRecyclerView()
        binding.btnBack.setOnClickListener { finish() }

        loadFirstPage()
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
        adapter = DiamondHistoryAdapter()
        binding.recyclerView.layoutManager = LinearLayoutManager(this)
        binding.recyclerView.adapter = adapter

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

    private fun loadFirstPage() {
        currentPage = 1
        isLastPage = false
        items.clear()
        fetchData(isRefresh = true)
    }

    private fun loadNextPage() {
        fetchData(isRefresh = false)
    }

    private fun fetchData(isRefresh: Boolean) {
        if (isLoading) return
        isLoading = true
        val targetPage = if (isRefresh) 1 else currentPage + 1

        lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.getDiamondHistory(page = targetPage, size = 20)
                if (resp.code == 200 && resp.data != null) {
                    val list = resp.data.list
                    if (isRefresh) {
                        items.clear()
                    }
                    items.addAll(list)
                    adapter.submitList(items.toList())
                    currentPage = targetPage
                    isLastPage = list.isEmpty()

                    if (items.isEmpty()) {
                        binding.recyclerView.visibility = View.GONE
                        binding.layoutEmpty.visibility = View.VISIBLE
                    } else {
                        binding.recyclerView.visibility = View.VISIBLE
                        binding.layoutEmpty.visibility = View.GONE
                    }
                }
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
                if (items.isEmpty()) {
                    binding.recyclerView.visibility = View.GONE
                    binding.layoutEmpty.visibility = View.VISIBLE
                }
            } finally {
                isLoading = false
            }
        }
    }

    private class DiamondHistoryAdapter :
        RecyclerView.Adapter<DiamondHistoryAdapter.ViewHolder>() {

        private val items = mutableListOf<DiamondTransaction>()

        fun submitList(newItems: List<DiamondTransaction>) {
            items.clear()
            items.addAll(newItems)
            notifyDataSetChanged()
        }

        class ViewHolder(val binding: ItemDiamondHistoryBinding) :
            RecyclerView.ViewHolder(binding.root)

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): ViewHolder {
            val binding = ItemDiamondHistoryBinding.inflate(
                LayoutInflater.from(parent.context), parent, false
            )
            return ViewHolder(binding)
        }

        override fun onBindViewHolder(holder: ViewHolder, position: Int) {
            val item = items[position]
            val b = holder.binding

            // 类型图标和标签
            val (icon, typeLabel) = when (item.type) {
                "checkin" -> "\u2713" to "签到"
                "vip" -> "V" to "兑换VIP"
                "drama" -> "D" to "解锁短剧"
                "admin" -> "A" to "管理员"
                else -> "?" to item.type
            }
            b.tvTypeIcon.text = icon

            // 说明
            b.tvRemark.text = item.remark ?: typeLabel

            // 时间（日期+时间）
            b.tvTime.text = item.createdAt?.let {
                val date = it.substringBefore("T").replace("-", "/")
                val time = it.substringAfter("T").take(5) // HH:mm
                "$date $time"
            } ?: ""

            // 变动数量：正数绿色，负数红色
            if (item.amount >= 0) {
                b.tvAmount.text = "+${item.amount}"
                b.tvAmount.setTextColor(0xFF16A34A.toInt())
            } else {
                b.tvAmount.text = item.amount.toString()
                b.tvAmount.setTextColor(0xFFDC2626.toInt())
            }
        }

        override fun getItemCount(): Int = items.size
    }
}
