package com.duanju.app.ui.home

import android.animation.AnimatorSet
import android.animation.ObjectAnimator
import android.animation.ValueAnimator
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.animation.AccelerateDecelerateInterpolator
import android.widget.TextView
import androidx.core.content.ContextCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.doOnLayout
import androidx.fragment.app.Fragment
import androidx.viewpager2.widget.ViewPager2
import com.duanju.app.R
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.FragmentHomeBinding
import com.duanju.app.ui.components.GlassView
import com.duanju.app.ui.profile.ProfileActivity
import com.duanju.app.ui.profile.ProfileUtils

/**
 * 首页 Fragment — X 推特风格
 *
 * ViewPager 仅承载两个内容 Tab：
 * - 页面0: 推荐（默认页）
 * - 页面1: 关注
 *
 * "我的"是独立 Activity，点击顶部头像进入，与首页内容彻底分离。
 */
class HomeFragment : Fragment() {

    private var _binding: FragmentHomeBinding? = null
    private val binding get() = _binding!!

    private var currentTab = 0  // 默认推荐页 (0=推荐, 1=关注)

    private val pageChangeCallback = object : ViewPager2.OnPageChangeCallback() {
        override fun onPageSelected(position: Int) {
            currentTab = position
            // 在 onDestroyView 之后回调可能仍触发，统一用 _binding 守卫避免 NPE
            val b = _binding ?: return
            updateTabStyle()
            animateIndicator(position)
            b.topBlurView.animate()
                .translationY(0f)
                .alpha(1f)
                .setDuration(200)
                .start()
        }
    }

    override fun onCreateView(
        inflater: LayoutInflater,
        container: ViewGroup?,
        savedInstanceState: Bundle?
    ): View {
        _binding = FragmentHomeBinding.inflate(inflater, container, false)
        return binding.root
    }

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)
        // 旋转后恢复 currentTab，避免每次都回到推荐页
        currentTab = savedInstanceState?.getInt(STATE_CURRENT_TAB, 0) ?: 0
        setupBlur()
        setupViewPager()
        setupTabs()
        setupWindowInsets()
        loadAvatar()

        binding.root.doOnLayout {
            updateTabStyle()
            animateIndicator(currentTab)
        }
    }

    override fun onResume() {
        super.onResume()
        // 从 ProfileActivity/EditProfileActivity 返回后刷新头像
        loadAvatar()
    }

    /** 加载当前用户头像到顶栏 */
    private fun loadAvatar() {
        val user = UserManager.getCurrentUser() ?: return
        ProfileUtils.loadAvatar(binding.ivAvatar, user.avatarUrl)
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        outState.putInt(STATE_CURRENT_TAB, currentTab)
    }

    fun onFeedScrolled(dy: Int, atTop: Boolean) {
        val bar = _binding?.topBlurView ?: return
        val h = bar.height.toFloat()
        if (h == 0f) return

        if (atTop) {
            bar.translationY = 0f
            bar.alpha = 1f
            return
        }

        val current = bar.translationY
        val target = (current - dy).coerceIn(-h, 0f)
        bar.translationY = target
        bar.alpha = 1f + target / h
    }

    private fun setupBlur() {
        val decorView = requireActivity().window.decorView
        GlassView.applyXStyle(binding.topBlurView, requireContext(), decorView)
    }

    private fun setupWindowInsets() {
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val statusBarHeight = insets.getInsets(WindowInsetsCompat.Type.statusBars()).top
            binding.topBlurView.setPadding(0, statusBarHeight, 0, 0)
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
    }

    private fun setupViewPager() {
        val adapter = HomePagerAdapter(this)
        binding.viewPager.adapter = adapter
        // 恢复到上次的位置（默认 0=推荐）
        binding.viewPager.currentItem = currentTab

        binding.viewPager.registerOnPageChangeCallback(pageChangeCallback)
    }

    private fun setupTabs() {
        binding.tabRecommend.setOnClickListener {
            binding.viewPager.currentItem = 0
        }
        binding.tabFollowing.setOnClickListener {
            binding.viewPager.currentItem = 1
        }
        // 头像点击 → 进入独立的"我的"页面，不再切 ViewPager
        binding.ivAvatar.setOnClickListener {
            startActivity(Intent(requireContext(), ProfileActivity::class.java))
        }
    }

    /**
     * 更新 Tab 文字样式
     * ViewPager position: 0=推荐, 1=关注
     */
    private fun updateTabStyle() {
        val b = _binding ?: return
        val selected = ContextCompat.getColor(requireContext(), R.color.tab_selected)
        val unselected = ContextCompat.getColor(requireContext(), R.color.tab_unselected)

        val isRecommendSel = currentTab == 0
        val isFollowingSel = currentTab == 1

        setTabStyle(b.tabRecommend, isRecommendSel, if (isRecommendSel) selected else unselected)
        setTabStyle(b.tabFollowing, isFollowingSel, if (isFollowingSel) selected else unselected)
    }

    private fun setTabStyle(tv: TextView, selected: Boolean, color: Int) {
        val fromColor = tv.currentTextColor
        ValueAnimator.ofArgb(fromColor, color).apply {
            duration = 200
            addUpdateListener { animator ->
                tv.setTextColor(animator.animatedValue as Int)
            }
            start()
        }
        tv.setTypeface(tv.typeface, if (selected) android.graphics.Typeface.BOLD else android.graphics.Typeface.NORMAL)
    }

    /**
     * 蓝色下划线指示器动画
     * position 0 (推荐) → 指示器在"推荐"下方
     * position 1 (关注) → 指示器在"关注"下方
     */
    private fun animateIndicator(position: Int) {
        val b = _binding ?: return
        val indicator = b.tabIndicator
        indicator.animate().alpha(1f).setDuration(150).start()

        val tabContainer = b.tabContainer
        val targetTab = if (position == 0) b.tabRecommend else b.tabFollowing

        val textWidth = targetTab.paint.measureText(targetTab.text.toString())
        val paddingPx = (12 * resources.displayMetrics.density)
        val targetWidth = (textWidth + paddingPx).toInt().coerceAtLeast(1)

        val containerX = tabContainer.x
        val currentWidth = indicator.width
        val targetX = containerX + targetTab.x + (targetTab.width - targetWidth) / 2

        val widthAnim = ValueAnimator.ofInt(currentWidth, targetWidth).apply {
            duration = 250
            addUpdateListener { anim ->
                val params = indicator.layoutParams
                params.width = anim.animatedValue as Int
                indicator.layoutParams = params
            }
        }

        val posAnim = ObjectAnimator.ofFloat(indicator, "translationX", targetX).apply {
            duration = 250
        }

        val interpolator = AccelerateDecelerateInterpolator()
        widthAnim.interpolator = interpolator
        posAnim.interpolator = interpolator

        AnimatorSet().apply {
            playTogether(widthAnim, posAnim)
            start()
        }
    }

    override fun onDestroyView() {
        super.onDestroyView()
        // 显式注销回调，避免 ViewPager2 在 view 销毁后仍触发导致 NPE
        _binding?.viewPager?.unregisterOnPageChangeCallback(pageChangeCallback)
        _binding = null
    }

    companion object {
        private const val STATE_CURRENT_TAB = "current_tab"
    }
}
