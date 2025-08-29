<template>
    <view class="detail-container">
        <!-- 顶部封面区域 -->
        <view class="header-section">
            <view class="cover-container">
                <image :src="party.banner" mode="aspectFill" class="cover-image"></image>
                <view class="cover-overlay">
                    <view class="back-button" @click="goBack">
                        <uni-icons type="left" color="#fff" size="20"></uni-icons>
                    </view>
                    <view class="cover-content">
                        <text class="party-title">{{ party.name || '活动详情' }}</text>
                        <view class="party-meta">
                            <view class="meta-item">
                                <uni-icons type="calendar" color="rgba(255,255,255,0.8)" size="14"></uni-icons>
                                <text class="meta-text">{{ formatTimestamp(party.start_time) }}</text>
                            </view>
                            <view class="meta-item">
                                <uni-icons type="person" color="rgba(255,255,255,0.8)" size="14"></uni-icons>
                                <text class="meta-text">{{ party?.participants?.length || 0 }}人参与</text>
                            </view>
                        </view>
                    </view>
                </view>
            </view>
        </view>

        <!-- 主理人信息卡片 -->
        <view class="content-section">
            <view class="organizer-card">
                <view class="card-header">
                    <view class="organizer-info">
                        <image :src="party?.owner?.avatar || '/static/avatar.png'" class="organizer-avatar"></image>
                        <view class="organizer-details">
                            <text class="organizer-name">{{ party?.owner?.name || '主理人' }}</text>
                            <text class="organizer-bio">{{ party?.owner?.bio || '活动发起者' }}</text>
                        </view>
                    </view>
                    <view class="organizer-badge">
                        <text class="badge-text">主理人</text>
                    </view>
                </view>
            </view>

            <!-- 活动描述 -->
            <view class="description-card">
                <view class="card-title">
                    <uni-icons type="info" color="#667eea" size="16"></uni-icons>
                    <text class="title-text">活动介绍</text>
                </view>
                <text class="description-text">{{ party.description || '暂无详细介绍，期待与你一起创造美好回忆！' }}</text>
            </view>

            <!-- 时间信息 -->
            <view class="time-card">
                <view class="card-title">
                    <uni-icons type="calendar" color="#667eea" size="16"></uni-icons>
                    <text class="title-text">活动时间</text>
                </view>
                <view class="time-range">
                    <view class="time-item">
                        <text class="time-label">开始时间</text>
                        <text class="time-value">{{ formatTimestamp(party.start_time) }}</text>
                    </view>
                    <view class="time-divider"></view>
                    <view class="time-item">
                        <text class="time-label">结束时间</text>
                        <text class="time-value">{{ formatTimestamp(party.end_time) }}</text>
                    </view>
                </view>
            </view>

            <!-- 参与者 -->
            <view class="participants-card" v-if="party.participants && party.participants.length > 0">
                <view class="card-title">
                    <uni-icons type="person-filled" color="#667eea" size="16"></uni-icons>
                    <text class="title-text">参与搭子 ({{ party.participants.length }})</text>
                </view>
                <view class="participants-grid">
                    <view 
                        v-for="(participant, index) in party.participants" 
                        :key="participant.id"
                        class="participant-item"
                        :class="{ 'current-user': user && user.id && participant.user_id == user.id }"
                    >
                        <image :src="participant.avatar || '/static/avatar.png'" class="participant-avatar"></image>
                        <text class="participant-name">{{ participant.name || '用户' + (index + 1) }}</text>
                        <view v-if="user && user.id && participant.user_id == user.id" class="current-badge">
                            <text class="badge-text">我</text>
                        </view>
                    </view>
                </view>
            </view>
        </view>

        <!-- 底部操作按钮 -->
        <view class="action-section">
            <view class="join-button-container">
                <button 
                    class="join-button" 
                    :class="{ 'joined': joined }"
                    @click="joinParty" 
                    :disabled="joined"
                >
                    <uni-icons v-if="joined" type="checkmarkempty" color="#fff" size="18"></uni-icons>
                    <text class="button-text">{{ joined ? '已加入活动' : '搭一个' }}</text>
                </button>
            </view>
        </view>
    </view>
</template>

