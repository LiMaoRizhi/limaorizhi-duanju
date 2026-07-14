package com.duanju.app.ui.home

import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.Toast
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.fragment.app.Fragment
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import com.duanju.app.BuildConfig
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.FragmentRecommendBinding
import com.duanju.app.network.Drama
import com.duanju.app.network.DramaIdRequest
import com.duanju.app.network.RetrofitClient
import com.duanju.app.ui.BottomNavScrollCallback
import com.duanju.app.ui.animation.ParallaxScrollListener
import com.duanju.app.ui.login.LoginActivity
import com.duanju.app.ui.player.PlayerActivity
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch

/**
 * Feed Fragment 公共基类
 *
 * 子类只需实现 [fetchPage] 和 [mockData] 和 [emptyText] 即可。
 * 公共逻辑：RecyclerView + 骨架屏 + 下拉刷新 + 上拉加载 + 空状态 + Mock 兜底。
 */
abstract class BaseDramaFragment : Fragment() {

    private var _binding: FragmentRecommendBinding? = null
    protected val binding get() = _binding!!

    protected lateinit var adapter: DramaCardAdapter
    private lateinit var skeletonAdapter: SkeletonAdapter
    protected val dramaList = mutableListOf<Drama>()

    private var currentPage = 1
    private var isLastPage = false
    private var isLoading = false

    companion object {
        private const val PAGE_SIZE = 20
    }

    /** 子类提供：调用后端 API 获取分页数据 */
    protected abstract suspend fun fetchPage(page: Int, size: Int): List<Drama>?

    /** 子类提供：网络失败时的 Mock 兜底数据 */
    protected abstract fun mockData(): List<Drama>

    /** 子类提供：空状态提示文案 */
    protected abstract fun emptyText(): String

