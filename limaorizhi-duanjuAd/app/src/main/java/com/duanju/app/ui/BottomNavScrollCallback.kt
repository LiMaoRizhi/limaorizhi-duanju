package com.duanju.app.ui

/**
 * 底部导航栏滑动隐藏/显示回调接口
 *
 * Fragment 中的 RecyclerView 通过此接口通知 Activity 滚动事件，
 * Activity 根据滚动方向决定隐藏或显示底部导航栏（X/Twitter 风格）。
 *
 * @param dy 滚动增量（正值=向下滑动/内容上移，负值=向上滑动/内容下移）
 * @param atTop 内容是否已滚动到顶部
 */
interface BottomNavScrollCallback {
    fun onContentScrolled(dy: Int, atTop: Boolean)
}
