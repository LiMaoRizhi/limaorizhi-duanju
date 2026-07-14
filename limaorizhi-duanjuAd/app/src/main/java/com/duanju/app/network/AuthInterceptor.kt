package com.duanju.app.network

import com.duanju.app.auth.UserManager
import okhttp3.Interceptor
import okhttp3.Response

/**
 * Auth 拦截器 — 每次请求动态读 token 并注入 Authorization 头
 */
class AuthInterceptor : Interceptor {
    override fun intercept(chain: Interceptor.Chain): Response {
        val token = UserManager.getToken()
        val req = if (token != null) {
            chain.request().newBuilder()
                .addHeader("Authorization", "Bearer $token")
                .build()
        } else {
            chain.request()
        }
        return chain.proceed(req)
    }
}
