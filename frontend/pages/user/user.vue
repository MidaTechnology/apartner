<template>
	<view class="container">
		<!-- 顶部背景区域 -->
		<view class="header-background">
			<view class="background-gradient"></view>
		</view>
		
		<!-- 用户资料卡片 -->
		<view class="profile-card">
			<!-- 用户头像 -->
			<view class="avatar-wrapper">
				<image class="avatar" :src="user.avatar || '/static/avatar.png'" mode="aspectFill"></image>
				<view class="avatar-badge">
					<text class="badge-icon">✓</text>
				</view>
			</view>
			
			<!-- 用户信息 -->
			<view class="user-info">
				<text class="user-name">{{user.name || '未设置昵称'}}</text>
				<text class="user-bio">{{user.bio || '这个人很懒，什么都没有留下~'}}</text>
				
				<!-- 用户标签 -->
				<view class="user-labels" v-if="user.labels && user.labels.length > 0">
					<view 
						class="label-tag" 
						v-for="(label, index) in user.labels" 
						:key="index"
					>
						<text class="label-text">{{ label }}</text>
					</view>
				</view>
				
				<!-- 无标签时的占位 -->
				<view class="no-labels" v-else>
					<text class="no-labels-text">暂无个人标签</text>
				</view>
			</view>
		</view>
		
		<!-- 功能菜单 -->
		<view class="menu-section">
			<view class="menu-title">
				<text class="title-text">账户管理</text>
			</view>
			
			<view class="menu-list">
				<view class="menu-item" @click="navigateToProfile">
					<view class="menu-icon edit-icon">
						<text class="icon-text">✏️</text>
					</view>
					<view class="menu-content">
						<text class="menu-label">编辑资料</text>
						<text class="menu-desc">修改头像、昵称等个人信息</text>
					</view>
					<view class="menu-arrow">
						<text class="arrow-icon">›</text>
					</view>
				</view>
				
				<view class="menu-item" @click="handleLogout">
					<view class="menu-icon logout-icon">
						<text class="icon-text">🚪</text>
					</view>
					<view class="menu-content">
						<text class="menu-label">退出登录</text>
						<text class="menu-desc">登出当前账户</text>
					</view>
					<view class="menu-arrow">
						<text class="arrow-icon">›</text>
					</view>
				</view>
			</view>
		</view>
		
		<!-- 版本信息 -->
		<view class="version-info">
			<text class="version-text">版本 0.0.0</text>
		</view>
	</view>
</template>

<script>
	import { mapState, mapMutations, mapActions } from 'vuex'

	export default {
		data() {
			return {
			}
		},
		computed: {
			...mapState(['user'])
		},
		onLoad() {
			this.fetchUser()
		},
		methods: {
			...mapMutations(['logout']),
			...mapActions(['fetchUser']),

			// 跳转到编辑资料页面
			navigateToProfile() {
				uni.navigateTo({
					url: '/pages/user/profile'
				})
			},

			// 麦克风授权
			grantRecordPermission() {

			},
			// 退出登录
			handleLogout() {
				uni.showModal({
					title: '提示',
					content: '确定要退出登录吗？',
					success: (res) => {
						if (res.confirm) {
							this.logout()
							uni.showToast({
								title: '退出成功',
								icon: 'success'
							})
							uni.reLaunch({
								url: '/pages/session/login'
							})
						}
					}
				})
			}
		}
	}
</script>

