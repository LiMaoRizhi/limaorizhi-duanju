package com.duanju.app.ui.login

import android.content.Context
import android.os.CountDownTimer
import android.widget.Button
import com.duanju.app.R

/**
 * 验证码发送倒计时工具
 *
 * 提取自 RegisterActivity 和 ForgotPasswordActivity 的重复逻辑。
 * 60 秒倒计时，期间按钮禁用并显示剩余秒数。
 *
 * 使用方式：
 * ```
 * private var countDownTimer: CountDownTimer? = null
 *
 * private fun startCodeCountdown() {
 *     countDownTimer = CountdownHelper.start(binding.btnSendCode, this)
 * }
 *
 * override fun onDestroy() {
 *     super.onDestroy()
 *     countDownTimer?.cancel()
 * }
 * ```
 */
object CountdownHelper {

    private const val DURATION_MS = 60_000L
    private const val INTERVAL_MS = 1_000L

    /**
     * 启动倒计时，返回 CountDownTimer 实例供调用方在 onDestroy 中 cancel
     */
    fun start(button: Button, context: Context): CountDownTimer {
        return object : CountDownTimer(DURATION_MS, INTERVAL_MS) {
            override fun onTick(millisUntilFinished: Long) {
                val seconds = millisUntilFinished / 1000
                button.text = context.getString(R.string.code_countdown, seconds.toInt())
                button.isEnabled = false
            }

            override fun onFinish() {
                button.text = context.getString(R.string.btn_send_code)
                button.isEnabled = true
            }
        }.start()
    }
}
