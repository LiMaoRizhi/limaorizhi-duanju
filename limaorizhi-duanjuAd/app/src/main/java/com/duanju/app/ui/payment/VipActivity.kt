package com.duanju.app.ui.payment

import android.content.Intent
import android.graphics.Color
import android.os.Bundle
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AlertDialog
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import com.duanju.app.R
import com.duanju.app.auth.UserManager
import com.duanju.app.databinding.ActivityVipBinding
import com.duanju.app.network.CreateOrderRequest
import com.duanju.app.network.DiamondBalance
import com.duanju.app.network.ExchangeVipRequest
import com.duanju.app.network.RetrofitClient
import com.duanju.app.network.VIPPlan
import com.duanju.app.ui.login.LoginActivity
import com.alipay.sdk.app.PayTask
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/**
 * VIP 会员购买页
 *
 * 功能:
 * 1. 展示 VIP 套餐列表
 * 2. 选择套餐后创建订单，调起支付宝支付
 * 3. 支付完成后查询订单状态，刷新用户 VIP 状态
 */
class VipActivity : AppCompatActivity() {

    private lateinit var binding: ActivityVipBinding
    private var plans: List<VIPPlan> = emptyList()
    private var selectedPlan: VIPPlan? = null
    private var diamondBalance: DiamondBalance? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        WindowCompat.setDecorFitsSystemWindows(window, false)
        binding = ActivityVipBinding.inflate(layoutInflater)
        setContentView(binding.root)

