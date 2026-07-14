package com.duanju.app.ui.profile

import android.app.Activity
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.widget.Toast
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import com.duanju.app.R
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.ActivityEditProfileBinding
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch

/**
 * 编辑资料页 — 修改头像和昵称
 *
 * 主流交互模式：
 * - 点击头像从相册选图，上传后即时更新
 * - 修改昵称后点击"保存"提交
 *
 * 由 ProfileActivity 的用户头部区域点击进入。
 */
class EditProfileActivity : AppCompatActivity() {

    private lateinit var binding: ActivityEditProfileBinding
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

        binding = ActivityEditProfileBinding.inflate(layoutInflater)
        setContentView(binding.root)

        setupInsets()
        setupListeners()
        bindUserInfo()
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

        binding.avatarContainer.setOnClickListener {
            if (!isAvatarUploading) {
                pickImage.launch("image/*")
            }
        }

        binding.btnSave.setOnClickListener {
            saveProfile()
        }
    }

    private fun bindUserInfo() {
        val user = UserManager.getCurrentUser()
        if (user != null) {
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
                val tempFile = ProfileUtils.uriToTempFile(this@EditProfileActivity, uri)
                if (tempFile == null) {
                    Toast.makeText(this@EditProfileActivity, R.string.avatar_upload_failed, Toast.LENGTH_SHORT).show()
                    return@launch
                }

                val result = UserManager.uploadAvatar(tempFile)
                result.fold(
                    onSuccess = { user ->
                        ProfileUtils.loadAvatar(binding.ivAvatar, user.avatarUrl)
                        Toast.makeText(this@EditProfileActivity, R.string.avatar_upload_success, Toast.LENGTH_SHORT).show()
                    },
                    onFailure = { e ->
                        Toast.makeText(this@EditProfileActivity, e.message ?: getString(R.string.avatar_upload_failed), Toast.LENGTH_SHORT).show()
                    }
                )
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Toast.makeText(this@EditProfileActivity, R.string.avatar_upload_failed, Toast.LENGTH_SHORT).show()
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

        // 如果昵称未改动，直接返回
        val currentUser = UserManager.getCurrentUser()
        if (currentUser != null && currentUser.nickname == nickname) {
            finish()
            return
        }

        binding.btnSave.isEnabled = false
        binding.btnSave.text = getString(R.string.loading)

        lifecycleScope.launch {
            try {
                val result = UserManager.updateProfile(nickname)
                binding.btnSave.isEnabled = true
                binding.btnSave.text = getString(R.string.btn_save_profile)

                result.fold(
                    onSuccess = {
                        Toast.makeText(this@EditProfileActivity, R.string.profile_saved, Toast.LENGTH_SHORT).show()
                        setResult(Activity.RESULT_OK)
                        finish()
                    },
                    onFailure = { e ->
                        binding.tilNickname.error = e.message ?: "保存失败"
                    }
                )
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                binding.btnSave.isEnabled = true
                binding.btnSave.text = getString(R.string.btn_save_profile)
                Toast.makeText(this@EditProfileActivity, "保存失败", Toast.LENGTH_SHORT).show()
            }
        }
    }
}
