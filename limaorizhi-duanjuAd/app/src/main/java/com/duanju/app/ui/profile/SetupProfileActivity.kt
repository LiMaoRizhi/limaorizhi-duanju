package com.duanju.app.ui.profile

import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.widget.Toast
import androidx.activity.OnBackPressedCallback
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import com.duanju.app.MainActivity
import com.duanju.app.R
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.ActivitySetupProfileBinding
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch

/**
 * 注册后完善资料引导页
 *
 * 主流模式（X/抖音/Instagram）：
 * - 注册成功后弹出此页面，引导用户设置头像和昵称
 * - 可点击"跳过"直接进入主页，使用系统自动生成的安全默认昵称
 * - 头像可即时上传，昵称点击"完成"后保存
 */
class SetupProfileActivity : AppCompatActivity() {

    private lateinit var binding: ActivitySetupProfileBinding
    private var isAvatarUploading = false

    /** 图库选图回调 */
    private val pickImage = registerForActivityResult(
        ActivityResultContracts.GetContent()
    ) { uri: Uri? ->
        if (uri != null) {
            uploadAvatarFromUri(uri)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        WindowCompat.setDecorFitsSystemWindows(window, false)

        binding = ActivitySetupProfileBinding.inflate(layoutInflater)
        setContentView(binding.root)

        setupInsets()
        setupListeners()
        bindUserInfo()

        // 拦截返回键，禁止返回注册页，直接进入主页
        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() {
                goToMain()
            }
        })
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
        binding.avatarContainer.setOnClickListener {
            if (!isAvatarUploading) {
                pickImage.launch("image/*")
            }
        }

        binding.btnSkip.setOnClickListener {
            goToMain()
        }

        binding.btnComplete.setOnClickListener {
            saveProfile()
        }
    }

    private fun bindUserInfo() {
        val user = UserManager.getCurrentUser()
        if (user != null) {
            // 预填入系统自动生成的安全默认昵称
            binding.etNickname.setText(user.nickname)
            ProfileUtils.loadAvatar(binding.ivAvatar, user.avatarUrl)
        }
    }

    /**
     * 从 Uri 拷贝到临时文件后上传
     */
    private fun uploadAvatarFromUri(uri: Uri) {
        isAvatarUploading = true
        Toast.makeText(this, R.string.avatar_uploading, Toast.LENGTH_SHORT).show()

        lifecycleScope.launch {
            try {
                val tempFile = ProfileUtils.uriToTempFile(this@SetupProfileActivity, uri)
                if (tempFile == null) {
                    Toast.makeText(this@SetupProfileActivity, R.string.avatar_upload_failed, Toast.LENGTH_SHORT).show()
                    return@launch
                }

                val result = UserManager.uploadAvatar(tempFile)
                result.fold(
                    onSuccess = { user ->
                        ProfileUtils.loadAvatar(binding.ivAvatar, user.avatarUrl)
                        Toast.makeText(this@SetupProfileActivity, R.string.avatar_upload_success, Toast.LENGTH_SHORT).show()
                    },
                    onFailure = { e ->
                        Toast.makeText(this@SetupProfileActivity, e.message ?: getString(R.string.avatar_upload_failed), Toast.LENGTH_SHORT).show()
                    }
                )
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Toast.makeText(this@SetupProfileActivity, R.string.avatar_upload_failed, Toast.LENGTH_SHORT).show()
            } finally {
                isAvatarUploading = false
            }
        }
    }

    private fun saveProfile() {
        val nickname = binding.etNickname.text?.toString().orEmpty().trim()

        binding.tilNickname.error = null

        if (nickname.isEmpty()) {
            binding.tilNickname.error = getString(R.string.err_nickname_empty)
            return
        }
        if (nickname.length > 20) {
            binding.tilNickname.error = getString(R.string.err_nickname_too_long)
            return
        }

        val currentUser = UserManager.getCurrentUser()
        // 昵称未改动，直接进入主页
        if (currentUser != null && currentUser.nickname == nickname) {
            goToMain()
            return
        }

        binding.btnComplete.isEnabled = false
        binding.btnComplete.text = getString(R.string.loading)
        binding.btnSkip.isEnabled = false

        lifecycleScope.launch {
            try {
                val result = UserManager.updateProfile(nickname)
                binding.btnComplete.isEnabled = true
                binding.btnComplete.text = getString(R.string.btn_complete)
                binding.btnSkip.isEnabled = true

                result.fold(
                    onSuccess = {
                        Toast.makeText(this@SetupProfileActivity, R.string.profile_saved, Toast.LENGTH_SHORT).show()
                        goToMain()
                    },
                    onFailure = { e ->
                        binding.tilNickname.error = e.message ?: "保存失败"
                    }
                )
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                binding.btnComplete.isEnabled = true
                binding.btnComplete.text = getString(R.string.btn_complete)
                binding.btnSkip.isEnabled = true
                Toast.makeText(this@SetupProfileActivity, "保存失败", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun goToMain() {
        val intent = Intent(this, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK
        }
        startActivity(intent)
        finish()
    }
}
