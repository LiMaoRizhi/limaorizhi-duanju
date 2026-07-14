package com.duanju.app.ui.category

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.text.Editable
import android.text.TextWatcher
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.animation.AlphaAnimation
import android.view.inputmethod.InputMethodManager
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.fragment.app.Fragment
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import com.duanju.app.BuildConfig
import com.duanju.app.R
import com.duanju.app.data.MockData
import com.duanju.app.databinding.FragmentCategoryBinding
import com.duanju.app.network.Drama
import com.duanju.app.network.RetrofitClient
import com.duanju.app.ui.BottomNavScrollCallback
import com.duanju.app.ui.components.GlassView
import com.duanju.app.ui.player.PlayerActivity
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/**
 * 分类页 Fragment — X 推特风格
 *
 * 顶部毛玻璃栏(标题 + 横向分类标签) + 2列短剧网格
 * 切换分类时列表平滑淡入淡出,支持下拉刷新和分页加载。
 */
class CategoryFragment : Fragment() {

    private var _binding: FragmentCategoryBinding? = null
    private val binding get() = _binding!!

    private lateinit var tabAdapter: CategoryTabAdapter
    private lateinit var gridAdapter: DramaGridAdapter

    private val dramaList = mutableListOf<Drama>()
    private var currentPage = 1
    private var isLastPage = false
    private var isLoading = false
    private var selectedCategoryId: Long? = null

    /** fadeOutGrid 排队的回调，onDestroyView 时移除避免 view 销毁后触发 */
    private var pendingFadeOut: Runnable? = null

    // 搜索模式状态
    private var isSearchMode = false
    private var searchKeyword: String = ""
    private var searchJob: Job? = null

    companion object {
        private const val PAGE_SIZE = 20
        private const val SEARCH_DEBOUNCE_MS = 400L
    }

