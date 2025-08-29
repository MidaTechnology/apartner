<template>
    <view class="container">
        <!-- 头部搜索区域 -->
        <view class="header-section">
            <view class="search-bar">
                <uni-icons type="search" color="#999" size="18"></uni-icons>
                <input 
                    class="search-input" 
                    placeholder="搜索活动..." 
                    v-model="searchKeyword"
                    @input="onSearch"
                />
            </view>
        </view>
        
        <!-- 活动列表 -->
                <view class="party-list" v-if="filteredParties && filteredParties.length > 0">
            <block v-for="(party, index) in filteredParties" :key="party.id || party.party_id || party._id || index">
                <view class="party-card" @click="goDetail(party.id || party.party_id || party._id || index)">
                    <!-- 活动横幅 -->
                    <view class="party-banner">
                        <image 
                            class="banner-image" 
                            :src="party.banner || '/static/banner.png'"
                            mode="aspectFill"
                        />
                        <view class="banner-overlay">
                            <view class="party-status" :class="getPartyStatus(party)">
                                <text class="status-text">{{ getPartyStatusText(party) }}</text>
                            </view>
                        </view>
                    </view>
                    
                    <!-- 活动信息 -->
                    <view class="party-content">
                        <view class="party-header">
                            <text class="party-title">{{ party.name }}</text>
                            <view class="participant-count">
                                <uni-icons type="person" color="#666" size="14"></uni-icons>
                                <text class="count-text">{{ party.participants?.length || 0 }}人</text>
                            </view>
                        </view>
                        
                        <view class="party-description">
                            <text class="description-text">{{ party.description || '暂无详细信息' }}</text>
                        </view>
                        
                        <view class="party-meta">
                            <view class="meta-item">
                                <uni-icons type="calendar" color="#007aff" size="16"></uni-icons>
                                <text class="meta-text">{{ formatDateTime(party.start_time) }}</text>
                            </view>
                        </view>
                        
                        <view class="party-footer">
                            <view class="organizer-info">
                                <image 
                                    class="organizer-avatar" 
                                    :src="party.owner?.avatar || '/static/avatar.png'"
                                    mode="aspectFill"
                                />
                                <text class="organizer-name">{{ party.owner?.name || '主理人' }}</text>
                            </view>
                            <view class="join-button">
                                <text class="join-text">加入活动</text>
                                <uni-icons type="forward" color="#007aff" size="16"></uni-icons>
                            </view>
                        </view>
                    </view>
                </view>
                
                <!-- #ifdef APP-PLUS -->
                <view class="ad-view" v-if="(index > 0 && (index+1) % 10 == 0)">
                    <ad :adpid="adpid" @error="aderror"></ad>
                </view>
                <!-- #endif -->
            </block>
        </view>
        
        <!-- 空状态 -->
        <view class="no-data" v-else>
            <uni-icons type="search" color="#ccc" size="64"></uni-icons>
            <text class="no-data-title">暂无可加入的活动</text>
            <text class="no-data-subtitle">试试下拉刷新或其他搜索关键词吧</text>
            <button class="refresh-button" @click="refreshParties" :disabled="refreshing">
                <text class="refresh-text">{{ refreshing ? '刷新中...' : '手动刷新' }}</text>
            </button>
        </view>
    </view>
</template>

