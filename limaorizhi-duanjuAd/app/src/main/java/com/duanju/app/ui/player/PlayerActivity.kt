package com.duanju.app.ui.player

import android.content.Intent
import android.os.Build
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.lifecycle.lifecycleScope
import androidx.media3.common.MediaItem
import androidx.media3.common.Player
import androidx.media3.exoplayer.ExoPlayer
import androidx.recyclerview.widget.RecyclerView
import androidx.viewpager2.widget.ViewPager2
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.ActivityPlayerBinding
import com.duanju.app.databinding.ItemPlayerBinding
import com.duanju.app.network.ApiService
import com.duanju.app.network.Drama
import com.duanju.app.network.DramaIdRequest
import com.duanju.app.network.Episode
import com.duanju.app.network.HistoryRequest
import com.duanju.app.network.RetrofitClient
import com.duanju.app.network.UrlResolver
import com.duanju.app.ui.formatCount
import androidx.appcompat.app.AlertDialog
import com.alipay.sdk.app.PayTask
import com.duanju.app.network.CreateOrderRequest
import com.duanju.app.network.DiamondBalance
import com.duanju.app.network.ExchangeDramaRequest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/**
 * 短剧播放页 — 竖屏全屏，ViewPager2 上下滑动切换集数
 *
 * 架构：
 * - ViewPager2 (vertical) 管理多集页面
 * - 每个 ViewHolder 独立持有 ExoPlayer 实例，切换页面时暂停旧页面、播放新页面
 * - ViewHolder 被回收时释放 ExoPlayer，避免内存泄漏
 */
class PlayerActivity : AppCompatActivity() {

    private lateinit var binding: ActivityPlayerBinding
    private var pagerAdapter: EpisodePagerAdapter? = null
    private var dramaId: Long = -1L
    private var lastVipStatus: Boolean = false
    private var diamondBalance: DiamondBalance? = null
    private var episodes: List<Episode> = emptyList()

    companion object {
        const val EXTRA_DRAMA_ID = "drama_id"
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // 全屏沉浸式 — 彻底隐藏系统栏（滑动边缘可临时显示后自动隐藏）
        WindowCompat.setDecorFitsSystemWindows(window, false)
        val controller = WindowCompat.getInsetsController(window, window.decorView)
        controller.systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        controller.hide(WindowInsetsCompat.Type.systemBars())
        window.statusBarColor = android.graphics.Color.TRANSPARENT
        window.navigationBarColor = android.graphics.Color.TRANSPARENT

        // 刘海屏/挖孔屏 — 内容延伸到刘海区域，实现真正全屏
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            window.attributes.layoutInDisplayCutoutMode =
                WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES
        }

        binding = ActivityPlayerBinding.inflate(layoutInflater)
        setContentView(binding.root)

        // 动态适配系统栏间距（沉浸时 insets=0，系统栏临时显示时自动下移覆盖层 UI）
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val systemBars = insets.getInsets(WindowInsetsCompat.Type.systemBars())
            val density = resources.displayMetrics.density
            (binding.btnBack.layoutParams as ViewGroup.MarginLayoutParams).topMargin =
                systemBars.top + (8 * density).toInt()
            (binding.tvEpisodeIndicator.layoutParams as ViewGroup.MarginLayoutParams).topMargin =
                systemBars.top + (12 * density).toInt()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

        binding.btnBack.setOnClickListener { finish() }

        val dramaId = intent.getLongExtra(EXTRA_DRAMA_ID, -1L)
        if (dramaId == -1L) {
            Toast.makeText(this, "参数错误", Toast.LENGTH_SHORT).show()
            finish()
            return
        }