<style lang="scss" scoped>
	.container {
		background-color: #f8f9fa;
		min-height: 100vh;
		position: relative;
	}
	
	.header-background {
		position: relative;
		height: 320rpx;
		overflow: hidden;
		
		.background-gradient {
			width: 100%;
			height: 100%;
			background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		}
	}
	
	.profile-card {
		position: relative;
		background-color: #fff;
		margin: -100rpx 30rpx 30rpx;
		border-radius: 24rpx;
		padding: 60rpx 40rpx 40rpx;
		box-shadow: 0 8rpx 32rpx rgba(0, 0, 0, 0.1);
		text-align: center;
	}
	
	.avatar-wrapper {
		position: relative;
		display: inline-block;
		margin-bottom: 30rpx;
		
		.avatar {
			width: 160rpx;
			height: 160rpx;
			border-radius: 50%;
			border: 6rpx solid #fff;
			box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.15);
		}
		
		.avatar-badge {
			position: absolute;
			bottom: 10rpx;
			right: 10rpx;
			width: 48rpx;
			height: 48rpx;
			background-color: #4CAF50;
			border-radius: 50%;
			border: 4rpx solid #fff;
			display: flex;
			align-items: center;
			justify-content: center;
			
			.badge-icon {
				color: #fff;
				font-size: 20rpx;
				font-weight: bold;
			}
		}
	}
	
	.user-info {
		margin-bottom: 40rpx;
		
		.user-name {
			display: block;
			font-size: 36rpx;
			font-weight: 600;
			color: #333;
			margin-bottom: 12rpx;
		}
		
		.user-bio {
			display: block;
			font-size: 26rpx;
			color: #666;
			line-height: 1.4;
			margin-bottom: 20rpx;
		}
		
		.user-labels {
			display: flex;
			flex-wrap: wrap;
			gap: 8rpx;
			justify-content: center;
			margin-top: 20rpx;
			
			.label-tag {
				display: inline-flex;
				align-items: center;
				padding: 4rpx 12rpx;
				background-color: #f8f9fa;
				color: #6c757d;
				border: 1rpx solid #e9ecef;
				border-radius: 12rpx;
				font-size: 20rpx;
				font-weight: 400;
				
				.label-text {
					white-space: nowrap;
				}
			}
		}
		
		.no-labels {
			margin-top: 20rpx;
			text-align: center;
			
			.no-labels-text {
				font-size: 22rpx;
				color: #ccc;
				font-style: italic;
			}
		}
	}
	
	.stats-section {
		display: flex;
		align-items: center;
		justify-content: space-around;
		padding: 30rpx 0;
		border-top: 1rpx solid #f0f0f0;
		
		.stat-item {
			text-align: center;
			
			.stat-number {
				display: block;
				font-size: 32rpx;
				font-weight: 600;
				color: #333;
				margin-bottom: 8rpx;
			}
			
			.stat-label {
				font-size: 22rpx;
				color: #999;
			}
		}
		
		.stat-divider {
			width: 1rpx;
			height: 60rpx;
			background-color: #e9ecef;
		}
	}
	
	.menu-section {
		margin: 0 30rpx 30rpx;
		
		.menu-title {
			margin-bottom: 20rpx;
			
			.title-text {
				font-size: 28rpx;
				font-weight: 600;
				color: #333;
			}
		}
		
		.menu-list {
			background-color: #fff;
			border-radius: 16rpx;
			overflow: hidden;
			box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.06);
		}
		
		.menu-item {
			display: flex;
			align-items: center;
			padding: 30rpx 24rpx;
			border-bottom: 1rpx solid #f5f5f5;
			transition: background-color 0.3s ease;
			
			&:last-child {
				border-bottom: none;
			}
			
			&:active {
				background-color: #f8f9fa;
			}
			
			.menu-icon {
				width: 80rpx;
				height: 80rpx;
				border-radius: 16rpx;
				display: flex;
				align-items: center;
				justify-content: center;
				margin-right: 24rpx;
				
				&.edit-icon {
					background-color: #e3f2fd;
				}
				
				&.logout-icon {
					background-color: #ffebee;
				}
				
				.icon-text {
					font-size: 32rpx;
				}
			}
			
			.menu-content {
				flex: 1;
				
				.menu-label {
					display: block;
					font-size: 30rpx;
					font-weight: 500;
					color: #333;
					margin-bottom: 6rpx;
				}
				
				.menu-desc {
					font-size: 24rpx;
					color: #999;
				}
			}
			
			.menu-arrow {
				width: 32rpx;
				height: 32rpx;
				display: flex;
				align-items: center;
				justify-content: center;
				
				.arrow-icon {
					font-size: 28rpx;
					color: #ccc;
					font-weight: bold;
				}
			}
		}
	}
	
	.version-info {
		text-align: center;
		padding: 30rpx;
		
		.version-text {
			font-size: 24rpx;
			color: #ccc;
		}
	}
</style>
