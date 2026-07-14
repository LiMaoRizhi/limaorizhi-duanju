package com.duanju.app.ui.home

import androidx.fragment.app.Fragment
import androidx.viewpager2.adapter.FragmentStateAdapter

/**
 * 首页 ViewPager2 适配器
 *
 * 仅承载首页的两个内容 Tab：
 * - 页面0: 推荐 Feed（默认页）
 * - 页面1: 关注 Feed
 *
 * "我的"是独立 Activity（ProfileActivity），不在此 ViewPager 内，
 * 通过点击首页顶部头像进入。
 */
class HomePagerAdapter(fragment: Fragment) : FragmentStateAdapter(fragment) {

    override fun getItemCount(): Int = 2

    override fun createFragment(position: Int): Fragment {
        return when (position) {
            0 -> RecommendFragment()
            else -> FollowingFragment()
        }
    }
}
