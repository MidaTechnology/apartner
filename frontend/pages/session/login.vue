<template>
	<view class="login-container">
		<!-- 背景装饰 -->
		<view class="background-decoration">
			<view class="bg-circle circle-1"></view>
			<view class="bg-circle circle-2"></view>
			<view class="bg-circle circle-3"></view>
		</view>

		<!-- 顶部区域 -->
		<view class="header-section">
			<view class="logo-container">
				<image src="/static/logo.png" class="logo-image" mode="aspectFit"></image>
			</view>
			<view class="welcome-text">
				<text class="welcome-title">欢迎回来</text>
				<text class="welcome-subtitle">找到你的完美搭子</text>
			</view>
		</view>

		<!-- 登录表单 -->
		<view class="form-section">
			<view class="form-container">
				<view class="form-header">
					<text class="form-title">登录账户</text>
					<text class="form-description">新用户将自动注册，Demo模式验证码随便填~</text>
				</view>

				<uni-forms ref="loginForm" :rules="loginFormRules" :model="loginFormData" labelWidth="0">
					<view class="input-group">
						<uni-forms-item name="email">
							<view class="input-wrapper">
								<view class="input-icon">
									<uni-icons type="email" color="#999" size="20"></uni-icons>
								</view>
								<uni-easyinput 
									v-model="loginFormData.email" 
									placeholder="请输入邮箱地址" 
									class="custom-input"
									placeholderStyle="color: #bbb"
								/>
							</view>
						</uni-forms-item>
					</view>

					<view class="input-group">
						<uni-forms-item name="verification_code">
							<view class="input-wrapper">
								<view class="input-icon">
									<uni-icons type="locked" color="#999" size="20"></uni-icons>
								</view>
								<uni-easyinput 
									v-model="loginFormData.verification_code" 
									placeholder="请输入验证码" 
									class="custom-input"
									placeholderStyle="color: #bbb"
								/>
							</view>
						</uni-forms-item>
					</view>
				</uni-forms>

				<view class="button-section">
					<button class="login-button" @click="submit('loginForm')">
						<text class="button-text">立即登录</text>
					</button>
				</view>

				<view class="tips-section">
					<text class="tips-text">登录即表示你同意我们的服务条款和隐私政策</text>
				</view>
			</view>
		</view>
	</view>
</template>