        setupInsets()
        binding.btnBack.setOnClickListener { finish() }
        loadPlans()
        loadDiamondBalance()
        bindVipStatus()
    }

    private fun setupInsets() {
        ViewCompat.setOnApplyWindowInsetsListener(binding.topBar) { _, insets ->
            val statusBarHeight = insets.getInsets(WindowInsetsCompat.Type.statusBars()).top
            binding.topBar.setPadding(
                binding.topBar.paddingStart,
                statusBarHeight,
                binding.topBar.paddingEnd,
                binding.topBar.paddingBottom
            )
            insets
        }
        ViewCompat.requestApplyInsets(binding.topBar)
    }

    private fun bindVipStatus() {
        val user = UserManager.getCurrentUser()
        if (user != null && user.isVip) {
            binding.tvVipStatus.text = "您已是VIP会员"
            binding.tvVipExpire.text = "到期时间: ${user.vipExpireTime ?: "未知"}"
            binding.tvVipExpire.visibility = View.VISIBLE
        } else {
            binding.tvVipStatus.text = "开通会员，畅享全部短剧"
            binding.tvVipExpire.visibility = View.GONE
        }
        // 显示钻石余额
        val diamonds = user?.diamonds ?: 0
        binding.tvDiamondBalance.text = "钻石余额：$diamonds"
    }

    /**
     * 加载钻石余额及兑换比率
     */
    private fun loadDiamondBalance() {
        val token = UserManager.getToken()
        if (token.isNullOrEmpty()) return

        lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.getDiamondBalance()
                if (resp.code == 200 && resp.data != null) {
                    diamondBalance = resp.data
                    binding.tvDiamondBalance.text = "钻石余额：${resp.data.diamonds}"
                    // 渲染钻石兑换选项
                    renderDiamondExchangeOptions(resp.data)
                }
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
                // 静默失败
            }
        }
    }

    /**
     * 渲染钻石兑换VIP选项
     */
    private fun renderDiamondExchangeOptions(balance: DiamondBalance) {
        val container = binding.diamondExchangeContainer
        container.removeAllViews()

        // 预设兑换选项：1天、7天、30天
        val options = listOf(1 to "1天VIP", 7 to "7天VIP", 30 to "30天VIP")
        for ((days, label) in options) {
            val cost = days * balance.vipPerDay
            val itemView = layoutInflater.inflate(
                android.R.layout.simple_list_item_1, container, false
            ) as android.widget.TextView
            itemView.text = "$label  -  $cost 钻石"
            itemView.setTextColor(resources.getColor(R.color.on_primary, null))
            itemView.setPadding(48, 32, 48, 32)
            itemView.background = resources.getDrawable(R.drawable.plan_item_bg, null)
            val params = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                LinearLayout.LayoutParams.WRAP_CONTENT
            )
            params.bottomMargin = 16
            itemView.layoutParams = params
            itemView.setOnClickListener {
                showDiamondExchangeDialog(days, cost, label)
            }
            container.addView(itemView)
        }
    }

    private fun showDiamondExchangeDialog(days: Int, cost: Int, label: String) {
        val currentDiamonds = UserManager.getCurrentUser()?.diamonds ?: 0
        val canAfford = currentDiamonds >= cost
        val message = if (canAfford) {
            "$label\n消耗：$cost 钻石\n当前余额：$currentDiamonds 钻石"
        } else {
            "$label\n消耗：$cost 钻石\n当前余额：$currentDiamonds 钻石\n\n钻石不足，请先签到获取"
        }
        AlertDialog.Builder(this)
            .setTitle("钻石兑换")
            .setMessage(message)
            .setPositiveButton(if (canAfford) "确认兑换" else "知道了", if (canAfford) { _, _ ->
                exchangeVipWithDiamonds(days)
            } else null)
            .setNegativeButton("取消", null)
            .show()
    }

    private fun exchangeVipWithDiamonds(days: Int) {
        val token = UserManager.getToken()
        if (token.isNullOrEmpty()) {
            Toast.makeText(this, "请先登录", Toast.LENGTH_SHORT).show()
            return
        }

        lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.exchangeVipWithDiamonds(ExchangeVipRequest(days))
                if (resp.code == 200 && resp.data != null) {
                    UserManager.updateUser(resp.data)
                    bindVipStatus()
                    loadDiamondBalance()
                    Toast.makeText(this@VipActivity, "兑换成功！", Toast.LENGTH_SHORT).show()
                } else {
                    Toast.makeText(
                        this@VipActivity,
                        resp.message.ifEmpty { "兑换失败" },
                        Toast.LENGTH_SHORT
                    ).show()
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Toast.makeText(this@VipActivity, "网络错误", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun loadPlans() {
        lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.getVIPPlans()
                if (resp.code == 200 && resp.data != null) {
                    plans = resp.data
                    renderPlans()
                } else {
                    Toast.makeText(this@VipActivity, "加载套餐失败", Toast.LENGTH_SHORT).show()
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Toast.makeText(this@VipActivity, "网络错误", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun renderPlans() {
        binding.planContainer.removeAllViews()
        val density = resources.displayMetrics.density

        for ((index, plan) in plans.withIndex()) {
            val itemView = LayoutInflater.from(this)
                .inflate(R.layout.item_vip_plan, binding.planContainer, false)

            val tvName = itemView.findViewById<TextView>(R.id.tvPlanName)
            val tvPrice = itemView.findViewById<TextView>(R.id.tvPlanPrice)
            val tvOriginal = itemView.findViewById<TextView>(R.id.tvPlanOriginal)
            val tvDesc = itemView.findViewById<TextView>(R.id.tvPlanDesc)
            val btnBuy = itemView.findViewById<TextView>(R.id.btnPlanBuy)

            tvName.text = plan.name
            tvPrice.text = "¥${plan.price}"
            if (!plan.originalPrice.isNullOrEmpty() && plan.originalPrice != plan.price) {
                tvOriginal.text = "¥${plan.originalPrice}"
                tvOriginal.paint.flags = android.graphics.Paint.STRIKE_THRU_TEXT_FLAG
                tvOriginal.visibility = View.VISIBLE
            } else {
                tvOriginal.visibility = View.GONE
            }
            tvDesc.text = plan.description ?: ""

            btnBuy.setOnClickListener {
                if (!checkLogin()) return@setOnClickListener
                showPayConfirmDialog(plan)
            }

            // 第一个套餐默认高亮为推荐
            if (index == 0) {
                val params = LinearLayout.LayoutParams(
                    LinearLayout.LayoutParams.MATCH_PARENT,
                    LinearLayout.LayoutParams.WRAP_CONTENT
                )
                params.bottomMargin = (8 * density).toInt()
                itemView.layoutParams = params
            }

            binding.planContainer.addView(itemView)
        }
    }

    private fun showPayConfirmDialog(plan: VIPPlan) {
        AlertDialog.Builder(this)
            .setTitle("确认购买")
            .setMessage("${plan.name}\n价格: ¥${plan.price}")
            .setPositiveButton("支付宝支付") { _, _ ->
                createOrderAndPay(plan)
            }
            .setNegativeButton("取消", null)
            .show()
    }

    private fun createOrderAndPay(plan: VIPPlan) {
        val token = UserManager.getToken()
        if (token.isNullOrEmpty()) {
            Toast.makeText(this, "请先登录", Toast.LENGTH_SHORT).show()
            startActivity(Intent(this, LoginActivity::class.java))
            return
        }

        lifecycleScope.launch {
            try {
                // 1. 创建订单
                val resp = RetrofitClient.api.createOrder(
                    CreateOrderRequest(subjectType = "vip", subjectId = plan.id)
                )
                if (resp.code != 200 || resp.data == null) {
                    Toast.makeText(
                        this@VipActivity,
                        resp.message.ifEmpty { "创建订单失败" },
                        Toast.LENGTH_SHORT
                    ).show()
                    return@launch
                }

                val orderResult = resp.data
                // 2. 调起支付宝支付
                val payResult = payWithAlipay(orderResult.payString)

                when (payResult) {
                    9000 -> {
                        // 3. 查询订单状态确认支付成功
                        queryOrderStatus(orderResult.orderNo)
                    }
                    8000 -> {
                        // 支付处理中，轮询订单状态等待结果
                        Toast.makeText(
                            this@VipActivity,
                            "支付处理中，请稍候...",
                            Toast.LENGTH_SHORT
                        ).show()
                        queryOrderStatus(orderResult.orderNo)
                    }
                    else -> {
                        Toast.makeText(
                            this@VipActivity,
                            if (payResult == 6001) "支付已取消" else "支付未完成",
                            Toast.LENGTH_SHORT
                        ).show()
                    }
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                Toast.makeText(
                    this@VipActivity,
                    "支付失败: ${e.message}",
                    Toast.LENGTH_SHORT
                ).show()
            }
        }
    }

    /**
     * 调起支付宝 App 支付
     * 在 IO 线程执行 PayTask，阻塞等待支付结果
     */
    private suspend fun payWithAlipay(orderInfo: String): Int = withContext(Dispatchers.IO) {
        val payTask = PayTask(this@VipActivity)
        val result = payTask.payV2(orderInfo, true)
        val resultStatus = result["resultStatus"]
        // 9000 = 成功, 8000 = 处理中, 6001 = 用户取消, 其他 = 失败
        resultStatus?.toIntOrNull() ?: -1
    }

    /**
     * 查询订单状态，确认支付成功后刷新用户信息
     */
    private fun queryOrderStatus(orderNo: String) {
        lifecycleScope.launch {
            try {
                var paid = false
                // 轮询最多15次，每次间隔1秒，共15秒，覆盖支付宝异步回调延迟
                for (attempt in 0..14) {
                    val resp = RetrofitClient.api.queryOrderStatus(orderNo)
                    if (resp.code == 200 && resp.data != null) {
                        when (resp.data.status) {
                            1 -> {
                                // 支付成功
                                Toast.makeText(
                                    this@VipActivity,
                                    "开通成功！",
                                    Toast.LENGTH_SHORT
                                ).show()
                                refreshUserInfo()
                                paid = true
                                break
                            }
                            2 -> {
                                // 订单已关闭
                                Toast.makeText(
                                    this@VipActivity,
                                    "订单已关闭，如已付款请联系客服",
                                    Toast.LENGTH_LONG
                                ).show()
                                break
                            }
                        }
                    }
                    if (attempt < 14) {
                        kotlinx.coroutines.delay(1000)
                    }
                }
                // 最终刷新一次用户信息（支付成功或超时都需要刷新）
                if (!paid) refreshUserInfo()
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
                // 查询失败也刷新用户信息，后端回调可能已处理
                refreshUserInfo()
            }
        }
    }

    private fun refreshUserInfo() {
        val token = UserManager.getToken()
        if (token.isNullOrEmpty()) return

        lifecycleScope.launch {
            try {
                val resp = RetrofitClient.api.getUserInfo()
                if (resp.code == 200 && resp.data != null) {
                    UserManager.updateUser(resp.data)
                    bindVipStatus()
                    loadDiamondBalance()
                }
            } catch (_: Exception) {}
        }
    }

    private fun checkLogin(): Boolean {
        if (!UserManager.isLoggedIn()) {
            Toast.makeText(this, "请先登录", Toast.LENGTH_SHORT).show()
            startActivity(Intent(this, LoginActivity::class.java))
            return false
        }
        return true
    }
}
