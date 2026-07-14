package com.duanju.app

import android.content.Intent
import android.os.Bundle
import androidx.appcompat.app.AppCompatActivity
import androidx.core.graphics.Insets
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.fragment.app.Fragment
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.ActivityMainBinding
import com.duanju.app.ui.category.CategoryFragment
import com.duanju.app.ui.BottomNavScrollCallback
import com.duanju.app.ui.components.GlassView
import com.duanju.app.ui.more.MoreFragment
import com.duanju.app.ui.home.HomeFragment
import com.duanju.app.ui.login.LoginActivity

class MainActivity : AppCompatActivity(), BottomNavScrollCallback {

    private lateinit var binding: ActivityMainBinding
    private val fragmentCache = mutableMapOf<Int, Fragment>()

    // 底部导航栏隐藏状态（仅标记，实际位置由 translationY 决定）
    private var isBottomNavHidden = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        // 登录闸门：未登录直接跳登录页
        if (!UserManager.isLoggedIn()) {
            startActivity(Intent(this, LoginActivity::class.java))
            finish()
            return
        }

        // 开启 edge-to-edge：让内容延伸到状态栏和导航栏后方
        // 这是毛玻璃能覆盖状态栏区域的前提
        WindowCompat.setDecorFitsSystemWindows(window, false)

        binding = ActivityMainBinding.inflate(layoutInflater)
        setContentView(binding.root)

        setupBottomNav()
        setupBlur()
        // 初始状态下导航栏可见
        showBottomNav()

        // 旋转恢复：优先从 FragmentManager 找回已缓存的 Fragment
        if (savedInstanceState == null) {
            switchFragment(HomeFragment(), R.id.nav_home)
        } else {
            // 旋转后 fragmentCache 丢失，从 FragmentManager 恢复
            supportFragmentManager.fragments.forEach { frag ->
                val tag = frag.tag ?: return@forEach
                val tagId = tag.toIntOrNull() ?: return@forEach
                fragmentCache[tagId] = frag
            }
            // 如果没有恢复到任何 Fragment，加载默认首页
            if (fragmentCache.isEmpty()) {
                switchFragment(HomeFragment(), R.id.nav_home)
            } else {
                // 选中当前显示的 Tab
                val currentTagId = savedInstanceState.getInt("current_tab", R.id.nav_home)
                binding.bottomNavigationView.selectedItemId = currentTagId
            }
        }
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        // 记录当前选中的 Tab，旋转后恢复
        val currentId = binding.bottomNavigationView.selectedItemId
        outState.putInt("current_tab", currentId)
    }

    private fun setupBottomNav() {
        binding.bottomNavigationView.setOnItemSelectedListener { item ->
            when (item.itemId) {
                R.id.nav_home -> {
                    switchFragment(HomeFragment(), R.id.nav_home)
                    true
                }
                R.id.nav_category -> {
                    switchFragment(CategoryFragment(), R.id.nav_category)
                    true
                }
                R.id.nav_more -> {
                    switchFragment(MoreFragment(), R.id.nav_more)
                    true
                }
                else -> false
            }
        }
    }

    private fun setupBlur() {
        // 底部导航栏毛玻璃
        val decorView = window.decorView
        GlassView.applyXStyle(binding.bottomBlurView, this, decorView)

        // 处理系统栏 inset：底部导航栏 padding 避免被系统导航栏遮挡。
        // 消费掉 navigationBars inset，防止 Material3 BottomNavigationView 再次添加
        // 相同的 bottom padding 导致内容区被压缩（图标与文字重叠）。
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val navBarHeight = insets.getInsets(WindowInsetsCompat.Type.navigationBars()).bottom
            binding.bottomBlurView.setPadding(0, 0, 0, navBarHeight)
            WindowInsetsCompat.Builder(insets)
                .setInsets(WindowInsetsCompat.Type.navigationBars(), Insets.NONE)
                .build()
        }
        ViewCompat.requestApplyInsets(binding.root)
    }

    // ======================== 底部导航栏皮筋式滑动隐藏/显示 ========================

    /**
     * 皮筋式跟随：导航栏直接按滚动增量移动，无阈值等待。
     * 与顶部栏 HomeFragment.onFeedScrolled() 保持一致的交互手感。
     *
     * dy > 0（内容上移/上滑）→ 导航栏下移隐藏
     * dy < 0（内容下移/下滑）→ 导航栏上移显示
     * atTop → 直接归位
     */
    override fun onContentScrolled(dy: Int, atTop: Boolean) {
        val bar = binding.bottomBlurView
        val h = bar.height.toFloat()
        if (h == 0f) return

        if (atTop) {
            // 到顶部时直接归位（与顶部栏一致）
            bar.animate().cancel()
            bar.translationY = 0f
            isBottomNavHidden = false
            return
        }

        // 取消可能正在进行的动画，直接跟随手指
        bar.animate().cancel()
        val current = bar.translationY
        val target = (current + dy).coerceIn(0f, h)
        bar.translationY = target
        isBottomNavHidden = target >= h
    }

    /** 显式显示导航栏（Fragment 切换时调用，带动画） */
    private fun showBottomNav() {
        binding.bottomBlurView.animate().cancel()
        isBottomNavHidden = false
        binding.bottomBlurView.animate()
            .translationY(0f)
            .setDuration(280)
            .start()
    }

    // ======================== Fragment 切换 ========================

    private fun switchFragment(fragment: Fragment, tagId: Int) {
        val fm = supportFragmentManager
        val tx = fm.beginTransaction()

        // Fragment 切换淡入淡出动画
        tx.setCustomAnimations(R.anim.fade_in, R.anim.fade_out)

        // 隐藏当前所有缓存的 Fragment
        fragmentCache.values.forEach { tx.hide(it) }

        // 切换 Fragment 时重置底部导航栏状态为显示
        showBottomNav()

        val cached = fragmentCache[tagId]
        if (cached != null) {
            // 复用已缓存的 Fragment，保持状态
            tx.show(cached)
        } else {
            // 首次创建，添加到容器并缓存
            tx.add(R.id.fragmentContainer, fragment, tagId.toString())
            fragmentCache[tagId] = fragment
        }
        tx.commit()
    }
}