<script>
	import { api } from  '@/api/api'

	export default {
		data() {
			return {
				banner: {},
				parties: [],
				searchKeyword: '',
				last_id: '',
				reload: false,
				status: 'more',
				loading: false, // 加载状态
				refreshing: false, // 刷新状态
				adpid: '',
				contentText: {
					contentdown: '上拉加载更多',
					contentrefresh: '加载中',
					contentnomore: '没有更多'
				}
			};
		},
		
		computed: {
			// 过滤后的活动列表
			filteredParties() {
				if (!this.searchKeyword) {
					return this.parties;
				}
				return this.parties.filter(party => {
					return party.name.toLowerCase().includes(this.searchKeyword.toLowerCase()) ||
						   (party.description && party.description.toLowerCase().includes(this.searchKeyword.toLowerCase()));
				});
			}
		},
		
		onShow() {
            this.loadParties();
		},
		
		// 下拉刷新
		onPullDownRefresh() {
			console.log('触发下拉刷新');
			this.refreshParties();
		},
		
		// 上拉加载更多
		onReachBottom() {
			console.log('触发上拉加载更多');
			// 这里可以实现分页加载
			this.loadMoreParties();
		},
		
        methods: {
			// 刷新活动列表（下拉刷新）
			async refreshParties() {
				if (this.refreshing) return; // 防止重复刷新
				
				this.refreshing = true;
				try {
					console.log('开始刷新活动列表');
					// 重置搜索关键词
					this.searchKeyword = '';
					// 重新加载活动（不显示loading，因为有下拉刷新动画）
					await this.loadParties(false);
					
					uni.showToast({
						title: '刷新成功',
						icon: 'success',
						duration: 1500
					});
				} catch (error) {
					console.error('刷新活动失败:', error);
					uni.showToast({
						title: '刷新失败，请重试',
						icon: 'none'
					});
				} finally {
					this.refreshing = false;
					// 停止下拉刷新动画
					uni.stopPullDownRefresh();
				}
			},
			
			// 加载更多活动（上拉加载）
			async loadMoreParties() {
				try {
					// 这里可以实现分页逻辑
					// 由于当前API可能不支持分页，暂时只显示提示
					console.log('加载更多活动');
					
					// 模拟加载延迟
					setTimeout(() => {
						uni.showToast({
							title: '已加载全部活动',
							icon: 'none'
						});
					}, 500);
				} catch (error) {
					console.error('加载更多失败:', error);
					uni.showToast({
						title: '加载失败',
						icon: 'none'
					});
				}
			},
			
			// 加载活动列表
			async loadParties(showLoading = true) {
				if (this.loading) return; // 防止重复加载
				
				this.loading = true;
				try {
					if (showLoading) {
						uni.showLoading({ title: '加载中...' });
					}
					
					const res = await api.findParty();
					this.parties = res.data.parties || [];
					console.log('加载的活动数据:', this.parties);
					
					// 检查第一个活动的数据结构
					if (this.parties.length > 0) {
						console.log('第一个活动的数据结构:', this.parties[0]);
					}
					
					// 如果没有活动数据，显示提示
					if (this.parties.length === 0) {
						console.log('暂无活动数据');
					}
					
				} catch (error) {
					console.error('加载活动失败:', error);
					uni.showToast({
						title: '加载失败，请重试',
						icon: 'none'
					});
				} finally {
					this.loading = false;
					if (showLoading) {
						uni.hideLoading();
					}
				}
			},
			
			// 搜索功能
			onSearch() {
				// 实时搜索，通过计算属性filteredParties实现
			},
			
			// 跳转到活动详情
			goDetail(partyId) {
				console.log('goDetail 调用，原始 partyId:', partyId);
				
				// 尝试多种可能的 ID 字段
				let actualId = partyId;
				if (!actualId && typeof partyId === 'object') {
					actualId = partyId.id || partyId.party_id || partyId._id;
				}
				
				console.log('处理后的 actualId:', actualId);
				
				// 验证 ID 是否有效
				if (!actualId || actualId === 'undefined' || actualId === 'null') {
					console.error('partyId 无效:', actualId);
					uni.showToast({
						title: '活动信息错误',
						icon: 'none'
					});
					return;
				}
				
				const targetUrl = `/pages/party/detail?id=${actualId}`;
				console.log('即将跳转到:', targetUrl);
				
				uni.navigateTo({
					url: targetUrl
				});
			},
			
			// 获取活动状态
			getPartyStatus(party) {
				const now = Date.now() / 1000;
				const startTime = party.start_time;
				const endTime = party.end_time;
				
				if (now < startTime) {
					return 'upcoming';
				} else if (endTime && now > endTime) {
					return 'ended';
				} else {
					return 'ongoing';
				}
			},
			
			// 获取活动状态文本
			getPartyStatusText(party) {
				const status = this.getPartyStatus(party);
				switch (status) {
					case 'upcoming':
						return '即将开始';
					case 'ongoing':
						return '进行中';
					case 'ended':
						return '已结束';
					default:
						return '';
				}
			},
			
            // 转换时间戳为日期
			formatTimestamp(timestamp) {
				const date = new Date(timestamp*1000)
				return `${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`
			},
			
			// 转换时间戳为详细日期时间
			formatDateTime(timestamp) {
				const date = new Date(timestamp*1000)
				const now = new Date()
				const diffTime = date.getTime() - now.getTime()
				const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))
				
				if (diffDays === 0) {
					return '今天 ' + date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
				} else if (diffDays === 1) {
					return '明天 ' + date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
				} else if (diffDays > 0 && diffDays <= 7) {
					const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
					return weekdays[date.getDay()] + ' ' + date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
				} else {
					const year = date.getFullYear()
					const month = String(date.getMonth() + 1).padStart(2, '0')
					const day = String(date.getDate()).padStart(2, '0')
					const hours = String(date.getHours()).padStart(2, '0')
					const minutes = String(date.getMinutes()).padStart(2, '0')
					return `${month}-${day} ${hours}:${minutes}`
				}
			},
		}
	};
</script>

