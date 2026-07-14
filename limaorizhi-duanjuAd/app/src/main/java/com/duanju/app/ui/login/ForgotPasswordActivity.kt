package com.duanju.app.ui.login

import android.os.Bundle
import android.os.CountDownTimer
import android.util.Patterns
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import androidx.lifecycle.lifecycleScope
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.ActivityForgotPasswordBinding
import kotlinx.coroutines.launch

class ForgotPasswordActivity : AppCompatActivity() {

    private lateinit var binding: ActivityForgotPasswordBinding
    private var countDownTimer: CountDownTimer? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        binding = ActivityForgotPasswordBinding.inflate(layoutInflater)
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

        binding.btnReset.setOnClickListener {
            resetPassword()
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
            val result = UserManager.sendCode(email, "reset")
            result.fold(
                onSuccess = { msg ->
                    Toast.makeText(this@ForgotPasswordActivity, msg, Toast.LENGTH_SHORT).show()
                    startCodeCountdown()
                },
                onFailure = { e ->
                    binding.btnSendCode.isEnabled = true
                    Toast.makeText(this@ForgotPasswordActivity, e.message ?: "发送失败", Toast.LENGTH_SHORT).show()
                }
            )
        }
    }

    private fun startCodeCountdown() {
        countDownTimer?.cancel()
        countDownTimer = CountdownHelper.start(binding.btnSendCode, this)
    }

    private fun resetPassword() {
        val email = binding.etEmail.text?.toString().orEmpty().trim()
        val code = binding.etCode.text?.toString().orEmpty().trim()
        val newPassword = binding.etNewPassword.text?.toString().orEmpty().trim()

        binding.tilEmail.error = null
        binding.tilCode.error = null
        binding.tilNewPassword.error = null

        if (!Patterns.EMAIL_ADDRESS.matcher(email).matches()) {
            binding.tilEmail.error = "邮箱格式不正确"
            return
        }
        if (code.length != 6) {
            binding.tilCode.error = "请输入6位验证码"
            return
        }
        if (newPassword.length < 8) {
            binding.tilNewPassword.error = "密码至少 8 位，且需包含字母和数字"
            return
        }

        binding.btnReset.isEnabled = false
        binding.btnReset.text = "重置中..."

        lifecycleScope.launch {
            val result = UserManager.resetPassword(email, code, newPassword)
            binding.btnReset.isEnabled = true
            binding.btnReset.text = getString(com.duanju.app.R.string.btn_reset_password)

            result.fold(
                onSuccess = {
                    Toast.makeText(
                        this@ForgotPasswordActivity,
                        getString(com.duanju.app.R.string.reset_success),
                        Toast.LENGTH_LONG
                    ).show()
                    finish()
                },
                onFailure = { e ->
                    binding.tilCode.error = e.message ?: "重置失败"
                }
            )
        }
    }

    override fun onDestroy() {
        super.onDestroy()
        countDownTimer?.cancel()
    }
}
