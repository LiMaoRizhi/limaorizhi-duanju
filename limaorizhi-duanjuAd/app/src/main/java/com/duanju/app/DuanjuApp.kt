package com.duanju.app

import android.app.Application
import android.os.Bundle
import androidx.appcompat.app.AppCompatDelegate
import coil.ImageLoader
import coil.ImageLoaderFactory
import com.duanju.app.auth.AppSettings
import com.duanju.app.auth.UserManager

class DuanjuApp : Application(), ImageLoaderFactory {
    override fun onCreate() {
        super.onCreate()
        UserManager.init(this)
        AppSettings.init(this)
        AppCompatDelegate.setDefaultNightMode(
            if (AppSettings.isDarkMode()) AppCompatDelegate.MODE_NIGHT_YES
            else AppCompatDelegate.MODE_NIGHT_NO
        )
        // 注册 Activity 生命周期回调，跟踪当前前台 Activity 供 401 登出跳转使用
        registerActivityLifecycleCallbacks(object : ActivityLifecycleCallbacks {
            override fun onActivityResumed(activity: android.app.Activity) {
                UserManager.onActivityResumed(activity)
            }
            override fun onActivityDestroyed(activity: android.app.Activity) {
                UserManager.onActivityDestroyed(activity)
            }
            override fun onActivityCreated(activity: android.app.Activity, savedInstanceState: Bundle?) {}
            override fun onActivityStarted(activity: android.app.Activity) {}
            override fun onActivityPaused(activity: android.app.Activity) {}
            override fun onActivityStopped(activity: android.app.Activity) {}
            override fun onActivitySaveInstanceState(activity: android.app.Activity, outState: Bundle) {}
        })
    }

    override fun newImageLoader(): ImageLoader {
        return ImageLoader.Builder(this)
            .allowHardware(false)
            .crossfade(true)
            .build()
    }
}