<style lang="scss" scoped>
	.container {
		background: linear-gradient(180deg, #f8f9fa 0%, #e9ecef 100%);
		min-height: 100vh;
	}
	
	.header-section {
		background-color: #fff;
		padding: 20rpx;
		box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.05);
		
		.search-bar {
			display: flex;
			align-items: center;
			background-color: #f8f9fa;
			border-radius: 25rpx;
			padding: 16rpx 24rpx;
			gap: 12rpx;
			
			.search-input {
				flex: 1;
				font-size: 28rpx;
				color: #333;
				
				&::placeholder {
					color: #999;
				}
			}
		}
	}
	
	.party-list {
		padding: 20rpx;
	}
	
	.party-card {
		background-color: #fff;
		border-radius: 20rpx;
		margin-bottom: 24rpx;
		overflow: hidden;
		box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.08);
		transition: transform 0.3s ease, box-shadow 0.3s ease;
		
		&:active {
			transform: translateY(2rpx);
			box-shadow: 0 2rpx 10rpx rgba(0, 0, 0, 0.1);
		}
	}
	
	.party-banner {
		position: relative;
		height: 300rpx;
		overflow: hidden;
		
		.banner-image {
			width: 100%;
			height: 100%;
			object-fit: cover;
		}
		
		.banner-overlay {
			position: absolute;
			top: 0;
			left: 0;
			right: 0;
			bottom: 0;
			background: linear-gradient(180deg, transparent 0%, rgba(0, 0, 0, 0.3) 100%);
			display: flex;
			align-items: flex-start;
			justify-content: flex-end;
			padding: 20rpx;
		}
		
		.party-status {
			padding: 8rpx 16rpx;
			border-radius: 20rpx;
			backdrop-filter: blur(10rpx);
			
			&.upcoming {
				background-color: rgba(0, 122, 255, 0.9);
			}
			
			&.ongoing {
				background-color: rgba(40, 167, 69, 0.9);
			}
			
			&.ended {
				background-color: rgba(108, 117, 125, 0.9);
			}
			
			.status-text {
				color: #fff;
				font-size: 22rpx;
				font-weight: 500;
			}
		}
	}
	
	.party-content {
		padding: 24rpx;
	}
	
	.party-header {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		margin-bottom: 16rpx;
		
		.party-title {
			font-size: 32rpx;
			font-weight: 600;
			color: #333;
			flex: 1;
			margin-right: 20rpx;
			line-height: 1.4;
		}
		
		.participant-count {
			display: flex;
			align-items: center;
			gap: 6rpx;
			background-color: #f8f9fa;
			padding: 6rpx 12rpx;
			border-radius: 12rpx;
			
			.count-text {
				font-size: 22rpx;
				color: #666;
			}
		}
	}
	
	.party-description {
		margin-bottom: 20rpx;
		
		.description-text {
			color: #666;
			font-size: 26rpx;
			line-height: 1.5;
			display: -webkit-box;
			-webkit-box-orient: vertical;
			-webkit-line-clamp: 2;
			line-clamp: 2;
			overflow: hidden;
		}
	}
	
	.party-meta {
		margin-bottom: 20rpx;
		
		.meta-item {
			display: flex;
			align-items: center;
			margin-bottom: 12rpx;
			gap: 8rpx;
			
			&:last-child {
				margin-bottom: 0;
			}
			
			.meta-text {
				font-size: 24rpx;
				color: #666;
			}
		}
	}
	
	.party-footer {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding-top: 20rpx;
		border-top: 1rpx solid #f0f0f0;
		
		.organizer-info {
			display: flex;
			align-items: center;
			gap: 12rpx;
			
			.organizer-avatar {
				width: 48rpx;
				height: 48rpx;
				border-radius: 50%;
				border: 2rpx solid #fff;
				box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.1);
			}
			
			.organizer-name {
				font-size: 24rpx;
				color: #666;
			}
		}
		
		.join-button {
			display: flex;
			align-items: center;
			gap: 6rpx;
			padding: 8rpx 16rpx;
			background-color: #e8f4ff;
			border-radius: 20rpx;
			
			.join-text {
				font-size: 24rpx;
				color: #007aff;
				font-weight: 500;
			}
		}
	}
	
	.no-data {
		text-align: center;
		padding: 120rpx 40rpx;
		
		.no-data-title {
			display: block;
			font-size: 32rpx;
			color: #999;
			margin: 24rpx 0 12rpx;
			font-weight: 500;
		}
		
		.no-data-subtitle {
			font-size: 26rpx;
			color: #ccc;
			margin-bottom: 40rpx;
		}
		
		.refresh-button {
			background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
			color: #fff;
			border: none;
			border-radius: 30rpx;
			padding: 16rpx 40rpx;
			font-size: 28rpx;
			transition: all 0.3s ease;
			
			&:disabled {
				opacity: 0.6;
				background: #ccc;
			}
			
			&:not(:disabled):active {
				transform: translateY(2rpx);
				box-shadow: 0 2rpx 8rpx rgba(102, 126, 234, 0.3);
			}
			
			.refresh-text {
				color: #fff;
				font-weight: 500;
			}
		}
	}
	
	.ad-view {
		margin: 20rpx 0;
		border-radius: 12rpx;
		overflow: hidden;
	}
</style>