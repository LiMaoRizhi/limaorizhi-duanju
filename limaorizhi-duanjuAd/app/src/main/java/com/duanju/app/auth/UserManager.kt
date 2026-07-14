package com.duanju.app.auth

import android.app.Activity
import android.content.Context
import android.content.Intent
import android.util.Log
import android.util.Patterns
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey
import com.duanju.app.BuildConfig
import com.duanju.app.network.LoginRequest
import com.duanju.app.network.RegisterRequest
import com.duanju.app.network.ResetPasswordRequest
import com.duanju.app.network.RetrofitClient
import com.duanju.app.network.SendCodeRequest
import com.duanju.app.network.UpdateProfileRequest
import com.duanju.app.network.User
import com.duanju.app.ui.login.LoginActivity
import com.google.gson.Gson
import okhttp3.MediaType.Companion.toMediaTypeOrNull
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import retrofit2.HttpException
import java.io.File

/**
 * 用户会话管理 — EncryptedSharedPreferences 加密持久化
 *
 * 登录流程：调用后端 /api/auth/login（邮箱+密码）。
 * 后端返回 { token, user } 后保存到本地。
 * Token 供 [com.duanju.app.network.AuthInterceptor] 自动注入请求头。
 *
 * 网络不可用时返回明确错误，不再走 Mock 兜底，避免离线时虚假登录绕过认证。
 * 业务错误（如密码错、账号不存在）会原样返回后端 message。
 *
 * 安全说明：token 使用 EncryptedSharedPreferences（AES-256-GCM）加密存储，
 * 即使设备被 Root 也无法直接读取明文 token。
 */
object UserManager {

    private lateinit var appContext: Context
    private const val PREFS = "user_session"
    private const val KEY_TOKEN = "token"
    private const val KEY_USER_JSON = "user_json"
    private const val KEY_LOGGED_IN = "is_logged_in"

    /** 当前前台 Activity，由 DuanjuApp 的 ActivityLifecycleCallbacks 维护，用于 401 时跳转登录页 */
    @Volatile
    private var currentActivity: Activity? = null

    fun init(context: Context) {
        appContext = context.applicationContext
    }

    /** 由 Application 的 ActivityLifecycleCallbacks 回调设置 */
    fun onActivityResumed(activity: Activity) {
        currentActivity = activity
    }

    fun onActivityDestroyed(activity: Activity) {
        if (currentActivity === activity) {
            currentActivity = null
        }
    }

    // EncryptedSharedPreferences 懒加载：使用 AES256-GCM 加密 key-value，AES256-SIV 加密文件
    private val prefs by lazy {
        val masterKey = MasterKey.Builder(appContext)
            .setKeyScheme(MasterKey.KeyScheme.AES256_GCM)
            .build()
        EncryptedSharedPreferences.create(
            appContext,
            PREFS,
            masterKey,
            EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
            EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM
        )
    }

    fun isLoggedIn(): Boolean = prefs.getBoolean(KEY_LOGGED_IN, false)

    fun getToken(): String? = if (isLoggedIn()) prefs.getString(KEY_TOKEN, null) else null

    fun getCurrentUser(): User? = prefs.getString(KEY_USER_JSON, null)?.let {
        runCatching { Gson().fromJson(it, User::class.java) }.getOrNull()
    }

    /**
     * 登录：先校验本地格式，再调后端。
     * - 业务失败（密码错等）：返回后端 message
     * - 网络失败：返回网络错误提示，不走 Mock 兜底（避免离线时虚假“已登录”状态绕过认证）
     */
    suspend fun login(email: String, password: String): Result<User> {
        // 本地格式预校验，避免无谓的网络请求
        if (!Patterns.EMAIL_ADDRESS.matcher(email).matches()) {
            return Result.failure(Exception("邮箱格式不正确"))
        }
        if (password.length < 8) {
            return Result.failure(Exception("密码至少 8 位，且需包含字母和数字"))
        }

        return try {
            val resp = RetrofitClient.api.login(LoginRequest(email, password))
            if (resp.code == 200 && resp.data != null) {
                saveSession(resp.data.token, resp.data.user)
                Result.success(resp.data.user)
            } else {
                Result.failure(Exception(resp.message.ifEmpty { "登录失败" }))
            }
        } catch (e: java.io.IOException) {
            // 不再走 Mock 兜底，避免离线时虚假“已登录”状态绕过认证
            Result.failure(Exception("网络不可用，请检查网络或后端服务"))
        } catch (e: HttpException) {
            Result.failure(Exception("请求失败 (${e.code()})"))
        }
    }