<script>
	import { mapMutations, mapActions } from 'vuex'
	import { api } from '../../api/api'

	export default {
		data() {
			return {
				loginFormData: {
					email: "",
					verification_code: ""
				},
				loginFormRules: {
					email: {
						rules: [{
							required: true,
							errorMessage: '邮箱不能为空哦~'
						}]
					},
					verification_code: {
						rules: [{
							required: true,
							errorMessage: '验证码不能为空哦~'
						}]
					}
				},
				redirect: '', // 存储回调地址
				isCheckingLogin: false // 防止重复检查登录状态
			}
		},
		onLoad(options) {
			// 获取回调参数
			if (options.redirect) {
				this.redirect = decodeURIComponent(options.redirect);
				console.log('接收到回调地址:', this.redirect);
			}
			
			// 检查是否已经登录
			this.checkExistingLogin();
		},
		async onShow() {
			// 页面显示时也检查登录状态（处理从其他页面返回的情况）
			this.checkExistingLogin();
		},
		methods: {
			...mapMutations(['login']),
			...mapActions(['fetchUser']),
			
			async checkExistingLogin() {
				// 防止重复检查
				if (this.isCheckingLogin) {
					console.log('正在检查登录状态，跳过重复检查');
					return;
				}
				
				const token = uni.getStorageSync('access_token');
				
				if (token && token !== 'undefined' && token !== 'null' && token !== '') {
					console.log('检测到已存在的token，验证有效性');
					this.isCheckingLogin = true;
					
					try {
						// 尝试获取用户信息来验证token有效性
						const resp = await api.getUser();
						console.log('token有效，用户信息:', resp.data);
						
						// 更新store中的用户信息
						this.fetchUser().then(() => {
							console.log('已登录用户，准备跳转');
							
							// 显示提示
							uni.showToast({
								title: '您已登录',
								icon: 'success'
							});
							
							// 延迟跳转
							setTimeout(() => {
								uni.switchTab({
									url: '/pages/user/user',
									success: () => {
										console.log('Tab页面跳转成功');
									},
									fail: (error) => {
										console.error('Tab页面跳转失败:', error);
										this.goToDefaultPage();
									}
								});
							}, 1000);
						}).catch(error => {
							console.error('更新用户信息失败:', error);
							// 即使更新失败，也跳转
							setTimeout(() => {
								this.handleLoginSuccess();
							}, 1000);
						});
						
					} catch (error) {
						console.log('token无效或过期:', error);
						// token无效，清除本地存储
						uni.removeStorageSync('access_token');
						console.log('已清除无效token');
					} finally {
						this.isCheckingLogin = false;
					}
				} else {
					console.log('未检测到有效token，显示登录界面');
				}
			},

			submit(ref) {
				this.$refs[ref].validate().then(res => {
					api.login({
						email: res.email,
						verification_code: res.verification_code
					}).then(resp => {
						console.log('登录成功:', resp);
						
						// 先设置登录状态
						this.login("Bearer " + resp.data.access_token)
						
						// 然后获取用户信息
						this.fetchUser().then(() => {
							uni.showToast({
								title: `登录成功`,
								icon: 'success'
							})
							
							// 延迟跳转，确保Toast显示和状态更新完成
							setTimeout(() => {
								this.handleLoginSuccess();
							}, 1000);
						}).catch(error => {
							console.error('获取用户信息失败:', error);
							uni.showToast({
								title: '登录成功，但获取用户信息失败',
								icon: 'none'
							})
							// 即使获取用户信息失败，也执行跳转
							setTimeout(() => {
								this.handleLoginSuccess();
							}, 1000);
						});
					})
				}).catch(err => {
					console.log('登录失败:', err);
					uni.showToast({
						title: '登录失败，请检查邮箱和验证码',
						icon: 'none'
					})
				})
			},
			
			handleLoginSuccess() {
				// 根据是否有回调地址决定跳转目标
				if (this.redirect) {
					console.log('登录成功，准备跳转回原页面:', this.redirect);
					
					// 检查回调地址是否是登录页本身，避免循环
					if (this.redirect.includes('/pages/session/login')) {
						console.log('回调地址是登录页，跳转到默认页面');
						this.goToDefaultPage();
						return;
					}
					
					// 判断是否是 Tab 页面
					const tabPages = [
						'/pages/index/index',
						'/pages/party/find', 
						'/pages/user/user'
					];
					
					const isTabPage = tabPages.some(tabPage => 
						this.redirect.includes(tabPage)
					);
					
					if (isTabPage) {
						// Tab 页面使用 switchTab，移除所有参数
						const tabUrl = this.redirect.split('?')[0];
						console.log('跳转到Tab页面:', tabUrl);
						uni.switchTab({
							url: tabUrl,
							success: () => {
								console.log('Tab页面跳转成功');
							},
							fail: (error) => {
								console.error('Tab页面跳转失败:', error);
								this.goToDefaultPage();
							}
						});
					} else {
						// 普通页面使用 navigateTo
						console.log('跳转到普通页面:', this.redirect);
						uni.navigateTo({
							url: this.redirect,
							success: () => {
								console.log('普通页面跳转成功');
							},
							fail: (error) => {
								console.error('普通页面跳转失败:', error);
								this.goToDefaultPage();
							}
						});
					}
				} else {
					console.log('无回调地址，跳转到默认页面');
					this.goToDefaultPage();
				}
			},
			
			goToDefaultPage() {
				// 默认跳转到用户页面
				uni.switchTab({
					url: "/pages/user/user",
					success: () => {
						console.log('默认页面跳转成功');
					},
					fail: (error) => {
						console.error('默认页面跳转失败:', error);
					}
				});
			},
		}
	}
</script>

<style lang="scss">
page {
	background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
	height: 100vh;
	overflow: hidden;
}

.login-container {
	position: relative;
	min-height: 100vh;
	display: flex;
	flex-direction: column;
	background: transparent;
	overflow: hidden;
}

/* 背景装饰 */
.background-decoration {
	position: absolute;
	top: 0;
	left: 0;
	right: 0;
	bottom: 0;
	overflow: hidden;
}

.bg-circle {
	position: absolute;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.1);
	
	&.circle-1 {
		width: 300rpx;
		height: 300rpx;
		top: -50rpx;
		right: -50rpx;
		animation: float1 8s ease-in-out infinite;
	}
	
	&.circle-2 {
		width: 200rpx;
		height: 200rpx;
		bottom: 100rpx;
		left: -50rpx;
		animation: float2 10s ease-in-out infinite;
	}
	
	&.circle-3 {
		width: 150rpx;
		height: 150rpx;
		top: 30%;
		right: 100rpx;
		animation: float3 12s ease-in-out infinite;
	}
}

@keyframes float1 {
	0%, 100% { transform: translateY(0) rotate(0deg) scale(1); }
	50% { transform: translateY(-30rpx) rotate(180deg) scale(1.1); }
}

@keyframes float2 {
	0%, 100% { transform: translateX(0) scale(1); }
	50% { transform: translateX(20rpx) scale(0.9); }
}

@keyframes float3 {
	0%, 100% { transform: scale(1) rotate(0deg); }
	50% { transform: scale(1.2) rotate(360deg); }
}

/* 顶部区域 */
.header-section {
	position: relative;
	z-index: 1;
	padding: 120rpx 60rpx 80rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
	text-align: center;
}

.logo-container {
	margin-bottom: 40rpx;
}

.logo-image {
	width: 120rpx;
	height: 120rpx;
	border-radius: 30rpx;
	background: rgba(255, 255, 255, 0.2);
	padding: 20rpx;
	backdrop-filter: blur(10rpx);
	-webkit-backdrop-filter: blur(10rpx);
}

