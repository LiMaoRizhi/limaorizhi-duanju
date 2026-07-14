package com.duanju.app.auth

import android.content.Context
import androidx.appcompat.app.AppCompatDelegate

/**
 * 应用偏好设置 — 深色模式等非会话类配置
 */
object AppSettings {

    private lateinit var appContext: Context
    private const val PREFS = "app_prefs"
    private const val KEY_DARK = "dark_mode"

    fun init(context: Context) {
        appContext = context.applicationContext
    }

    private val prefs get() = appContext.getSharedPreferences(PREFS, Context.MODE_PRIVATE)

    fun isDarkMode(): Boolean = prefs.getBoolean(KEY_DARK, false)

    fun setDarkMode(enabled: Boolean) {
        prefs.edit().putBoolean(KEY_DARK, enabled).apply()
        AppCompatDelegate.setDefaultNightMode(
            if (enabled) AppCompatDelegate.MODE_NIGHT_YES else AppCompatDelegate.MODE_NIGHT_NO
        )
    }
}