    override fun onCreateView(
        inflater: LayoutInflater,
        container: ViewGroup?,
        savedInstanceState: Bundle?
    ): View {
        _binding = FragmentRecommendBinding.inflate(inflater, container, false)
        return binding.root
    }

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)
        setupWindowInsets()
        setupRecyclerView()
        setupSwipeRefresh()
        loadFirstPage()
    }

    /**
     * 动态设置 RecyclerView 顶部 padding：状态栏高度 + 顶栏内容(96dp) + 8dp 间距
     * 替代 XML 中固定的 88dp，适配不同设备状态栏高度（刘海屏/水滴屏等）
     */
    private fun setupWindowInsets() {
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val statusBarHeight = insets.getInsets(WindowInsetsCompat.Type.statusBars()).top
            val density = resources.displayMetrics.density
            // HomeFragment 顶栏内容高度 96dp(两行布局) + 8dp 间距
            val topPadding = statusBarHeight + ((96 + 8) * density).toInt()
            binding.recyclerView.setPadding(
                binding.recyclerView.paddingStart,
                topPadding,
                binding.recyclerView.paddingEnd,
                binding.recyclerView.paddingBottom
            )
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
    }

    private fun setupRecyclerView() {
        skeletonAdapter = SkeletonAdapter()
        adapter = DramaCardAdapter(
            onItemClick = { drama ->
                val intent = Intent(requireContext(), PlayerActivity::class.java)
                intent.putExtra(PlayerActivity.EXTRA_DRAMA_ID, drama.id)
                startActivity(intent)
            },
            onLikeClick = { drama, liked ->
                onLikeClicked(drama, liked)
            },
            onBookmarkClick = { drama, bookmarked ->
                onBookmarkClicked(drama, bookmarked)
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
        binding.recyclerView.layoutManager = LinearLayoutManager(requireContext())
        binding.recyclerView.adapter = skeletonAdapter

        // 视差滚动
        binding.recyclerView.addOnScrollListener(ParallaxScrollListener(binding.recyclerView))

        // 顶部栏 + 底部导航栏滑动隐藏/展开（Twitter/X 风格）
        binding.recyclerView.addOnScrollListener(object : RecyclerView.OnScrollListener() {
            override fun onScrolled(rv: RecyclerView, dx: Int, dy: Int) {
                val atTop = !rv.canScrollVertically(-1)
                // 顶部栏隐藏/展开
                val home = parentFragment as? HomeFragment
                home?.onFeedScrolled(dy, atTop)
                // 底部导航栏隐藏/显示
                val activity = requireActivity() as? BottomNavScrollCallback
                activity?.onContentScrolled(dy, atTop)
            }
        })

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

    /**
     * 点赞回调：乐观更新 UI，异步调后端，失败时回滚。
     * 未登录用户回滚 UI 并引导登录，避免状态不一致。
     */
    private fun onLikeClicked(drama: Drama, liked: Boolean) {
        val token = UserManager.getToken()
        if (token == null) {
            // 未登录：回滚 UI 变化，引导登录
            adapter.rollbackLike(drama.id)
            Toast.makeText(requireContext(), "请先登录", Toast.LENGTH_SHORT).show()
            startActivity(Intent(requireContext(), LoginActivity::class.java))
            return
        }

        viewLifecycleOwner.lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.toggleLike(DramaIdRequest(drama.id))
                // 以服务端返回的 liked 状态为准，纠正本地可能的偏差
                resp.data?.liked?.let { serverLiked ->
                    if (serverLiked != liked) adapter.rollbackLike(drama.id)
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                adapter.rollbackLike(drama.id)
                Toast.makeText(requireContext(), "操作失败，请稍后重试", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun onBookmarkClicked(drama: Drama, bookmarked: Boolean) {
        val token = UserManager.getToken()
        if (token == null) {
            adapter.rollbackBookmark(drama.id)
            Toast.makeText(requireContext(), "请先登录", Toast.LENGTH_SHORT).show()
            startActivity(Intent(requireContext(), LoginActivity::class.java))
            return
        }

        viewLifecycleOwner.lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.toggleCollect(DramaIdRequest(drama.id))
                resp.data?.collected?.let { serverCollected ->
                    if (serverCollected != bookmarked) adapter.rollbackBookmark(drama.id)
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                adapter.rollbackBookmark(drama.id)
                Toast.makeText(requireContext(), "操作失败，请稍后重试", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun setupSwipeRefresh() {
        // X 推特风格：多色刷新指示器 + 浅色背景
        binding.swipeRefresh.setColorSchemeColors(
            android.graphics.Color.parseColor("#1d9bf0"),
            android.graphics.Color.parseColor("#8ecdf8"),
            android.graphics.Color.parseColor("#1d9bf0")
        )
        binding.swipeRefresh.setProgressBackgroundColorSchemeColor(
            android.graphics.Color.parseColor("#eff3f4")
        )
        binding.swipeRefresh.setOnRefreshListener {
            adapter.resetEnterAnimator()
            adapter.resetLocalState()
            loadFirstPage()
        }
    }

    private fun loadFirstPage() {
        isLastPage = false
        fetchData(isRefresh = true, targetPage = 1)
    }

    private fun loadNextPage() {
        fetchData(isRefresh = false, targetPage = currentPage + 1)
    }

    private fun fetchData(isRefresh: Boolean, targetPage: Int) {
        if (isLoading) return
        isLoading = true

        // 首次加载时显示骨架屏
        if (isRefresh && dramaList.isEmpty()) {
            binding.recyclerView.adapter = skeletonAdapter
        }

        viewLifecycleOwner.lifecycleScope.launch {
            try {
                val list = fetchPage(targetPage, PAGE_SIZE)

                if (list != null) {
                    if (isRefresh) {
                        dramaList.clear()
                    }
                    dramaList.addAll(list)
                    binding.recyclerView.adapter = adapter
                    adapter.submitList(dramaList.toList())

                    // 成功后才更新页码，避免失败时跳页
                    currentPage = targetPage

                    // 判断是否最后一页
                    isLastPage = list.isEmpty()
                }

                updateEmptyState()
            } catch (e: CancellationException) {
                // 协程取消必须重新抛出，否则会破坏 lifecycleScope 的取消语义
                throw e
            } catch (e: java.io.IOException) {
                // 网络层异常才走 Mock 兜底
                fallbackToMockIfNeeded()
                updateEmptyState()
            } catch (e: Exception) {
                // 其他异常（如解析失败）也兜底，但不静默吞 CancellationException
                fallbackToMockIfNeeded()
                updateEmptyState()
            } finally {
                isLoading = false
                _binding?.progressBar?.visibility = View.GONE
                _binding?.swipeRefresh?.isRefreshing = false
            }
        }
    }

    private fun fallbackToMockIfNeeded() {
        // release 模式禁用 Mock 兜底，避免向真实用户展示假数据
        if (!BuildConfig.DEBUG) return
        // 仅在数据为空时才用 Mock 兜底，保留已加载的真实数据
        if (dramaList.isEmpty()) {
            dramaList.clear()
            dramaList.addAll(mockData())
            binding.recyclerView.adapter = adapter
            adapter.submitList(dramaList.toList())
            // Mock 数据不分页，标记为最后一页避免无限上拉加载
            isLastPage = true
            // 同时重置 currentPage，避免下次上拉加载继续往后翻
            currentPage = 1
        }
    }

    private fun updateEmptyState() {
        if (dramaList.isEmpty()) {
            binding.layoutEmpty.visibility = View.VISIBLE
            binding.tvEmptyText.text = emptyText()
            binding.tvRetry.setOnClickListener {
                binding.layoutEmpty.visibility = View.GONE
                loadFirstPage()
            }
        } else {
            binding.layoutEmpty.visibility = View.GONE
        }
    }

    override fun onDestroyView() {
        super.onDestroyView()
        _binding = null
    }
}