    override fun onCreateView(
        inflater: LayoutInflater,
        container: ViewGroup?,
        savedInstanceState: Bundle?
    ): View {
        _binding = FragmentCategoryBinding.inflate(inflater, container, false)
        return binding.root
    }

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)

        setupBlur()
        setupWindowInsets()
        setupCategoryTabs()
        setupDramaGrid()
        setupSwipeRefresh()
        setupSearch()

        loadCategories()
        // 首次加载"全部"分类的短剧
        loadDramas(isRefresh = true)
    }

    private fun setupBlur() {
        val decorView = requireActivity().window.decorView
        GlassView.applyXStyle(binding.topBlurView, requireContext(), decorView)
    }

    private fun setupWindowInsets() {
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val statusBarHeight = insets.getInsets(WindowInsetsCompat.Type.statusBars()).top
            binding.topBlurView.setPadding(0, statusBarHeight, 0, 0)
            // 动态设置 RecyclerView 顶部间距：状态栏 + 顶栏内容(45dp) + 8dp 间距
            val density = resources.displayMetrics.density
            val topPadding = statusBarHeight + ((45 + 8) * density).toInt()
            binding.rvDramaGrid.setPadding(
                binding.rvDramaGrid.paddingStart,
                topPadding,
                binding.rvDramaGrid.paddingEnd,
                binding.rvDramaGrid.paddingBottom
            )
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
    }

    private fun setupCategoryTabs() {
        tabAdapter = CategoryTabAdapter { category ->
            selectedCategoryId = category?.id
            currentPage = 1
            isLastPage = false
            dramaList.clear()
            fadeOutGrid { loadDramas(isRefresh = true) }
        }
        binding.rvCategoryTabs.layoutManager =
            LinearLayoutManager(requireContext(), LinearLayoutManager.HORIZONTAL, false)
        binding.rvCategoryTabs.adapter = tabAdapter
    }

    private fun setupDramaGrid() {
        gridAdapter = DramaGridAdapter { drama ->
            val intent = Intent(requireContext(), PlayerActivity::class.java)
            intent.putExtra(PlayerActivity.EXTRA_DRAMA_ID, drama.id)
            startActivity(intent)
        }
        val layoutManager = GridLayoutManager(requireContext(), 2)
        binding.rvDramaGrid.layoutManager = layoutManager
        binding.rvDramaGrid.adapter = gridAdapter

        // 上拉加载更多 + 底部导航栏滑动隐藏/显示
        binding.rvDramaGrid.addOnScrollListener(object : RecyclerView.OnScrollListener() {
            override fun onScrolled(rv: RecyclerView, dx: Int, dy: Int) {
                // 底部导航栏 X 风格滑动隐藏/显示
                val activity = requireActivity() as? BottomNavScrollCallback
                val atTop = !rv.canScrollVertically(-1)
                activity?.onContentScrolled(dy, atTop)

                // 上拉加载更多
                if (dy <= 0 || isLoading || isLastPage) return
                val lastVisible = layoutManager.findLastVisibleItemPosition()
                val total = layoutManager.itemCount
                if (lastVisible >= total - 3) {
                    val title = if (isSearchMode) searchKeyword else null
                    loadDramas(isRefresh = false, title = title)
                }
            }
        })
    }

    private fun setupSearch() {
        // 点击搜索图标 → 进入搜索模式
        binding.ivSearch.setOnClickListener {
            enterSearchMode()
        }

        // 搜索栏返回按钮 → 退出搜索模式
        binding.ivSearchBack.setOnClickListener {
            exitSearchMode()
        }

        // 清除输入
        binding.ivSearchClear.setOnClickListener {
            binding.etSearch.text.clear()
            binding.etSearch.requestFocus()
        }

        // 输入监听 + 防抖搜索
        binding.etSearch.addTextChangedListener(object : TextWatcher {
            override fun beforeTextChanged(s: CharSequence?, start: Int, count: Int, after: Int) {}
            override fun onTextChanged(s: CharSequence?, start: Int, before: Int, count: Int) {}
            override fun afterTextChanged(s: Editable?) {
                val text = s?.toString()?.trim() ?: ""
                binding.ivSearchClear.visibility =
                    if (text.isNotEmpty()) View.VISIBLE else View.GONE

                // 防抖：取消上一次搜索，延迟后触发新搜索
                searchJob?.cancel()
                if (text.isEmpty()) {
                    dramaList.clear()
                    gridAdapter.submitList(emptyList())
                    binding.tvEmpty.visibility = View.GONE
                } else {
                    searchJob = viewLifecycleOwner.lifecycleScope.launch {
                        delay(SEARCH_DEBOUNCE_MS)
                        searchKeyword = text
                        currentPage = 1
                        isLastPage = false
                        dramaList.clear()
                        loadDramas(isRefresh = true, title = text)
                    }
                }
            }
        })
    }

    private fun enterSearchMode() {
        isSearchMode = true
        binding.layoutCategoryBar.visibility = View.GONE
        binding.layoutSearchBar.visibility = View.VISIBLE
        binding.etSearch.requestFocus()
        val imm = requireContext().getSystemService(Context.INPUT_METHOD_SERVICE) as InputMethodManager
        imm.showSoftInput(binding.etSearch, InputMethodManager.SHOW_IMPLICIT)
    }

    private fun exitSearchMode() {
        isSearchMode = false
        searchJob?.cancel()
        binding.etSearch.text.clear()
        binding.layoutSearchBar.visibility = View.GONE
        binding.layoutCategoryBar.visibility = View.VISIBLE
        val imm = requireContext().getSystemService(Context.INPUT_METHOD_SERVICE) as InputMethodManager
        imm.hideSoftInputFromWindow(binding.etSearch.windowToken, 0)
        // 恢复分类列表
        currentPage = 1
        isLastPage = false
        dramaList.clear()
        loadDramas(isRefresh = true)
    }

    private fun setupSwipeRefresh() {
        binding.swipeRefresh.setOnRefreshListener {
            currentPage = 1
            isLastPage = false
            dramaList.clear()
            val title = if (isSearchMode) searchKeyword else null
            loadDramas(isRefresh = true, title = title)
        }
    }

    private fun loadCategories() {
        viewLifecycleOwner.lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.getCategories()
                if (resp.code == 200 && resp.data != null) {
                    tabAdapter.submitCategories(resp.data)
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                // 网络失败用 Mock 分类兜底（release 禁用）
                if (BuildConfig.DEBUG) {
                    tabAdapter.submitCategories(MockData.categories.values.toList())
                }
            }
        }
    }

    private fun loadDramas(isRefresh: Boolean, title: String? = null) {
        if (isLoading) return
        isLoading = true

        viewLifecycleOwner.lifecycleScope.launch {
            try {
                // 搜索模式忽略分类筛选，仅按标题搜索
                val categoryId = if (title != null) null else selectedCategoryId
                val resp = RetrofitClient.api.getDramas(
                    categoryId = categoryId,
                    title = title,
                    page = currentPage,
                    size = PAGE_SIZE
                )
                if (resp.code == 200 && resp.data != null) {
                    val list = resp.data.list
                    if (isRefresh) {
                        dramaList.clear()
                        fadeInGrid()
                    }
                    dramaList.addAll(list)
                    gridAdapter.submitList(dramaList.toList())
                    updateEmptyState()

                    if (list.size < PAGE_SIZE) {
                        isLastPage = true
                    } else {
                        currentPage++
                    }
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: java.io.IOException) {
                // 网络失败用 Mock 兜底（仅 debug 首次加载，非搜索模式）
                if (BuildConfig.DEBUG && isRefresh && dramaList.isEmpty() && title == null) {
                    val mockList = MockData.recommendDramas.filter {
                        selectedCategoryId == null || it.categoryId == selectedCategoryId
                    }
                    dramaList.clear()
                    dramaList.addAll(mockList)
                    gridAdapter.submitList(dramaList.toList())
                    fadeInGrid()
                    updateEmptyState()
                    isLastPage = true
                }
            } catch (e: Exception) {
                // 其他异常静默
            } finally {
                isLoading = false
                _binding?.swipeRefresh?.isRefreshing = false
            }
        }
    }

    private fun updateEmptyState() {
        binding.tvEmpty.text = getString(
            if (isSearchMode) R.string.search_empty else R.string.category_empty
        )
        binding.tvEmpty.visibility =
            if (dramaList.isEmpty()) View.VISIBLE else View.GONE
    }

    private fun fadeOutGrid(onEnd: () -> Unit) {
        val rv = binding.rvDramaGrid
        // 清掉上一次还没触发的回调，避免快速切换分类时回调堆积
        pendingFadeOut?.let { rv.removeCallbacks(it) }
        val runnable = Runnable { onEnd() }
        pendingFadeOut = runnable
        rv.startAnimation(AlphaAnimation(1f, 0f).apply { duration = 150 })
        rv.postDelayed(runnable, 150)
    }

    private fun fadeInGrid() {
        val anim = AlphaAnimation(0f, 1f).apply { duration = 200 }
        binding.rvDramaGrid.startAnimation(anim)
    }

    override fun onDestroyView() {
        super.onDestroyView()
        searchJob?.cancel()
        searchJob = null
        pendingFadeOut?.let { _binding?.rvDramaGrid?.removeCallbacks(it) }
        pendingFadeOut = null
        _binding = null
    }
}