<script>
    import { mapState } from 'vuex'
	import { api } from '@/api/api'
	export default {
        data() {
            return {
                party_id: 0,
                party: {},
                joined: false
            }
        },
		computed: {
			...mapState(['user']),
			hasLogin() {
				const token = uni.getStorageSync('access_token');
				return token && token !== 'undefined' && token !== 'null' && token !== '';
			}
		},
        onLoad(options) {
            if (options.id) {
                this.party_id = options.id
                this.initPage()
            } else {
                uni.showToast({
                    title: '缺少活动ID',
                    icon: 'none'
                })
            }
        },
        methods: {
			goBack() {
				uni.navigateBack({
					delta: 1
				});
			},
			async initPage() {
				// 先确保用户信息已加载
				if (this.hasLogin && (!this.user || !this.user.id)) {
					try {
						await this.$store.dispatch('fetchUser')
					} catch (error) {
						console.log('获取用户信息失败:', error)
					}
				}
				this.loadPartyDetail()
			},
            loadPartyDetail() {
                api.getParty(this.party_id).then(res => {
                    this.party = res.data.party
                    
                    // 检查当前用户是否已加入活动
                    this.joined = false
                    
                    // 获取参与者头像信息
                    if (this.party.participants && this.party.participants.length > 0) {
                        this.participants = []
                        
                        // 使用箭头函数保持this指向，或者先保存this引用
                        const self = this
                        
                        this.party.participants.forEach(participant => {
                            // 检查当前用户是否在参与者列表中
                            if (self.user && self.user.id && participant.user_id == self.user.id) {
                                self.joined = true
                            }
                        })
                    }
                })
            },
            // 转换时间戳
			formatTimestamp(timestamp) {
				const date = new Date(timestamp*1000)
				return `${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`
			},

            joinParty() {
                api.joinParty(this.party_id).then(res => {
                    uni.showToast({
                        title: '成功',
                        icon: 'success'
                    })
                    this.loadPartyDetail()
                }).catch(err => {
                    uni.showToast({
                        title: '失败',
                        icon: 'none'
                    })
                })
            }
        }
    }
</script>
<style lang="scss">
page {
	background: linear-gradient(180deg, #f8f9ff 0%, #fff 100%);
}

.detail-container {
	min-height: 100vh;
	background: transparent;
}

/* 顶部封面区域 */
.header-section {
	position: relative;
	margin-bottom: 20rpx;
}

.cover-container {
	position: relative;
	width: 100%;
	height: 500rpx;
	overflow: hidden;
}

.cover-image {
	width: 100%;
	height: 100%;
	object-fit: cover;
}

.cover-overlay {
	position: absolute;
	top: 0;
	left: 0;
	right: 0;
	bottom: 0;
	background: linear-gradient(
		180deg, 
		rgba(0, 0, 0, 0.3) 0%, 
		rgba(0, 0, 0, 0.1) 50%, 
		rgba(0, 0, 0, 0.7) 100%
	);
	display: flex;
	flex-direction: column;
	justify-content: space-between;
	padding: 40rpx 30rpx 50rpx;
}

.back-button {
	width: 60rpx;
	height: 60rpx;
	background: rgba(0, 0, 0, 0.3);
	border-radius: 50%;
	display: flex;
	align-items: center;
	justify-content: center;
	backdrop-filter: blur(10rpx);
	-webkit-backdrop-filter: blur(10rpx);
	border: 1rpx solid rgba(255, 255, 255, 0.2);
	cursor: pointer;
	transition: all 0.3s ease;
	
	&:active {
		transform: scale(0.95);
		background: rgba(0, 0, 0, 0.5);
	}
}

.cover-content {
	display: flex;
	flex-direction: column;
	gap: 20rpx;
}

.party-title {
	font-size: 48rpx;
	font-weight: 700;
	color: #fff;
	text-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.5);
	line-height: 1.2;
}

.party-meta {
	display: flex;
	gap: 30rpx;
}

