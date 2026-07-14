package com.duanju.app.ui.profile

import android.content.Intent
import android.os.Bundle
import android.view.View
import android.widget.Toast
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AlertDialog
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import coil.annotation.ExperimentalCoilApi
import coil.imageLoader
import coil.load
import coil.transform.CircleCropTransformation
import com.duanju.app.R
import com.duanju.app.auth.AppSettings
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.ActivityProfileBinding
import com.duanju.app.network.RetrofitClient
import com.duanju.app.network.UrlResolver
import com.duanju.app.ui.login.LoginActivity
import com.duanju.app.ui.payment.VipActivity
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch

/**
 * "我的"页面 — 独立 Activity
 *
 * 与首页推荐/关注完全分离，点击首页头像进入。
 * 内容：用户头部 + 内容/外观/通用 设置区 + 退出登录。
 */
class ProfileActivity : AppCompatActivity() {

    private lateinit var binding: ActivityProfileBinding

    /** 编辑资料返回后刷新用户信息 */
    private val editProfileLauncher = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult()
    ) { result ->
        if (result.resultCode == RESULT_OK) {
            bindUserInfo()
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        WindowCompat.setDecorFitsSystemWindows(window, false)

        binding = ActivityProfileBinding.inflate(layoutInflater)
        setContentView(binding.root)

        setupInsets()
        setupListeners()
        bindUserInfo()
        bindVipStatus()
        bindDiamonds()
        bindDarkModeSwitch()
    }

    override fun onResume() {
        super.onResume()
        // 先用本地缓存快速渲染，再异步从服务器刷新
        bindUserInfo()
        bindVipStatus()
        bindDiamonds()
        refreshUserInfoFromServer()
    }

    private fun refreshUserInfoFromServer() {
        val token = UserManager.getToken() ?: return

        lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.getUserInfo()
                if (resp.code == 200 && resp.data != null) {
                    UserManager.updateUser(resp.data)
                    bindUserInfo()
                    bindVipStatus()
                    bindDiamonds()
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                // 静默失败，保持本地缓存显示
            }
        }
    }

    /**
     * 绑定 VIP 状态：VIP 用户显示到期时间，非 VIP 用户显示开通提示
     */
    private fun bindVipStatus() {
        val user = UserManager.getCurrentUser()
        if (user != null && user.isVip) {
            binding.tvVipTitle.text = "您是VIP会员"
            val expire = user.vipExpireTime
            if (!expire.isNullOrEmpty()) {
                // 截取日期部分显示
                val datePart = expire.substringBefore("T")
                binding.tvVipExpire.text = "到期时间：$datePart"
                binding.tvVipExpire.visibility = View.VISIBLE
            } else {
                binding.tvVipExpire.visibility = View.GONE
            }
        } else {
            binding.tvVipTitle.text = "开通会员，畅享全部短剧"
            binding.tvVipExpire.visibility = View.GONE
        }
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

    private fun setupListeners() {
        binding.btnBack.setOnClickListener {
            finish()
        }

        binding.userHeader.setOnClickListener {
            editProfileLauncher.launch(Intent(this, EditProfileActivity::class.java))
        }

        binding.rowWatchHistory.setOnClickListener {
            startActivity(Intent(this, DramaListActivity::class.java).apply {
                putExtra(DramaListActivity.EXTRA_TYPE, DramaListActivity.TYPE_HISTORY)
            })
        }
        binding.rowFavorites.setOnClickListener {
            startActivity(Intent(this, DramaListActivity::class.java).apply {
                putExtra(DramaListActivity.EXTRA_TYPE, DramaListActivity.TYPE_FAVORITES)
            })
        }
        binding.rowClearCache.setOnClickListener {
            clearCache()
        }
        binding.rowAbout.setOnClickListener {
            showAboutDialog()
        }
        binding.rowAppeal.setOnClickListener {
            startActivity(Intent(this, AppealActivity::class.java))
        }
        binding.btnLogout.setOnClickListener {
            performLogout()
        }
        binding.vipBanner.setOnClickListener {
            startActivity(Intent(this, VipActivity::class.java))
        }
        binding.diamondBanner.setOnClickListener {
            startActivity(Intent(this, DiamondHistoryActivity::class.java))
        }
    }

    /**
     * 绑定钻石余额
     */
    private fun bindDiamonds() {
        val user = UserManager.getCurrentUser()
        val diamonds = user?.diamonds ?: 0
        binding.tvDiamondCount.text = "$diamonds 钻石"
    }

    private fun bindUserInfo() {
        val user = UserManager.getCurrentUser()
        if (user != null) {
            binding.tvNickname.text = user.nickname.ifEmpty { "短剧用户" }
            binding.tvEmail.text = user.email
            // 使用 Coil 加载头像，无头像时显示默认图标
            val avatarUrl = UrlResolver.resolve(user.avatarUrl)
            if (!avatarUrl.isNullOrEmpty()) {
                binding.ivAvatar.load(avatarUrl) {
                    crossfade(true)
                    transformations(CircleCropTransformation())
                }
            } else {
                binding.ivAvatar.load(R.drawable.ic_profile) {
                    transformations(CircleCropTransformation())
                }
            }
        } else {
            binding.tvNickname.text = "未登录"
            binding.tvEmail.text = ""
            binding.ivAvatar.load(R.drawable.ic_profile) {
                transformations(CircleCropTransformation())
            }
        }
    }

    private fun bindDarkModeSwitch() {
        binding.switchDarkMode.isChecked = AppSettings.isDarkMode()
        binding.switchDarkMode.setOnCheckedChangeListener { _, checked ->
            AppSettings.setDarkMode(checked)
        }
    }

    @OptIn(ExperimentalCoilApi::class)
    private fun clearCache() {
        val loader = this.imageLoader
        loader.memoryCache?.clear()
        loader.diskCache?.clear()
        Toast.makeText(this, R.string.cache_cleared, Toast.LENGTH_SHORT).show()
    }

    private fun showAboutDialog() {
        AlertDialog.Builder(this)
            .setTitle(R.string.setting_about)
            .setMessage(getString(R.string.about_content))
            .setPositiveButton(android.R.string.ok, null)
            .show()
    }

    private fun performLogout() {
        UserManager.logout()
        val intent = Intent(this, LoginActivity::class.java)
        intent.flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK
        startActivity(intent)
        finish()
    }
}