    /**
     * 注册：成功后自动登录。
     * 需先调用 sendCode 获取验证码。
     */
    suspend fun register(email: String, password: String, code: String, nickname: String? = null): Result<User> {
        if (!Patterns.EMAIL_ADDRESS.matcher(email).matches()) {
            return Result.failure(Exception("邮箱格式不正确"))
        }
        if (password.length < 8) {
            return Result.failure(Exception("密码至少 8 位，且需包含字母和数字"))
        }
        if (code.length != 6) {
            return Result.failure(Exception("验证码为6位数字"))
        }

        return try {
            val resp = RetrofitClient.api.register(
                RegisterRequest(email, password, code, nickname)
            )
            if (resp.code == 200 && resp.data != null) {
                saveSession(resp.data.token, resp.data.user)
                Result.success(resp.data.user)
            } else {
                Result.failure(Exception(resp.message.ifEmpty { "注册失败" }))
            }
        } catch (e: java.io.IOException) {
            Result.failure(Exception("网络不可用，请检查后端服务"))
        } catch (e: HttpException) {
            Result.failure(Exception("请求失败 (${e.code()})"))
        }
    }

    /**
     * 发送验证码
     * type: "register" 或 "reset"
     */
    suspend fun sendCode(email: String, type: String): Result<String> {
        if (!Patterns.EMAIL_ADDRESS.matcher(email).matches()) {
            return Result.failure(Exception("邮箱格式不正确"))
        }

        return try {
            val resp = RetrofitClient.api.sendCode(SendCodeRequest(email, type))
            if (resp.code == 200) {
                Result.success(resp.message.ifEmpty { "验证码已发送" })
            } else {
                Result.failure(Exception(resp.message.ifEmpty { "发送失败" }))
            }
        } catch (e: java.io.IOException) {
            Result.failure(Exception("网络不可用，请检查后端服务"))
        } catch (e: HttpException) {
            Result.failure(Exception("请求失败 (${e.code()})"))
        }
    }

    /**
     * 重置密码（通过验证码）
     */
    suspend fun resetPassword(email: String, code: String, newPassword: String): Result<String> {
        if (!Patterns.EMAIL_ADDRESS.matcher(email).matches()) {
            return Result.failure(Exception("邮箱格式不正确"))
        }
        if (code.length != 6) {
            return Result.failure(Exception("验证码为6位数字"))
        }
        if (newPassword.length < 8) {
            return Result.failure(Exception("密码至少 8 位，且需包含字母和数字"))
        }

        return try {
            val resp = RetrofitClient.api.resetPassword(
                ResetPasswordRequest(email, code, newPassword)
            )
            if (resp.code == 200) {
                Result.success(resp.message.ifEmpty { "密码重置成功" })
            } else {
                Result.failure(Exception(resp.message.ifEmpty { "重置失败" }))
            }
        } catch (e: java.io.IOException) {
            Result.failure(Exception("网络不可用，请检查后端服务"))
        } catch (e: HttpException) {
            Result.failure(Exception("请求失败 (${e.code()})"))
        }
    }

    private fun saveSession(token: String, user: User) {
        prefs.edit()
            .putBoolean(KEY_LOGGED_IN, true)
            .putString(KEY_TOKEN, token)
            .putString(KEY_USER_JSON, Gson().toJson(user))
            .apply()
    }

    /** 更新本地缓存的用户信息（保留现有 token） */
    fun updateUser(user: User) {
        prefs.edit()
            .putString(KEY_USER_JSON, Gson().toJson(user))
            .apply()
    }

    /**
     * 更新昵称
     */
    suspend fun updateProfile(nickname: String): Result<User> {
        if (nickname.isBlank()) {
            return Result.failure(Exception("请输入昵称"))
        }
        if (nickname.length > 20) {
            return Result.failure(Exception("昵称不能超过20个字符"))
        }

        return try {
            val resp = RetrofitClient.api.updateProfile(UpdateProfileRequest(nickname))
            if (resp.code == 200 && resp.data != null) {
                updateUser(resp.data)
                Result.success(resp.data)
            } else {
                Result.failure(Exception(resp.message.ifEmpty { "更新失败" }))
            }
        } catch (e: java.io.IOException) {
            Result.failure(Exception("网络不可用，请检查后端服务"))
        } catch (e: HttpException) {
            Result.failure(Exception("请求失败 (${e.code()})"))
        }
    }

    /**
     * 上传头像文件并更新用户信息
     */
    suspend fun uploadAvatar(file: File): Result<User> {
        return try {
            val reqFile = file.asRequestBody("image/*".toMediaTypeOrNull())
            val body = MultipartBody.Part.createFormData("file", file.name, reqFile)
            val resp = RetrofitClient.api.uploadAvatar(body)
            if (resp.code == 200 && resp.data != null) {
                updateUser(resp.data)
                Result.success(resp.data)
            } else {
                Result.failure(Exception(resp.message.ifEmpty { "上传失败" }))
            }
        } catch (e: java.io.IOException) {
            Result.failure(Exception("网络不可用，请检查后端服务"))
        } catch (e: HttpException) {
            Result.failure(Exception("请求失败 (${e.code()})"))
        } finally {
            // 清理临时文件
            file.delete()
        }
    }

    fun logout() {
        prefs.edit().clear().apply()
        // 401 触发的登出：若当前不在登录页，则跳转，避免用户卡死在需鉴权的页面
        val activity = currentActivity
        if (activity != null && activity !is LoginActivity && !activity.isFinishing) {
            val intent = Intent(activity, LoginActivity::class.java).apply {
                flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK
            }
            activity.startActivity(intent)
        }
    }
}
