package com.duanju.app.data

import com.duanju.app.network.Category
import com.duanju.app.network.Drama

/**
 * Release 构建的 MockData 空实现。
 * 正式包不含任何假数据，强制走后端 API。
 */
object MockData {
    val categories: Map<Long, Category> = emptyMap()
    val recommendDramas: List<Drama> = emptyList()
    val followingDramas: List<Drama> = emptyList()
}
