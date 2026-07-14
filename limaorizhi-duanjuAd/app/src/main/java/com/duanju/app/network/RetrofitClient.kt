package com.duanju.app.network

import com.duanju.app.BuildConfig
import com.duanju.app.auth.UserManager
import okhttp3.Interceptor
import okhttp3.OkHttpClient
import okhttp3.logging.HttpLoggingInterceptor
import retrofit2.Retrofit
import retrofit2.converter.gson.GsonConverterFactory
import java.util.concurrent.TimeUnit

object RetrofitClient {

    // 后端地址由 build.gradle.kts 注入：
    // - 默认 http://10.0.2.2:8080/（模拟器访问宿主机）
    // - 真机调试：local.properties 中设置 BACKEND_URL=http://192.168.x.x:8080/
    // - 生产：release 构建时通过环境变量 BACKEND_URL 配置 HTTPS 域名
    private const val BASE_URL = BuildConfig.BASE_URL

    /**
     * 业务码 401 拦截器：后端所有响应均返回 HTTP 200，认证失败写在 JSON body 的 code 字段中。
     * 此 Interceptor 在响应阶段解析 body 中的 code，若为 401 则触发全局登出。
     *
     * 注意：仅在带 token 的请求中触发（避免登录接口本身的 401 被误判）。
     * 使用 peekBody 读取副本，不消费原始响应流。
     */
    private val businessCode401Interceptor = Interceptor { chain ->
        val request = chain.request()
        val hasToken = request.header("Authorization") != null
        val response = chain.proceed(request)

        if (hasToken && response.isSuccessful) {
            try {
                val peekBody = response.peekBody(2048)
                val json = peekBody.string()
                // 轻量解析 code 字段，避免完整反序列化（Gson 由 Retrofit 转换器处理）
                val codeMatch = Regex(""""code"\s*:\s*(\d+)""").find(json)
                if (codeMatch != null && codeMatch.groupValues[1] == "401") {
                    UserManager.logout()
                }
            } catch (_: Exception) {
                // 解析失败不阻塞正常流程
            }
        }
        response
    }

    private val okHttpClient by lazy {
        OkHttpClient.Builder()
            .addInterceptor(HttpLoggingInterceptor().apply {
                // debug 用 HEADERS（不打印 body 避免泄漏 token/密码），release 仅 BASIC
                level = if (BuildConfig.DEBUG) {
                    HttpLoggingInterceptor.Level.HEADERS
                } else {
                    HttpLoggingInterceptor.Level.BASIC
                }
                redactHeader("Authorization")
            })
            .addInterceptor(AuthInterceptor())
            .addInterceptor(businessCode401Interceptor)
            .connectTimeout(15, TimeUnit.SECONDS)
            .readTimeout(15, TimeUnit.SECONDS)
            .writeTimeout(15, TimeUnit.SECONDS)
            .build()
    }

    val api: ApiService by lazy {
        Retrofit.Builder()
            .baseUrl(BASE_URL)
            .client(okHttpClient)
            .addConverterFactory(GsonConverterFactory.create())
            .build()
            .create(ApiService::class.java)
    }
}
