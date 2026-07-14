package com.duanju.app.ui.login

import android.content.Intent
import android.os.Bundle
import android.os.CountDownTimer
import android.util.Patterns
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import androidx.lifecycle.lifecycleScope
import com.duanju.app.ui.profile.SetupProfileActivity
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.ActivityRegisterBinding
import kotlinx.coroutines.launch

class RegisterActivity : AppCompatActivity() {

    private lateinit var binding: ActivityRegisterBinding
    private var countDownTimer: CountDownTimer? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        binding = ActivityRegisterBinding.inflate(layoutInflater)
        setContentView(binding.root)
        setupListeners()
    }

    private fun setupListeners() {
        binding.btnBack.setOnClickListener {
            finish()
        }

        binding.btnSendCode.setOnClickListener {
            sendCode()
        }

        binding.btnRegister.setOnClickListener {
            performRegister()
        }

        binding.tvBackToLogin.setOnClickListener {
            finish()
        }
    }

    private fun sendCode() {
        val email = binding.etEmail.text?.toString().orEmpty().trim()

        binding.tilEmail.error = null

        if (!Patterns.EMAIL_ADDRESS.matcher(email).matches()) {
            binding.tilEmail.error = "邮箱格式不正确"
            return
        }

        binding.btnSendCode.isEnabled = false

        lifecycleScope.launch {
            val result = UserManager.sendCode(email, "register")
            result.fold(
                onSuccess = { msg ->
                    Toast.makeText(this@RegisterActivity, msg, Toast.LENGTH_SHORT).show()
                    startCodeCountdown()
                },
                onFailure = { e ->
                    binding.btnSendCode.isEnabled = true
                    Toast.makeText(this@RegisterActivity, e.message ?: "发送失败", Toast.LENGTH_SHORT).show()
                }
            )
        }
    }

    private fun performRegister() {
        val email = binding.etEmail.text?.toString().orEmpty().trim()
        val password = binding.etPassword.text?.toString().orEmpty().trim()
        val confirmPassword = binding.etConfirmPassword.text?.toString().orEmpty().trim()
        val code = binding.etCode.text?.toString().orEmpty().trim()

        // 清除旧错误
        binding.tilEmail.error = null
        binding.tilPassword.error = null
        binding.tilConfirmPassword.error = null
        binding.tilCode.error = null

        // 校验
        if (!Patterns.EMAIL_ADDRESS.matcher(email).matches()) {
            binding.tilEmail.error = "邮箱格式不正确"
            return
        }
        if (code.length != 6) {
            binding.tilCode.error = "请输入6位验证码"
            return
        }
        if (password.length < 8) {
            binding.tilPassword.error = "密码至少 8 位，且需包含字母和数字"
            return
        }
        if (password != confirmPassword) {
            binding.tilConfirmPassword.error = getString(com.duanju.app.R.string.err_password_mismatch)
            return
        }

        binding.btnRegister.isEnabled = false
        binding.btnRegister.text = "注册中..."

        lifecycleScope.launch {
            val result = UserManager.register(email, password, code)
            binding.btnRegister.isEnabled = true
            binding.btnRegister.text = getString(com.duanju.app.R.string.btn_do_register)

            result.fold(
                onSuccess = {
                    Toast.makeText(
                        this@RegisterActivity,
                        getString(com.duanju.app.R.string.register_success),
                        Toast.LENGTH_SHORT
                    ).show()
                    goToMain()
                },
                onFailure = { e ->
                    binding.tilCode.error = e.message ?: "注册失败"
                }
            )
        }
    }

    private fun startCodeCountdown() {
        countDownTimer?.cancel()
        countDownTimer = CountdownHelper.start(binding.btnSendCode, this)
    }

    override fun onDestroy() {
        super.onDestroy()
        countDownTimer?.cancel()
    }

    private fun goToMain() {
        // 注册成功后跳转到完善资料引导页（可跳过）
        val intent = Intent(this, SetupProfileActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK
        }
        startActivity(intent)
        finish()
    }
}