        loadData(dramaId)
        lastVipStatus = UserManager.getCurrentUser()?.isVip == true
        loadDiamondBalance()
    }

    override fun onResume() {
        super.onResume()
        // 从 VIP 购买页返回时，检查 VIP 状态是否变化
        val currentVip = UserManager.getCurrentUser()?.isVip == true
        if (currentVip != lastVipStatus && dramaId != -1L) {
            lastVipStatus = currentVip
            loadData(dramaId)
        }
        // 刷新钻石余额（可能在其他页面消费了钻石）
        loadDiamondBalance()
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) {
            // 从其他窗口返回时重新隐藏系统栏，保持沉浸状态
            WindowCompat.getInsetsController(window, window.decorView)
                .hide(WindowInsetsCompat.Type.systemBars())
        }
    }

    private fun loadData(dramaId: Long) {
        this.dramaId = dramaId
        binding.progressLoading.visibility = View.VISIBLE
        lifecycleScope.launch {
            try {
                // 并行获取短剧详情 + 集数列表
                val dramaResp = RetrofitClient.api.getDramaDetail(dramaId)
                val episodesResp = RetrofitClient.api.getDramaEpisodes(dramaId)

                val drama = if (dramaResp.code == 200) dramaResp.data else null
                val eps = if (episodesResp.code == 200) episodesResp.data ?: emptyList() else emptyList()

                if (eps.isEmpty()) {
                    binding.progressLoading.visibility = View.GONE
                    Toast.makeText(this@PlayerActivity, "暂无可播放的集数", Toast.LENGTH_SHORT).show()
                    finish()
                    return@launch
                }

                // 尝试获取播放历史以恢复进度
                var startEpisodeIndex = 0
                var startPlayPosition = 0L
                val token = UserManager.getToken()
                if (!token.isNullOrEmpty()) {
                    try {
                        val historyResp = RetrofitClient.api.getHistoryByDrama(dramaId)
                        if (historyResp.code == 200 && historyResp.data != null) {
                            val history = historyResp.data!!
                            val idx = eps.indexOfFirst { it.id == history.episodeId }
                            if (idx >= 0) {
                                startEpisodeIndex = idx
                                startPlayPosition = history.playPosition
                            }
                        }
                    } catch (_: Exception) { }
                }

                binding.progressLoading.visibility = View.GONE
                episodes = eps
                setupViewPager(drama, eps, startEpisodeIndex, startPlayPosition)

                // 记录播放（增加播放计数 + 保存初始历史）
                recordPlay(dramaId, eps[startEpisodeIndex].id)

            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                binding.progressLoading.visibility = View.GONE
                Toast.makeText(this@PlayerActivity, "加载失败: ${e.message}", Toast.LENGTH_SHORT).show()
                finish()
            }
        }
    }

    private fun setupViewPager(drama: Drama?, eps: List<Episode>, startEpisodeIndex: Int, startPlayPosition: Long) {
        pagerAdapter = EpisodePagerAdapter(
            episodes = eps,
            drama = drama,
            api = RetrofitClient.api,
            token = UserManager.getToken(),
            startEpisodeIndex = startEpisodeIndex,
            startPlayPosition = startPlayPosition,
            onLikeToggle = { d, liked ->
                // 乐观更新已在 ViewHolder 内处理，这里做后端同步
                val t = UserManager.getToken()
                if (t.isNullOrEmpty()) return@EpisodePagerAdapter
                lifecycleScope.launch {
                    try {
                        RetrofitClient.api.toggleLike(DramaIdRequest(d.id))
                    } catch (_: Exception) { }
                }
            },
            onCollectToggle = { d, collected ->
                val t = UserManager.getToken()
                if (t.isNullOrEmpty()) return@EpisodePagerAdapter
                lifecycleScope.launch {
                    try {
                        RetrofitClient.api.toggleCollect(DramaIdRequest(d.id))
                    } catch (_: Exception) { }
                }
            },
            onUnlockVip = {
                startActivity(Intent(this, com.duanju.app.ui.payment.VipActivity::class.java))
            },
            onUnlockDrama = { d ->
                showUnlockConfirmDialog(d)
            },
            onUnlockDiamond = { d ->
                showDiamondUnlockDialog(d)
            },
            onLeaveEpisode = { episode, position ->
                // 切换集数前保存当前播放位置
                saveHistoryWithPosition(episode, position)
            },
            onEpisodeEnded = { currentPosition ->
                // 自动播放下一集
                if (currentPosition + 1 < eps.size) {
                    binding.viewPager.setCurrentItem(currentPosition + 1, true)
                }
            }
        )
        binding.viewPager.adapter = pagerAdapter
        // 设置初始集数（恢复播放进度）
        if (startEpisodeIndex > 0 && startEpisodeIndex < eps.size) {
            binding.viewPager.setCurrentItem(startEpisodeIndex, false)
        }
        binding.viewPager.registerOnPageChangeCallback(object : ViewPager2.OnPageChangeCallback() {
            override fun onPageSelected(position: Int) {
                pagerAdapter?.onPageChanged(position)
                // 更新集数指示器
                binding.tvEpisodeIndicator.visibility = View.VISIBLE
                binding.tvEpisodeIndicator.text = "第${position + 1}集 / 共${eps.size}集"
                // 保存播放历史（新集数，位置为0）
                saveHistory(eps[position])
            }
        })
    }

    private fun recordPlay(dramaId: Long, episodeId: Long) {
        val token = UserManager.getToken()
        if (token.isNullOrEmpty()) return
        lifecycleScope.launch {
            try {
                RetrofitClient.api.recordPlay(
                    dramaId,
                    HistoryRequest(dramaId, episodeId, 0L)
                )
            } catch (_: Exception) { }
        }
    }

    private fun saveHistory(episode: Episode) {
        val token = UserManager.getToken()
        if (token.isNullOrEmpty()) return
        lifecycleScope.launch {
            try {
                RetrofitClient.api.saveHistory(
                    HistoryRequest(
                        dramaId = episode.dramaId,
                        episodeId = episode.id,
                        playPosition = 0L
                    )
                )
            } catch (_: Exception) { }
        }
    }

    /**
     * 保存播放历史（含实际播放位置）
     */
    private fun saveHistoryWithPosition(episode: Episode, position: Long) {
        val token = UserManager.getToken()
        if (token.isNullOrEmpty()) return
        lifecycleScope.launch {
            try {
                RetrofitClient.api.saveHistory(
                    HistoryRequest(
                        dramaId = episode.dramaId,
                        episodeId = episode.id,
                        playPosition = position
                    )
                )
            } catch (_: Exception) { }
        }
    }

    // ========== 付费解锁逻辑 ==========

    private fun showUnlockConfirmDialog(drama: Drama) {
        val token = UserManager.getToken()
        if (token.isNullOrEmpty()) {
            Toast.makeText(this, "请先登录", Toast.LENGTH_SHORT).show()
            startActivity(Intent(this, com.duanju.app.ui.login.LoginActivity::class.java))
            return
        }

        val price = drama.price ?: "0"
        val diamondCost = diamondBalance?.dramaUnlockCost ?: 50
        val currentDiamonds = UserManager.getCurrentUser()?.diamonds ?: 0
        AlertDialog.Builder(this)
            .setTitle("购买本剧")
            .setMessage("${drama.title}\n支付宝: \u00a5$price\n钻石兑换: $diamondCost 钻石（当前余额 $currentDiamonds）\n\n购买后永久解锁全部集数")
            .setPositiveButton("支付宝支付") { _, _ ->
                purchaseDrama(drama)
            }
            .setNeutralButton("钻石解锁") { _, _ ->
                showDiamondUnlockDialog(drama)
            }
            .setNegativeButton("取消", null)
            .show()
    }

    private fun purchaseDrama(drama: Drama) {
        lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.createOrder(
                    CreateOrderRequest(subjectType = "drama", subjectId = drama.id)
                )
                if (resp.code != 200 || resp.data == null) {
                    Toast.makeText(
                        this@PlayerActivity,
                        resp.message.ifEmpty { "创建订单失败" },
                        Toast.LENGTH_SHORT
                    ).show()
                    return@launch
                }

                val orderResult = resp.data
                val payResult = payWithAlipay(orderResult.payString)

                when (payResult) {
                    9000 -> {
                        queryOrderAndReload(orderResult.orderNo)
                    }
                    8000 -> {
                        // 支付处理中，轮询订单状态等待结果
                        Toast.makeText(this@PlayerActivity, "支付处理中，请稍候...", Toast.LENGTH_SHORT).show()
                        queryOrderAndReload(orderResult.orderNo)
                    }
                    else -> {
                        Toast.makeText(
                            this@PlayerActivity,
                            if (payResult == 6001) "支付已取消" else "支付未完成",
                            Toast.LENGTH_SHORT
                        ).show()
                    }
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Toast.makeText(this@PlayerActivity, "支付失败: ${e.message}", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private suspend fun payWithAlipay(orderInfo: String): Int = withContext(Dispatchers.IO) {
        val payTask = PayTask(this@PlayerActivity)
        val result = payTask.payV2(orderInfo, true)
        val resultStatus = result["resultStatus"]
        // 9000 = 成功, 8000 = 处理中, 6001 = 用户取消, 其他 = 失败
        resultStatus?.toIntOrNull() ?: -1
    }

    private fun queryOrderAndReload(orderNo: String) {
        lifecycleScope.launch {
            try {
                var done = false
                for (attempt in 0..14) {
                    val resp = RetrofitClient.api.queryOrderStatus(orderNo)
                    if (resp.code == 200 && resp.data != null) {
                        when (resp.data.status) {
                            1 -> {
                                Toast.makeText(this@PlayerActivity, "解锁成功！", Toast.LENGTH_SHORT).show()
                                if (dramaId != -1L) {
                                    loadData(dramaId)
                                }
                                done = true
                                break
                            }
                            2 -> {
                                // 订单已关闭
                                Toast.makeText(
                                    this@PlayerActivity,
                                    "订单已关闭，如已付款请联系客服",
                                    Toast.LENGTH_LONG
                                ).show()
                                done = true
                                break
                            }
                        }
                    }
                    if (attempt < 14) {
                        delay(1000)
                    }
                }
                if (!done && dramaId != -1L) {
                    // 轮询超时，后端回调可能已处理，重新加载确认最终状态
                    loadData(dramaId)
                }
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
                if (dramaId != -1L) {
                    loadData(dramaId)
                }
            }
        }
    }

    // ========== 钻石解锁逻辑 ==========

    private fun loadDiamondBalance() {
        val token = UserManager.getToken()
        if (token.isNullOrEmpty()) return

        lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.getDiamondBalance()
                if (resp.code == 200 && resp.data != null) {
                    diamondBalance = resp.data
                }
            } catch (_: Exception) {
                // 静默失败
            }
        }
    }

    private fun showDiamondUnlockDialog(drama: Drama) {
        val token = UserManager.getToken()
        if (token.isNullOrEmpty()) {
            Toast.makeText(this, "请先登录", Toast.LENGTH_SHORT).show()
            startActivity(Intent(this, com.duanju.app.ui.login.LoginActivity::class.java))
            return
        }

        val cost = diamondBalance?.dramaUnlockCost ?: 50
        val currentDiamonds = UserManager.getCurrentUser()?.diamonds ?: 0
        val canAfford = currentDiamonds >= cost

        val message = if (canAfford) {
            "${drama.title}\n消耗：$cost 钻石\n当前余额：$currentDiamonds 钻石\n\n兑换后永久解锁本剧全部集数"
        } else {
            "${drama.title}\n消耗：$cost 钻石\n当前余额：$currentDiamonds 钻石\n\n钻石不足，请先签到获取或开通VIP"
        }

        val builder = AlertDialog.Builder(this)
            .setTitle("钻石解锁")
            .setMessage(message)
            .setNegativeButton("取消", null)

        if (canAfford) {
            builder.setPositiveButton("确认兑换") { _, _ ->
                exchangeDramaWithDiamonds(drama)
            }
        } else {
            builder.setPositiveButton("去签到") { _, _ ->
                // 返回后 MoreFragment 会自动加载签到状态
                finish()
            }
            builder.setNeutralButton("开通VIP") { _, _ ->
                startActivity(Intent(this, com.duanju.app.ui.payment.VipActivity::class.java))
            }
        }
        builder.show()
    }

    private fun exchangeDramaWithDiamonds(drama: Drama) {
        lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.exchangeDramaWithDiamonds(
                    ExchangeDramaRequest(drama.id)
                )
                if (resp.code == 200 && resp.data != null) {
                    UserManager.updateUser(resp.data)
                    Toast.makeText(this@PlayerActivity, "解锁成功！", Toast.LENGTH_SHORT).show()
                    if (dramaId != -1L) {
                        loadData(dramaId)
                    }
                } else {
                    Toast.makeText(
                        this@PlayerActivity,
                        resp.message.ifEmpty { "兑换失败" },
                        Toast.LENGTH_SHORT
                    ).show()
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Toast.makeText(this@PlayerActivity, "网络错误", Toast.LENGTH_SHORT).show()
            }
        }
    }

    override fun onPause() {
        super.onPause()
        // 离开播放页时保存当前播放位置
        val adapter = pagerAdapter
        if (dramaId != -1L && adapter != null && episodes.isNotEmpty()) {
            val pos = adapter.getCurrentPlayerPosition()
            val episode = adapter.getCurrentEpisode()
            if (episode != null && pos > 0) {
                saveHistoryWithPosition(episode, pos)
            }
        }
    }

    override fun onDestroy() {
        super.onDestroy()
        pagerAdapter?.releaseAll()
    }
}

