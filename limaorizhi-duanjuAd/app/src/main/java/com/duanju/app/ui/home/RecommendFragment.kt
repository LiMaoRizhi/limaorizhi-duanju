package com.duanju.app.ui.home

import com.duanju.app.data.MockData
import com.duanju.app.network.Drama
import com.duanju.app.network.RetrofitClient

/**
 * 推荐 Feed Fragment
 *
 * 调用后端 /api/dramas/recommend 获取推荐短剧列表。
 * 公共逻辑（骨架屏/下拉刷新/上拉加载/空状态/Mock兜底）由 [BaseDramaFragment] 处理。
 */
class RecommendFragment : BaseDramaFragment() {

    override suspend fun fetchPage(page: Int, size: Int): List<Drama>? {
        val resp = RetrofitClient.api.getRecommendDramas(page = page, size = size)
        return resp.data?.list
    }

    override fun mockData(): List<Drama> = MockData.recommendDramas

    override fun emptyText(): String = "暂无推荐内容"
}
