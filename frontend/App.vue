<script>
	import store from '@/store'

	// 登录拦截白名单
	const whiteList = ['pages/session/login']
	
	// 临时调试：设置为 true 来禁用拦截器
	const DISABLE_INTERCEPTOR = false;
	
	// 统一的登录检查函数
	function checkLoginAndRedirect(targetUrl, navigationType = 'navigateTo') {
		console.log(`${navigationType}拦截器检查:`, targetUrl);
		
		// 调试模式：直接放行所有请求
		if (DISABLE_INTERCEPTOR) {
			console.log("拦截器已禁用，直接放行");
			return true;
		}
		
		// 确保 url 参数存在
		if (!targetUrl) {
			console.error(`${navigationType} 缺少 url 参数`);
			return false;
		}
		
		// 提取页面路径（去掉参数）
		const pagePath = targetUrl.split('?')[0];
		console.log("提取的页面路径:", pagePath);
		
		// 检查是否在白名单中
		if (whiteList.some(path => pagePath.includes(path))) {
			console.log("页面在白名单中，允许跳转");
			return true;
		}
		
		// 同步检查登录状态
		try {
			// 直接检查 token，更可靠
			const token = uni.getStorageSync('access_token');
			const isLoggedIn = token && token !== 'undefined' && token !== 'null' && token !== '';
			
			console.log("登录状态:", isLoggedIn, "token:", token ? '有token' : '无token');
			
			if (!isLoggedIn) {
				console.log(`${navigationType}拦截器检测到未登录`);
				uni.showToast({
					title: '请先登录',
					icon: 'none'
				});
				
				// 使用 setTimeout 避免拦截器内部调用导航方法
				setTimeout(() => {
					const encodedUrl = encodeURIComponent(targetUrl);
					const loginUrl = `/pages/session/login?redirect=${encodedUrl}`;
					console.log(`${navigationType}跳转到登录页，回调地址:`, targetUrl);
					
					uni.reLaunch({
						url: loginUrl
					});
				}, 100);
				return false;
			}
			
			return true;
		} catch (error) {
			console.error(`${navigationType}拦截器检查登录状态失败:`, error);
			// 出错时允许导航继续，避免阻止正常功能
			return true;
		}
	}
	
	// 使用统一函数的拦截器
	uni.addInterceptor('navigateTo', {
		invoke(res) {
			return checkLoginAndRedirect(res.url, 'navigateTo');
		}
	})

	uni.addInterceptor('switchTab', {
		invoke(res) {
			return checkLoginAndRedirect(res.url, 'switchTab');
		}
	})
	
	uni.addInterceptor('reLaunch', {
		invoke(res) {
			return checkLoginAndRedirect(res.url, 'reLaunch');
		}
	})
	
	uni.addInterceptor('redirectTo', {
		invoke(res) {
			return checkLoginAndRedirect(res.url, 'redirectTo');
		}
	})

	export default {
		async onLaunch() {
			console.log('App Launch')
			const isLoggedIn = await store.dispatch('checkLoginAndFetchUser')
			if (!isLoggedIn) {
				console.log('启动器检测到未登录');
				uni.showToast({
					title: '请先登录',
					icon: 'none'
				})
				
				// 获取启动页面信息作为回调地址
				const pages = getCurrentPages()
				let startupUrl = '/pages/index/index' // 默认首页
				
				// 如果有页面栈，获取当前页面
				if (pages.length > 0) {
					const currentPage = pages[pages.length - 1]
					const currentRoute = '/' + currentPage.route
					const currentOptions = currentPage.options || {}
					
					// 构建完整URL
					startupUrl = currentRoute
					const params = Object.keys(currentOptions)
					if (params.length > 0) {
						const queryString = params.map(key => `${key}=${currentOptions[key]}`).join('&')
						startupUrl += `?${queryString}`
					}
				}
				
				// 检查是否是登录页，避免循环
				if (!startupUrl.includes('/pages/session/login')) {
					const encodedUrl = encodeURIComponent(startupUrl)
					const loginUrl = `/pages/session/login?redirect=${encodedUrl}`
					console.log('App启动跳转到登录页，回调地址:', startupUrl)
					
					uni.reLaunch({
						url: loginUrl
					})
				} else {
					// 如果启动页就是登录页，直接跳转
					uni.reLaunch({
						url: '/pages/session/login'
					})
				}
			}
		},
		onShow: function() {
			console.log('App Show')
		},
		onHide: function() {
			console.log('App Hide')
		}
	}
</script>

<style lang="scss">
	@import '@/uni_modules/uni-scss/index.scss';
	/* #ifndef APP-PLUS-NVUE */
	/* uni.css - 通用组件、模板样式库，可以当作一套ui库应用 */
	@import './common/uni.css';
	@import '@/static/customicons.css';
	/* H5 兼容 pc 所需 */
	/* #ifdef H5 */
	@media screen and (min-width: 768px) {
		body {
			overflow-y: scroll;
		}
	}

	/* 顶栏通栏样式 */
	/* .uni-top-window {
	    left: 0;
	    right: 0;
	} */

	uni-page-body {
		background-color: #F5F5F5 !important;
		min-height: 100% !important;
		height: auto !important;
	}

	.uni-top-window uni-tabbar .uni-tabbar {
		background-color: #fff !important;
	}

	.uni-app--showleftwindow .hideOnPc {
		display: none !important;
	}

	/* #endif */

	/* 以下样式用于 hello uni-app 演示所需 */
	page {
		background-color: #efeff4;
		height: 100%;
		font-size: 28rpx;
		/* line-height: 1.8; */
	}

	.fix-pc-padding {
		padding: 0 50px;
	}

	.uni-header-logo {
		padding: 30rpx;
		flex-direction: column;
		justify-content: center;
		align-items: center;
		margin-top: 10rpx;
	}

	.uni-header-image {
		width: 100px;
		height: 100px;
	}

	.uni-hello-text {
		color: #7A7E83;
	}

	.uni-hello-addfile {
		text-align: center;
		line-height: 300rpx;
		background: #FFF;
		padding: 50rpx;
		margin-top: 10px;
		font-size: 38rpx;
		color: #808080;
	}

	/* #endif*/
</style>