/**
 * ViewPager2 适配器 — 每页一个 ExoPlayer 实例
 *
 * 生命周期管理：
 * - onBindViewHolder: 创建 ExoPlayer + 加载媒体 + 绑定 UI
 * - onViewRecycled: 释放 ExoPlayer + 清空 PlayerView
 * - onPageChanged: 暂停旧页面 → 播放新页面
 */
class EpisodePagerAdapter(
    private val episodes: List<Episode>,
    private val drama: Drama?,
    private val api: ApiService,
    private val token: String?,
    private val startEpisodeIndex: Int = 0,
    private val startPlayPosition: Long = 0L,
    private val onLikeToggle: (Drama, Boolean) -> Unit,
    private val onCollectToggle: (Drama, Boolean) -> Unit,
    private val onUnlockVip: () -> Unit,
    private val onUnlockDrama: (Drama) -> Unit,
    private val onUnlockDiamond: (Drama) -> Unit,
    private val onLeaveEpisode: (Episode, Long) -> Unit = { _, _ -> },
    private val onEpisodeEnded: (Int) -> Unit = {}
) : RecyclerView.Adapter<EpisodePagerAdapter.PlayerVH>() {

    private var currentPos = -1
    private val players = mutableMapOf<Int, ExoPlayer>()
    private var hasRestoredPosition = false

    inner class PlayerVH(val binding: ItemPlayerBinding) : RecyclerView.ViewHolder(binding.root) {
        // 跟踪当前 holder 绑定的 position，onViewRecycled 时 bindingAdapterPosition 可能返回 NO_POSITION
        var boundPosition: Int = -1
    }

    override fun getItemCount(): Int = episodes.size

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): PlayerVH {
        val binding = ItemPlayerBinding.inflate(
            LayoutInflater.from(parent.context), parent, false
        )
        return PlayerVH(binding)
    }

    override fun onBindViewHolder(holder: PlayerVH, position: Int) {
        holder.boundPosition = position
        val episode = episodes[position]
        val context = holder.itemView.context

        // ===== 绑定文字信息 =====
        holder.binding.tvDramaTitle.text = drama?.title ?: "未知短剧"
        holder.binding.tvEpisodeTitle.text = episode.title ?: "第${episode.episodeNo}集"
        holder.binding.tvDescription.text = drama?.description ?: ""
        holder.binding.tvLikeCount.text = formatCount(drama?.likeCount ?: 0)
        holder.binding.tvCollectCount.text = formatCount(drama?.collectCount ?: 0)

        // ===== 点赞/收藏状态 =====
        holder.binding.btnLike.isSelected = drama?.isLiked == true
        holder.binding.btnBookmark.isSelected = drama?.isCollected == true

        holder.binding.btnLike.setOnClickListener {
            val d = drama ?: return@setOnClickListener
            val newState = !holder.binding.btnLike.isSelected
            holder.binding.btnLike.isSelected = newState
            onLikeToggle(d, newState)
        }
        holder.binding.btnBookmark.setOnClickListener {
            val d = drama ?: return@setOnClickListener
            val newState = !holder.binding.btnBookmark.isSelected
            holder.binding.btnBookmark.isSelected = newState
            onCollectToggle(d, newState)
        }
        holder.binding.btnShare.setOnClickListener {
            val shareText = "${drama?.title} - ${episode.title}\n来看短剧！"
            val intent = Intent(Intent.ACTION_SEND).apply {
                type = "text/plain"
                putExtra(Intent.EXTRA_TEXT, shareText)
            }
            context.startActivity(Intent.createChooser(intent, "分享到"))
        }

        // ===== 付费校验 =====
        val isLocked = episode.isFree == 0 && !episode.isUnlocked
        if (isLocked) {
            holder.binding.lockOverlay.visibility = View.VISIBLE
            holder.binding.progressBuffering.visibility = View.GONE
            holder.binding.tvLockPrice.text = "购买本剧 ¥${drama?.price ?: "0"} 即可解锁全部集数"
            holder.binding.btnUnlockVip.setOnClickListener { onUnlockVip() }
            holder.binding.btnUnlockDiamond.setOnClickListener {
                drama?.let { onUnlockDiamond(it) }
            }
            holder.binding.btnUnlockBuy.setOnClickListener {
                drama?.let { onUnlockDrama(it) }
            }
            players[position]?.pause()
            return
        } else {
            holder.binding.lockOverlay.visibility = View.GONE
        }

        // ===== 加载指示器 =====
        holder.binding.progressBuffering.visibility = View.VISIBLE

        // ===== 创建/复用 ExoPlayer =====
        val isNewPlayer = !players.containsKey(position)
        val player = players.getOrPut(position) {
            ExoPlayer.Builder(context).build().also { p ->
                p.addListener(object : Player.Listener {
                    override fun onPlaybackStateChanged(playbackState: Int) {
                        when (playbackState) {
                            Player.STATE_BUFFERING ->
                                holder.binding.progressBuffering.visibility = View.VISIBLE
                            Player.STATE_READY ->
                                holder.binding.progressBuffering.visibility = View.GONE
                            Player.STATE_ENDED -> {
                                holder.binding.progressBuffering.visibility = View.GONE
                                // 自动播放下一集
                                onEpisodeEnded(position)
                            }
                            Player.STATE_IDLE ->
                                holder.binding.progressBuffering.visibility = View.GONE
                        }
                    }
                })
                p.repeatMode = Player.REPEAT_MODE_OFF
            }
        }

        // 绑定 PlayerView
        holder.binding.playerView.player = player

        // 设置媒体
        val videoUrl = UrlResolver.resolve(episode.videoUrl)
        if (videoUrl != null) {
            player.setMediaItem(MediaItem.fromUri(videoUrl))
            player.prepare()
            // 恢复播放进度（仅初始集数）
            if (isNewPlayer && position == startEpisodeIndex && startPlayPosition > 0 && !hasRestoredPosition) {
                player.seekTo(startPlayPosition)
                hasRestoredPosition = true
            }
            // 当前页面才播放
            player.playWhenReady = (position == currentPos || currentPos == -1)
        }

        // 点击区域：暂停/恢复
        holder.binding.clickArea.setOnClickListener {
            if (player.isPlaying) {
                player.pause()
            } else {
                player.play()
            }
        }
    }

    override fun onViewRecycled(holder: PlayerVH) {
        super.onViewRecycled(holder)
        // 使用 boundPosition 而非 bindingAdapterPosition，
        // 后者在某些场景下可能返回 NO_POSITION 导致 player 泄漏
        val position = holder.boundPosition
        if (position >= 0) {
            players[position]?.let { player ->
                player.pause()
                player.release()
                players.remove(position)
            }
        }
        holder.boundPosition = -1
        holder.binding.playerView.player = null
    }

    override fun onDetachedFromRecyclerView(recyclerView: RecyclerView) {
        super.onDetachedFromRecyclerView(recyclerView)
        releaseAll()
    }

    /**
     * 页面切换：保存旧页面进度，暂停旧页面，播放新页面
     */
    fun onPageChanged(newPosition: Int) {
        if (currentPos == newPosition) return
        // 保存旧页面的播放位置
        if (currentPos >= 0 && currentPos < episodes.size) {
            val oldPlayer = players[currentPos]
            val oldPosition = oldPlayer?.currentPosition ?: 0L
            if (oldPosition > 0) {
                onLeaveEpisode(episodes[currentPos], oldPosition)
            }
        }
        // 暂停旧页面
        players[currentPos]?.pause()
        currentPos = newPosition
        // 播放新页面
        players[newPosition]?.let { player ->
            player.playWhenReady = true
            player.play()
        }
    }

    /**
     * 获取当前播放位置（毫秒）
     */
    fun getCurrentPlayerPosition(): Long {
        return players[currentPos]?.currentPosition ?: 0L
    }

    /**
     * 获取当前集数信息
     */
    fun getCurrentEpisode(): Episode? {
        return if (currentPos >= 0 && currentPos < episodes.size) episodes[currentPos] else null
    }

    /**
     * 释放所有 ExoPlayer（Activity 销毁时调用）
     */
    fun releaseAll() {
        players.values.forEach { it.release() }
        players.clear()
    }
}
