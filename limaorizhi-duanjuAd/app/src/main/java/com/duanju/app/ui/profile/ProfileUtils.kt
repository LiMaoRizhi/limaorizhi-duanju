package com.duanju.app.ui.profile

import android.net.Uri
import android.widget.ImageView
import androidx.appcompat.app.AppCompatActivity
import coil.load
import coil.transform.CircleCropTransformation
import com.duanju.app.R
import com.duanju.app.network.UrlResolver
import java.io.File

/**
 * 个人资料相关公共工具方法
 *
 * 提取自 EditProfileActivity 和 SetupProfileActivity 的重复逻辑
 */
object ProfileUtils {

    /**
     * 将 Content Uri 转为临时文件，用于 multipart 上传
     */
    fun uriToTempFile(activity: AppCompatActivity, uri: Uri): File? {
        return try {
            val inputStream = activity.contentResolver.openInputStream(uri) ?: return null
            val tempFile = File.createTempFile("avatar_", ".jpg", activity.cacheDir)
            tempFile.outputStream().use { output ->
                inputStream.use { input ->
                    input.copyTo(output)
                }
            }
            tempFile
        } catch (e: Exception) {
            null
        }
    }

    /**
     * 加载头像（无头像时显示默认图标），CircleCrop 变换
     */
    fun loadAvatar(imageView: ImageView, url: String?) {
        val resolvedUrl = UrlResolver.resolve(url)
        if (resolvedUrl.isNullOrEmpty()) {
            imageView.load(R.drawable.ic_profile) {
                transformations(CircleCropTransformation())
            }
        } else {
            imageView.load(resolvedUrl) {
                crossfade(true)
                transformations(CircleCropTransformation())
            }
        }
    }
}
