package com.duanju.app.ui.profile

import android.os.Bundle
import android.widget.ArrayAdapter
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import com.duanju.app.R
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.ActivityAppealBinding
import com.duanju.app.network.AppealRequest
import com.duanju.app.network.RetrofitClient
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch

/**
 * 申诉页 — 已登录用户提交账号申诉
 *
 * 类型：账号封禁 / 账号异常 / 其他
 * 提交后由管理后台处理。
 */
class AppealActivity : AppCompatActivity() {

    private lateinit var binding: ActivityAppealBinding

    // 申诉类型映射：显示文本 → 后端 type 值
    private val typeMap = mapOf(
        "账号封禁" to "ban",
        "账号异常" to "account",
        "其他" to "other"
    )

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        WindowCompat.setDecorFitsSystemWindows(window, false)

        binding = ActivityAppealBinding.inflate(layoutInflater)
        setContentView(binding.root)

        setupInsets()
        setupListeners()
        setupTypeDropdown()
    }

    private fun setupInsets() {
        ViewCompat.setOnApplyWindowInsetsListener(binding.rootLayout) { v, insets ->
            val statusBarHeight = insets.getInsets(WindowInsetsCompat.Type.statusBars()).top
            v.setPadding(0, statusBarHeight, 0, 0)
            insets
        }
        ViewCompat.requestApplyInsets(binding.rootLayout)
    }

    private fun setupTypeDropdown() {
        val labels = typeMap.keys.toList()
        val adapter = ArrayAdapter(this, android.R.layout.simple_dropdown_item_1line, labels)
        binding.actvType.setAdapter(adapter)
        binding.actvType.setText(labels[0], false)
    }

    private fun setupListeners() {
        binding.btnBack.setOnClickListener {
            finish()
        }

        binding.btnSubmit.setOnClickListener {
            submitAppeal()
        }
    }

    private fun submitAppeal() {
        val token = UserManager.getToken()
        if (token == null) {
            Toast.makeText(this, "请先登录", Toast.LENGTH_SHORT).show()
            return
        }

        val typeLabel = binding.actvType.text?.toString().orEmpty().trim()
        val type = typeMap[typeLabel] ?: "other"
        val contact = binding.etContact.text?.toString().orEmpty().trim()
        val content = binding.etContent.text?.toString().orEmpty().trim()

        binding.tilContact.error = null
        binding.tilContent.error = null

        if (contact.isEmpty()) {
            binding.tilContact.error = "请填写联系方式"
            return
        }
        if (content.length < 10) {
            binding.tilContent.error = "申诉内容至少10个字"
            return
        }

        binding.btnSubmit.isEnabled = false
        binding.btnSubmit.text = "提交中..."

        lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.submitAppeal(AppealRequest(type, content, contact))
                binding.btnSubmit.isEnabled = true
                binding.btnSubmit.text = getString(R.string.btn_submit_appeal)

                if (resp.code == 200) {
                    Toast.makeText(
                        this@AppealActivity,
                        getString(R.string.appeal_success),
                        Toast.LENGTH_LONG
                    ).show()
                    finish()
                } else {
                    Toast.makeText(
                        this@AppealActivity,
                        resp.message.ifEmpty { "提交失败" },
                        Toast.LENGTH_SHORT
                    ).show()
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: java.io.IOException) {
                binding.btnSubmit.isEnabled = true
                binding.btnSubmit.text = getString(R.string.btn_submit_appeal)
                Toast.makeText(this@AppealActivity, "网络不可用，请检查后端服务", Toast.LENGTH_SHORT).show()
            } catch (e: Exception) {
                binding.btnSubmit.isEnabled = true
                binding.btnSubmit.text = getString(R.string.btn_submit_appeal)
                Toast.makeText(this@AppealActivity, e.message ?: "提交失败", Toast.LENGTH_SHORT).show()
            }
        }
    }
}