.welcome-text {
	display: flex;
	flex-direction: column;
	gap: 16rpx;
}

.welcome-title {
	font-size: 48rpx;
	font-weight: 700;
	color: #fff;
	text-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.3);
}

.welcome-subtitle {
	font-size: 28rpx;
	color: rgba(255, 255, 255, 0.8);
	text-shadow: 0 1rpx 4rpx rgba(0, 0, 0, 0.2);
}

/* 表单区域 */
.form-section {
	flex: 1;
	position: relative;
	z-index: 1;
}

.form-container {
	background: #fff;
	border-radius: 40rpx 40rpx 0 0;
	padding: 60rpx 50rpx;
	min-height: calc(100vh - 320rpx);
	box-shadow: 0 -8rpx 32rpx rgba(0, 0, 0, 0.1);
	position: relative;
	
	&::before {
		content: '';
		position: absolute;
		top: 20rpx;
		left: 50%;
		transform: translateX(-50%);
		width: 60rpx;
		height: 6rpx;
		background: #e0e6ff;
		border-radius: 3rpx;
	}
}

.form-header {
	text-align: center;
	margin-bottom: 60rpx;
}

.form-title {
	font-size: 36rpx;
	font-weight: 700;
	color: #333;
	display: block;
	margin-bottom: 16rpx;
}

.form-description {
	font-size: 26rpx;
	color: #999;
	line-height: 1.5;
}

/* 输入组样式 */
.input-group {
	margin-bottom: 40rpx;
}

.input-wrapper {
	position: relative;
	background: #f8f9ff;
	border-radius: 24rpx;
	border: 2rpx solid #e8ecf4;
	transition: all 0.3s ease;
	overflow: hidden;
	display: flex;
	align-items: center;
	min-height: 88rpx;
	
	&:focus-within {
		border-color: #667eea;
		background: #fff;
		box-shadow: 0 4rpx 16rpx rgba(102, 126, 234, 0.15);
	}
}

.input-icon {
	position: absolute;
	left: 24rpx;
	top: 50%;
	transform: translateY(-50%);
	z-index: 2;
	pointer-events: none;
}

/* 输入框样式 */
:deep(.uni-easyinput) {
	border: none !important;
	background: transparent !important;
	flex: 1 !important;
	min-height: 88rpx !important;
}

:deep(.uni-easyinput__content) {
	background: transparent !important;
	border: none !important;
	min-height: 88rpx !important;
}

:deep(.uni-easyinput__content-input) {
	font-size: 28rpx !important;
	color: #333 !important;
	padding: 24rpx 24rpx 24rpx 80rpx !important;
	background: transparent !important;
	border: none !important;
	min-height: 40rpx !important;
	line-height: 40rpx !important;
}

:deep(.uni-easyinput__placeholder-class) {
	color: #bbb !important;
}

/* 按钮区域 */
.button-section {
	margin: 60rpx 0 40rpx;
}

.login-button {
	width: 100%;
	height: 88rpx;
	background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
	border: none;
	border-radius: 44rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	cursor: pointer;
	transition: all 0.3s ease;
	box-shadow: 0 8rpx 32rpx rgba(102, 126, 234, 0.4);
	position: relative;
	overflow: hidden;
	
	&::before {
		content: '';
		position: absolute;
		top: 50%;
		left: 50%;
		width: 0;
		height: 0;
		background: radial-gradient(circle, rgba(255, 255, 255, 0.3) 0%, transparent 70%);
		border-radius: 50%;
		transform: translate(-50%, -50%);
		transition: all 0.3s ease;
	}
	
	&:active {
		transform: translateY(2rpx);
		box-shadow: 0 4rpx 16rpx rgba(102, 126, 234, 0.3);
		
		&::before {
			width: 300rpx;
			height: 300rpx;
		}
	}
}

.button-text {
	font-size: 32rpx;
	color: #fff;
	font-weight: 600;
	text-shadow: 0 1rpx 2rpx rgba(0, 0, 0, 0.2);
}

/* 提示区域 */
.tips-section {
	text-align: center;
	padding-top: 20rpx;
}

.tips-text {
	font-size: 24rpx;
	color: #bbb;
	line-height: 1.5;
}

/* 表单验证样式 */
:deep(.uni-forms-item--error) {
	.input-wrapper {
		border-color: #ff6b6b !important;
		background: #fff5f5 !important;
	}
}

:deep(.uni-forms-item__error) {
	color: #ff6b6b !important;
	font-size: 24rpx !important;
	margin-top: 12rpx !important;
	margin-left: 24rpx !important;
}

/* 隐藏默认标签 */
:deep(.uni-forms-item) {
	margin-bottom: 0 !important;
}

:deep(.uni-forms-item__label) {
	display: none !important;
}

:deep(.uni-forms-item__content) {
	margin-left: 0 !important;
	flex: 1 !important;
}

:deep(.uni-forms-item__inner) {
	padding: 0 !important;
}
</style>
