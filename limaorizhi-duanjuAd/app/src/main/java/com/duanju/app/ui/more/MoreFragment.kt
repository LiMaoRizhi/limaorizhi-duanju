package com.duanju.app.ui.more

import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.Toast
import androidx.appcompat.app.AlertDialog
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.fragment.app.Fragment
import androidx.lifecycle.lifecycleScope
import com.duanju.app.R
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.FragmentMoreBinding
import com.duanju.app.network.CheckInStatus
import com.duanju.app.network.DiamondBalance
import com.duanju.app.network.RetrofitClient
import com.duanju.app.ui.components.GlassView
import com.duanju.app.ui.profile.DramaListActivity
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch

/**
 * 更多页 Fragment — 功能入口中心
 *
 * 布局: 功能网格(打卡签到/点赞/收藏/历史/会员/付费解锁)
 * 个人中心/设置/退出等功能保留在 ProfileActivity（首页头像进入）
 */
class MoreFragment : Fragment() {

    private var _binding: FragmentMoreBinding? = null
    private val binding get() = _binding!!

    override fun onCreateView(
        inflater: LayoutInflater,
        container: ViewGroup?,
        savedInstanceState: Bundle?
    ): View {
        _binding = FragmentMoreBinding.inflate(inflater, container, false)
        return binding.root
    }

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)
        setupBlur()
        setupWindowInsets()
        setupClickListeners()
    }

    override fun onResume() {
        super.onResume()
        refreshUserInfoFromServer()
        loadCheckInStatus()
    }

    private var checkInStatus: CheckInStatus? = null
    private var diamondBalance: Int = 0

    private fun setupBlur() {
        val decorView = requireActivity().window.decorView
        GlassView.applyXStyle(binding.topBlurView, requireContext(), decorView)
    }

    private fun setupWindowInsets() {
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val statusBarHeight = insets.getInsets(WindowInsetsCompat.Type.statusBars()).top
            // 毛玻璃层顶部延伸到状态栏区域
            binding.topBlurView.setPadding(0, statusBarHeight, 0, 0)
            // 功能网格顶部留出状态栏高度 + 毛玻璃高度(48dp) + 间距(20dp)
            val density = resources.displayMetrics.density
            binding.firstGridRow.setPadding(
                binding.firstGridRow.paddingLeft,
                (68 * density).toInt() + statusBarHeight,
                binding.firstGridRow.paddingRight,
                binding.firstGridRow.paddingBottom
            )
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
    }

    private fun setupClickListeners() {
        // 打卡签到
        binding.btnCheckIn.setOnClickListener {
            doCheckIn()
        }

        // 我的点赞
        binding.btnLikes.setOnClickListener {
            startActivity(Intent(requireContext(), DramaListActivity::class.java).apply {
                putExtra(DramaListActivity.EXTRA_TYPE, DramaListActivity.TYPE_LIKES)
            })
        }

        // 我的收藏
        binding.btnFavorites.setOnClickListener {
            startActivity(Intent(requireContext(), DramaListActivity::class.java).apply {
                putExtra(DramaListActivity.EXTRA_TYPE, DramaListActivity.TYPE_FAVORITES)
            })
        }

        // 观看历史
        binding.btnHistory.setOnClickListener {
            startActivity(Intent(requireContext(), DramaListActivity::class.java).apply {
                putExtra(DramaListActivity.EXTRA_TYPE, DramaListActivity.TYPE_HISTORY)
            })
        }

        // 会员中心
        binding.btnVip.setOnClickListener {
            startActivity(Intent(requireContext(), com.duanju.app.ui.payment.VipActivity::class.java))
        }

        // 付费解锁
        binding.btnPaidUnlock.setOnClickListener {
            startActivity(Intent(requireContext(), DramaListActivity::class.java).apply {
                putExtra(DramaListActivity.EXTRA_TYPE, DramaListActivity.TYPE_PAID)
            })
        }
    }

    /**
     * 查询签到状态，更新按钮显示
     */
    private fun loadCheckInStatus() {
        val token = UserManager.getToken()
        if (token == null) return

        viewLifecycleOwner.lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.getCheckInStatus()
                if (resp.code == 200 && resp.data != null) {
                    checkInStatus = resp.data
                    diamondBalance = resp.data.diamonds
                    val tvCheckIn = binding.btnCheckIn.findViewById<android.widget.TextView>(
                        R.id.tvCheckInLabel
                    )
                    val tvDiamonds = binding.btnCheckIn.findViewById<android.widget.TextView>(
                        R.id.tvCheckInDiamonds
                    )
                    // 已签到时更新文字提示
                    if (resp.data.checkedToday) {
                        tvCheckIn?.text = "已签到"
                    } else {
                        tvCheckIn?.text = "打卡签到"
                    }
                    // 显示钻石余额
                    tvDiamonds?.text = "${resp.data.diamonds}"
                    tvDiamonds?.visibility = View.VISIBLE
                }
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
                // 静默失败
            }
        }
    }

    /**
     * 打卡签到：调用后端签到接口，弹出对话框展示结果
     */
    private fun doCheckIn() {
        val token = UserManager.getToken()
        if (token == null) {
            Toast.makeText(requireContext(), "请先登录", Toast.LENGTH_SHORT).show()
            return
        }

        // 已签到则直接展示状态
        if (checkInStatus?.checkedToday == true) {
            showCheckInResultDialog(
                alreadyChecked = true,
                continuous = checkInStatus!!.continuous,
                totalDays = checkInStatus!!.totalDays,
                diamonds = 0
            )
            return
        }

        viewLifecycleOwner.lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.checkIn()
                if (resp.code == 200 && resp.data != null) {
                    val d = resp.data
                    showCheckInResultDialog(
                        alreadyChecked = false,
                        continuous = d.continuous,
                        totalDays = d.totalDays,
                        diamonds = d.diamonds
                    )
                    // 刷新状态
                    loadCheckInStatus()
                } else {
                    Toast.makeText(
                        requireContext(),
                        resp.message.ifEmpty { "签到失败" },
                        Toast.LENGTH_SHORT
                    ).show()
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Toast.makeText(
                    requireContext(),
                    "网络异常，请稍后重试",
                    Toast.LENGTH_SHORT
                ).show()
            }
        }
    }

    /**
     * 签到结果对话框
     */
    private fun showCheckInResultDialog(
        alreadyChecked: Boolean,
        continuous: Int,
        totalDays: Int,
        diamonds: Int = 0
    ) {
        val title = if (alreadyChecked) "今日已签到" else "签到成功"
        val message = buildString {
            if (!alreadyChecked && diamonds > 0) {
                append("获得 $diamonds 钻石！\n\n")
            }
            append("连续签到：${continuous}天\n")
            append("累计签到：${totalDays}天")
            if (continuous >= 7) {
                append("\n\n连续签到满7天，继续保持！")
            }
        }
        AlertDialog.Builder(requireContext())
            .setTitle(title)
            .setMessage(message)
            .setPositiveButton("好的", null)
            .show()
    }

    private fun refreshUserInfoFromServer() {
        val token = UserManager.getToken() ?: return
        viewLifecycleOwner.lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.getUserInfo()
                if (resp.code == 200 && resp.data != null) {
                    UserManager.updateUser(resp.data)
                }
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
            }
        }
    }

    override fun onDestroyView() {
        super.onDestroyView()
        _binding = null
    }
}
