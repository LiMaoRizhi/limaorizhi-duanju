package com.duanju.app.data

import com.duanju.app.network.Category
import com.duanju.app.network.Drama

/**
 * 假数据 — 后端不可达时作为后备,确保首页有内容显示
 * 此文件仅参与 debug 构建，release APK 不包含此文件。
 */
object MockData {

    val categories = mapOf(
        1L to Category(1, "都市", null, 1, 1),
        2L to Category(2, "甜宠", null, 2, 1),
        3L to Category(3, "复仇", null, 3, 1),
        4L to Category(4, "穿越", null, 4, 1),
        5L to Category(5, "古装", null, 5, 1),
        6L to Category(6, "悬疑", null, 6, 1),
        7L to Category(7, "喜剧", null, 7, 1)
    )

    val recommendDramas = listOf(
        Drama(
            id = 1,
            title = "重生之都市修仙",
            coverUrl = "https://picsum.photos/seed/drama1/400/600",
            description = "都市青年意外获得修仙传承,从此走上人生巅峰。",
            categoryId = 1,
            tags = "重生,修仙,都市,爽文",
            totalEpisodes = 20,
            playCount = 1280000,
            likeCount = 89000,
            collectCount = 45000,
            status = 1,
            isFree = 1,
            price = "0",
            category = categories[1]
        ),
        Drama(
            id = 2,
            title = "顾少的掌心宠",
            coverUrl = "https://picsum.photos/seed/drama2/400/600",
            description = "她是落魄千金,他是冷酷总裁。一场意外让两人纠缠在一起。",
            categoryId = 2,
            tags = "甜宠,总裁,契约婚姻",
            totalEpisodes = 15,
            playCount = 890000,
            likeCount = 67000,
            collectCount = 32000,
            status = 1,
            isFree = 1,
            price = "0",
            category = categories[2]
        ),
        Drama(
            id = 3,
            title = "千金归来复仇记",
            coverUrl = "https://picsum.photos/seed/drama3/400/600",
            description = "前世被害惨死,重生归来誓要报仇雪恨。",
            categoryId = 3,
            tags = "重生,复仇,千金,爽文",
            totalEpisodes = 25,
            playCount = 2100000,
            likeCount = 156000,
            collectCount = 89000,
            status = 1,
            isFree = 1,
            price = "0",
            category = categories[3]
        ),
        Drama(
            id = 4,
            title = "穿越古代当王妃",
            coverUrl = "https://picsum.photos/seed/drama4/400/600",
            description = "现代白领意外穿越到古代,成为不受宠的王妃。",
            categoryId = 4,
            tags = "穿越,古代,王妃,逆袭",
            totalEpisodes = 18,
            playCount = 670000,
            likeCount = 45000,
            collectCount = 21000,
            status = 1,
            isFree = 1,
            price = "0",
            category = categories[4]
        ),
        Drama(
            id = 5,
            title = "锦绣山河录",
            coverUrl = "https://picsum.photos/seed/drama5/400/600",
            description = "乱世之中,一个弱女子如何凭借智慧与勇气,守护家国天下。",
            categoryId = 5,
            tags = "古装,权谋,女性,大女主",
            totalEpisodes = 30,
            playCount = 1800000,
            likeCount = 123000,
            collectCount = 67000,
            status = 1,
            isFree = 1,
            price = "0",
            category = categories[5]
        ),
        Drama(
            id = 6,
            title = "午夜诡事录",
            coverUrl = "https://picsum.photos/seed/drama6/400/600",
            description = "每到午夜十二点,诡异的事情接连发生。",
            categoryId = 6,
            tags = "悬疑,推理,惊悚",
            totalEpisodes = 12,
            playCount = 560000,
            likeCount = 34000,
            collectCount = 18000,
            status = 1,
            isFree = 1,
            price = "0",
            category = categories[6]
        ),
        Drama(
            id = 7,
            title = "我家大佬太搞笑",
            coverUrl = "https://picsum.photos/seed/drama7/400/600",
            description = "社恐少女遇上沙雕大佬,两人碰撞出无限笑料。",
            categoryId = 7,
            tags = "喜剧,搞笑,日常",
            totalEpisodes = 10,
            playCount = 980000,
            likeCount = 78000,
            collectCount = 41000,
            status = 1,
            isFree = 1,
            price = "0",
            category = categories[7]
        ),
        Drama(
            id = 8,
            title = "隐龙在世",
            coverUrl = "https://picsum.photos/seed/drama8/400/600",
            description = "他本是隐世高手,为寻找失踪的妹妹重返都市。",
            categoryId = 1,
            tags = "都市,高手,热血,爽文",
            totalEpisodes = 22,
            playCount = 1500000,
            likeCount = 102000,
            collectCount = 56000,
            status = 1,
            isFree = 1,
            price = "0",
            category = categories[1]
        )
    )

    val followingDramas = listOf(
        Drama(
            id = 101,
            title = "霸总的替身新娘",
            coverUrl = "https://picsum.photos/seed/drama101/400/600",
            description = "替嫁新娘竟是隐藏千金,看她如何反转命运。",
            categoryId = 2,
            tags = "甜宠,替嫁,反转",
            totalEpisodes = 16,
            playCount = 750000,
            likeCount = 56000,
            collectCount = 28000,
            status = 1,
            isFree = 1,
            price = "0",
            category = categories[2]
        ),
        Drama(
            id = 102,
            title = "重生千金不好惹",
            coverUrl = "https://picsum.photos/seed/drama102/400/600",
            description = "重生归来,她不再是那个任人欺凌的软柿子。",
            categoryId = 3,
            tags = "重生,复仇,爽文",
            totalEpisodes = 20,
            playCount = 1300000,
            likeCount = 95000,
            collectCount = 52000,
            status = 1,
            isFree = 1,
            price = "0",
            category = categories[3]
        ),
        Drama(
            id = 103,
            title = "穿越之医妃倾天下",
            coverUrl = "https://picsum.photos/seed/drama103/400/600",
            description = "现代神医穿越古代,用医术征服天下。",
            categoryId = 4,
            tags = "穿越,医术,古代",
            totalEpisodes = 24,
            playCount = 920000,
            likeCount = 71000,
            collectCount = 38000,
            status = 1,
            isFree = 1,
            price = "0",
            category = categories[4]
        )
    )
}