.meta-item {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.meta-text {
	font-size: 24rpx;
	color: rgba(255, 255, 255, 0.9);
	text-shadow: 0 1rpx 4rpx rgba(0, 0, 0, 0.3);
}

/* 内容区域 */
.content-section {
	padding: 0 30rpx;
	margin-bottom: 160rpx;
}

/* 主理人卡片 */
.organizer-card {
	background: #fff;
	border-radius: 24rpx;
	padding: 30rpx;
	margin-bottom: 20rpx;
	box-shadow: 0 8rpx 32rpx rgba(102, 126, 234, 0.1);
	border: 1rpx solid rgba(102, 126, 234, 0.05);
}

.card-header {
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.organizer-info {
	display: flex;
	align-items: center;
	gap: 20rpx;
	flex: 1;
}

.organizer-avatar {
	width: 80rpx;
	height: 80rpx;
	border-radius: 50%;
	border: 3rpx solid rgba(102, 126, 234, 0.1);
}

.organizer-details {
	display: flex;
	flex-direction: column;
	gap: 8rpx;
}

.organizer-name {
	font-size: 32rpx;
	font-weight: 600;
	color: #333;
}

.organizer-bio {
	font-size: 24rpx;
	color: #999;
}

.organizer-badge {
	background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
	border-radius: 40rpx;
	padding: 12rpx 20rpx;
}

.badge-text {
	font-size: 22rpx;
	color: #fff;
	font-weight: 500;
}

/* 通用卡片样式 */
.description-card,
.time-card,
.participants-card {
	background: #fff;
	border-radius: 24rpx;
	padding: 30rpx;
	margin-bottom: 20rpx;
	box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.06);
	border: 1rpx solid rgba(102, 126, 234, 0.05);
}

.card-title {
	display: flex;
	align-items: center;
	gap: 12rpx;
	margin-bottom: 24rpx;
}

.title-text {
	font-size: 28rpx;
	font-weight: 600;
	color: #333;
}

/* 描述卡片 */
.description-text {
	font-size: 28rpx;
	color: #666;
	line-height: 1.6;
}

/* 时间卡片 */
.time-range {
	display: flex;
	align-items: center;
	gap: 30rpx;
}

.time-item {
	flex: 1;
	display: flex;
	flex-direction: column;
	gap: 12rpx;
}

.time-label {
	font-size: 24rpx;
	color: #999;
}

.time-value {
	font-size: 28rpx;
	font-weight: 600;
	color: #333;
}

.time-divider {
	width: 2rpx;
	height: 60rpx;
	background: linear-gradient(180deg, transparent 0%, #667eea 50%, transparent 100%);
}

/* 参与者卡片 */
.participants-grid {
	display: grid;
	grid-template-columns: repeat(auto-fill, minmax(120rpx, 1fr));
	gap: 20rpx;
}

.participant-item {
	position: relative;
	display: flex;
	flex-direction: column;
	align-items: center;
	gap: 12rpx;
	padding: 20rpx 10rpx;
	background: linear-gradient(135deg, #f8f9ff 0%, #fff 100%);
	border-radius: 20rpx;
	border: 2rpx solid transparent;
	transition: all 0.3s ease;
	
	&.current-user {
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		box-shadow: 0 8rpx 24rpx rgba(102, 126, 234, 0.3);
		
		.participant-name {
			color: #fff;
			font-weight: 600;
		}
		
		.participant-avatar {
			border-color: rgba(255, 255, 255, 0.3);
		}
	}
}

.participant-avatar {
	width: 60rpx;
	height: 60rpx;
	border-radius: 50%;
	border: 2rpx solid rgba(102, 126, 234, 0.1);
}

.participant-name {
	font-size: 22rpx;
	color: #666;
	text-align: center;
	max-width: 100%;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.current-badge {
	position: absolute;
	top: -5rpx;
	right: -5rpx;
	background: #ff6b6b;
	border-radius: 50%;
	padding: 8rpx;
	
	.badge-text {
		font-size: 18rpx;
		color: #fff;
		font-weight: 600;
	}
}

/* 底部操作区域 */
.action-section {
	position: fixed;
	bottom: 0;
	left: 0;
	right: 0;
	background: linear-gradient(180deg, transparent 0%, rgba(255, 255, 255, 0.95) 20%, #fff 100%);
	backdrop-filter: blur(20rpx);
	-webkit-backdrop-filter: blur(20rpx);
	padding: 30rpx;
	padding-bottom: calc(30rpx + env(safe-area-inset-bottom));
}

.join-button-container {
	width: 100%;
}

.join-button {
	width: 100%;
	height: 88rpx;
	background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
	border-radius: 44rpx;
	border: none;
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 12rpx;
	cursor: pointer;
	transition: all 0.3s ease;
	box-shadow: 0 8rpx 32rpx rgba(102, 126, 234, 0.4);
	
	&:active {
		transform: translateY(2rpx);
		box-shadow: 0 4rpx 16rpx rgba(102, 126, 234, 0.3);
	}
	
	&.joined {
		background: linear-gradient(135deg, #28a745 0%, #20c997 100%);
		box-shadow: 0 8rpx 32rpx rgba(40, 167, 69, 0.3);
		
		&:active {
			box-shadow: 0 4rpx 16rpx rgba(40, 167, 69, 0.2);
		}
	}
}

.button-text {
	font-size: 32rpx;
	color: #fff;
	font-weight: 600;
	text-shadow: 0 1rpx 2rpx rgba(0, 0, 0, 0.2);
}
</style>