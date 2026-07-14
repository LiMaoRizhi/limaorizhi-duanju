package com.duanju.app.network

import com.duanju.app.BuildConfig

/**
 * URL 解析工具
 *
 * 后端存储的是相对路径（如 /static/avatars/xxx.jpg），
 * Android 端需要拼接自身的 BASE_URL 才能访问。
 *
 * 兼容旧数据：如果 URL 是 http://localhost:8080/... 形式的完整链接，
 * 会提取路径部分并用 BASE_URL 重新拼接，避免 localhost 指向设备自身。
 */
object UrlResolver {

    fun resolve(url: String?): String? {
        if (url.isNullOrEmpty()) return null

        // 已经是完整 http(s) URL
        if (url.startsWith("http://") || url.startsWith("https://")) {
            // 旧数据兼容：localhost/127.0.0.1 在 Android 设备上指向设备自身
            // 提取路径部分，用 BASE_URL 重新拼接
            if (url.contains("://localhost") || url.contains("://127.0.0.1")) {
                val path = url.substringAfter("://").substringAfter("/", "")
                if (path.isNotEmpty()) {
                    val base = BuildConfig.BASE_URL.trimEnd('/')
                    return "$base/$path"
                }
            }
            // 非 localhost 的完整 URL 原样返回（如 CDN 地址）
            return url
        }

        // 相对路径：拼接 BASE_URL
        val base = BuildConfig.BASE_URL.trimEnd('/')
        return base + url
    }
}
