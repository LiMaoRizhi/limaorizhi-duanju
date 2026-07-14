// 统一响应
export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
}

export interface PageData<T> {
  list: T[]
  total: number
  page: number
  size: number
}

// 用户
export interface User {
  id: number
  username: string
  email: string | null
  nickname: string
  avatar: string
  phone: string | null
  gender: 0 | 1 | 2
  status: 0 | 1
  vip_expire_time: string | null
  diamonds: number
  created_at: string
  updated_at: string
}

export interface AdminUserCreateDTO {
  email: string
  password: string
  nickname?: string
  phone?: string
  gender?: 0 | 1 | 2
  status?: 0 | 1
}

export interface AdminUserUpdateDTO {
  nickname?: string
  avatar?: string
  phone?: string
  gender?: 0 | 1 | 2
  status?: 0 | 1
  password?: string
}

// 分类
export interface Category {
  id: number
  name: string
  icon: string
  sort_order: number
  status: 0 | 1
  created_at: string
}

export interface CategoryDTO {
  name: string
  icon?: string
  sort_order?: number
  status?: 0 | 1
}

// 短剧
export interface Drama {
  id: number
  title: string
  cover_url: string
  description: string
  category_id: number | null
  tags: string
  total_episodes: number
  play_count: number
  like_count: number
  collect_count: number
  status: 0 | 1 | 2
  is_free: 0 | 1
  price: string
  created_at: string
  updated_at: string
  category?: Category | null
  episodes?: Episode[]
}

export interface DramaQuery {
  page?: number
  size?: number
  title?: string
  category_id?: number
  status?: 0 | 1 | 2
}

export interface DramaCreateDTO {
  title: string
  cover_url?: string
  description?: string
  category_id?: number | null
  tags?: string
  total_episodes?: number
  status?: 0 | 1 | 2
  is_free?: 0 | 1
  price?: string
}

export interface DramaUpdateDTO {
  title?: string
  cover_url?: string
  description?: string
  category_id?: number | null
  tags?: string
  total_episodes?: number
  status?: 0 | 1 | 2
  is_free?: 0 | 1
  price?: string
}

export interface PublishEpisodeDTO {
  episode_no: number
  title?: string
  video_url: string
  duration?: number
  is_free?: 0 | 1
}

export interface DramaPublishDTO {
  title: string
  cover_url?: string
  description?: string
  category_id?: number | null
  tags?: string
  total_episodes?: number
  is_free?: 0 | 1
  price?: string
  episodes: PublishEpisodeDTO[]
}

// 集数
export interface Episode {
  id: number
  drama_id: number
  episode_no: number
  title: string
  video_url: string
  duration: number
  is_free: 0 | 1
  sort_order: number
  created_at: string
}

export interface EpisodeCreateDTO {
  drama_id: number
  episode_no: number
  title?: string
  video_url?: string
  duration?: number
  is_free?: 0 | 1
}

// EpisodeUpdateDTO 修改集数（全可选指针，支持部分更新，不含 drama_id）
// 与后端 dto.EpisodeUpdateDTO 结构对齐
export interface EpisodeUpdateDTO {
  episode_no?: number
  title?: string
  video_url?: string
  duration?: number
  is_free?: 0 | 1
}

// 媒体
export interface Media {
  id: number
  filename: string
  original_name: string
  url: string
  type: 'image' | 'video'
  size: number
  mime_type: string
  sub_dir: string
  created_at: string
}

export interface UploadResult {
  url: string
  filename: string
  size: number
  mime_type: string
  original_name: string
  media_id: number
}

// 登录
export interface LoginResult {
  token: string
  username: string
  role: string
}

// 统计数据
export interface Stats {
  user_count: number
  drama_count: number
  category_count: number
  episode_count: number
  media_count: number
  appeal_count: number
  pending_appeal: number
  published_drama: number
  total_play_count: number
  total_like_count: number
  total_collect_count: number
  new_user_today: number
  new_user_this_week: number
  vip_user_count: number
  order_count: number
  paid_order_count: number
  total_revenue: string
}

// 用户详情（含活动统计）
export interface UserDetail extends User {
  like_count: number
  collect_count: number
  history_count: number
  follow_count: number
  fans_count: number
  appeal_count: number
}

// 申诉
export interface Appeal {
  id: number
  user_id: number
  type: string
  content: string
  contact: string
  status: number
  reply: string
  created_at: string
  updated_at: string
  user?: User | null
}

export interface AppealUpdateDTO {
  status: number
  reply?: string
}

// VIP 套餐
export interface VIPPlan {
  id: number
  name: string
  description: string
  price: string
  original_price: string
  duration: number
  duration_type: 'day' | 'month' | 'year'
  sort_order: number
  status: 0 | 1
  created_at: string
  updated_at: string
}

export interface VIPPlanDTO {
  name: string
  description?: string
  price: string
  original_price?: string
  duration: number
  duration_type: 'day' | 'month' | 'year'
  sort_order?: number
  status?: 0 | 1
}

export interface VIPPlanUpdateDTO {
  name?: string
  description?: string
  price?: string
  original_price?: string
  duration?: number
  duration_type?: 'day' | 'month' | 'year'
  sort_order?: number
  status?: 0 | 1
}

// 订单
export interface Order {
  order_no: string
  user_id: number
  subject_type: 'vip' | 'drama'
  subject_id: number
  subject_name: string
  amount: string
  pay_method: string
  status: 0 | 1 | 2 | 3
  alipay_trade_no: string
  paid_at: string | null
  created_at: string
  updated_at: string
  user?: User | null
}

export interface OrderQuery {
  page?: number
  size?: number
  status?: number
  subject_type?: string
  order_no?: string
}

// 系统配置
export interface SystemConfig {
  id: number
  key: string
  value: string
  remark: string
  updated_at: string
}

export interface SystemConfigUpdateDTO {
  key: string
  value: string
}

// 钻石变动记录
export interface DiamondTransaction {
  id: number
  user_id: number
  amount: number
  type: string // checkin/vip/drama/admin
  remark: string
  ref_id: number
  created_at: string
  user?: User | null
}

export interface DiamondTransactionQuery {
  page?: number
  size?: number
  type?: string
  user_id?: number
}

export interface AdminDiamondAdjustDTO {
  amount: number
  remark: string
}
