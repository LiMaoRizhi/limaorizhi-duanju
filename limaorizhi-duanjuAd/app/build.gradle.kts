plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "com.duanju.app"
    compileSdk = 34

    defaultConfig {
        applicationId = "com.duanju.app"
        minSdk = 24
        targetSdk = 34
        versionCode = 1
        versionName = "1.0.0"

        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"

        // 后端地址注入：
        // - debug 默认 10.0.2.2（模拟器访问宿主机）
        // - 真机调试可通过 local.properties 中 BACKEND_URL 覆盖
        // - release 必须显式配置 BACKEND_URL 且为 HTTPS
        val backendUrl = project.findProperty("BACKEND_URL") as String?
            ?: System.getenv("BACKEND_URL")
            ?: "http://10.0.2.2:8080/"
        buildConfigField("String", "BASE_URL", "\"$backendUrl\"")
    }

    buildTypes {
        debug {
            // debug 包名加 .debug 后缀，便于与 release 共存
            // applicationIdSuffix = ".debug"
        }
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = "17"
    }

    buildFeatures {
        viewBinding = true
        buildConfig = true
    }
}

// release 构建时才校验 BACKEND_URL，避免在配置阶段阻塞 debug 构建
// 防止明文传输泄露 token
gradle.taskGraph.whenReady {
    val isReleaseBuild = allTasks.any { it.name.contains("Release", ignoreCase = true) }
    if (isReleaseBuild) {
        val releaseUrl = (project.findProperty("BACKEND_URL") as String?)
            ?: System.getenv("BACKEND_URL")
        if (releaseUrl == null || !releaseUrl.startsWith("https://")) {
            throw GradleException("release 构建必须通过 BACKEND_URL 配置 HTTPS 地址，当前: $releaseUrl")
        }
    }
}

dependencies {
    // AndroidX Core
    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.appcompat:appcompat:1.7.0")
    implementation("androidx.constraintlayout:constraintlayout:2.1.4")
    implementation("androidx.recyclerview:recyclerview:1.3.2")
    implementation("androidx.swiperefreshlayout:swiperefreshlayout:1.1.0")

    // Material Design
    implementation("com.google.android.material:material:1.12.0")

    // ViewPager2 (左右滑动切换 Tab)
    implementation("androidx.viewpager2:viewpager2:1.1.0")

    // Lifecycle（仅保留 runtime-ktx，项目未使用 ViewModel/LiveData）
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.8.3")

    // Retrofit (网络请求)
    implementation("com.squareup.retrofit2:retrofit:2.11.0")
    implementation("com.squareup.retrofit2:converter-gson:2.11.0")
    implementation("com.squareup.okhttp3:logging-interceptor:4.12.0")

    // Coil (图片加载)
    implementation("io.coil-kt:coil:2.6.0")

    // Coroutines
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.8.1")

    // BlurView (毛玻璃效果)
    implementation("com.eightbitlab:blurview:1.6.6")
    implementation("com.eightbitlab:supportrenderscriptblur:1.0.2")

    // Gson
    implementation("com.google.code.gson:gson:2.11.0")

    // Jetpack Security — EncryptedSharedPreferences 加密存储 token
    implementation("androidx.security:security-crypto:1.1.0-alpha06")

    // Shimmer (骨架屏加载效果)
    implementation("com.facebook.shimmer:shimmer:0.5.0")

    // Media3 (ExoPlayer) — 视频播放
    implementation("androidx.media3:media3-exoplayer:1.3.1")
    implementation("androidx.media3:media3-exoplayer-hls:1.3.1")
    implementation("androidx.media3:media3-ui:1.3.1")

    // 支付宝 SDK
    implementation("com.alipay.sdk:alipaysdk-android:15.8.10@aar")
}
