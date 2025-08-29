<template>
	<view class="container">
		<view class="header">
			<text class="subtitle">发起一个有趣的活动，找到志同道合的搭子</text>
		</view>
		
		<view class="form-container">
			<uni-forms ref="partyForm" :model="formData" :rules="rules" labelWidth="120rpx">
				<!-- 活动标题 -->
				<uni-forms-item label="标题" required name="name">
					<view class="input-group">
						<uni-easyinput 
							v-model="formData.name" 
							placeholder="请输入活动标题，如：周末电影搭子" 
							maxlength="30"
						/>
						<view class="char-counter">{{ formData.name.length }}/30</view>
					</view>
				</uni-forms-item>

                <!-- 活动描述 -->
				<uni-forms-item label="描述" required name="description">
					<view class="input-group">
						<uni-easyinput 
							type="textarea" 
							v-model="formData.description" 
							placeholder="详细描述活动内容、要求等..."
							maxlength="200"
							:auto-height="true"
						/>
						<view class="char-counter">{{ formData.description.length }}/200</view>
					</view>
				</uni-forms-item>
				
				
				<!-- 活动时间 -->
				<uni-forms-item label="开始" required name="start_time">
					<uni-datetime-picker 
						v-model="formData.start_time" 
						type="datetime" 
						placeholder="请选择活动开始时间"
						:clear-icon="false"
					/>
				</uni-forms-item>

                <uni-forms-item label="结束" required name="end_time">
					<uni-datetime-picker 
						v-model="formData.end_time" 
						type="datetime" 
						placeholder="请选择活动结束时间"
						:clear-icon="false"
					/>
				</uni-forms-item>


                <!-- 活动横幅  -->
                <uni-forms-item label="横幅" name="banner">
					<view class="upload-section">
						<uni-file-picker 
							v-model="images" 
							file-mediatype="image"
							mode="grid"
							:limit="1"
							:auto-upload="false"
							@select="onBannerSelect"
							@delete="onBannerDelete"
						/>
						<text class="upload-tip">建议尺寸 16:9，支持 jpg、png 格式，大小不超过 5MB</text>
					</view>
                </uni-forms-item>
				
			</uni-forms>
		</view>
		
		<!-- 操作按钮 -->
		<view class="button-group">
			<button class="submit-btn" type="primary" @click="createParty">创建</button>
		</view>
	</view>
</template>

<script>
    import { api } from '@/api/api'
    import { upload } from '@/api/upload'

	export default {
		data() {
			return {
				formData: {
					name: '',
					description: '',
					start_time: '',
					end_time: '',
					banner: '',
				},

                images: [],
                
				// 表单验证规则
				rules: {
					name: {
						rules: [{
							required: true,
							errorMessage: '请输入活动标题'
						}, {
							minLength: 2,
							maxLength: 32,
							errorMessage: '标题长度在2-32个字符之间'
						}]
					},
					description: {
						rules: [{
							required: true,
							errorMessage: '请输入活动描述'
						}, {
							minLength: 5,
							errorMessage: '活动描述至少5个字符'
						}]
					},
					start_time: {
						rules: [{
							required: true,
							errorMessage: '请选择活动开始时间'
						}]
					},
					end_time: {
						rules: [{
							required: true,
							errorMessage: '请选择活动结束时间'
						}]
					}
				}
			}
		},
		
		onLoad() {
			this.initForm()
		},
		
		methods: {
			// 初始化表单
			initForm() {
				const tomorrow = new Date()
				tomorrow.setDate(tomorrow.getDate() + 1)
				tomorrow.setHours(8, 0, 0, 0)
				this.formData.start_time = tomorrow.toISOString()
				
				// 结束时间默认比开始时间晚2小时
				const end_time = new Date(tomorrow)
				end_time.setHours(23, 0, 0, 0)
				this.formData.end_time = end_time.toISOString()
			},
			
			// 横幅选择
			onBannerSelect(e) {
				console.log('选择横幅:', e)
                const tempFilePath = e.tempFilePaths[0]
                upload(tempFilePath).then(res => {
                    console.log('上传成功:', res)
                    this.formData.banner = res.data.urls[0]
                }).catch(err => {
                    console.error('上传失败:', err)
                })
			},
			
			// 横幅删除
			onBannerDelete(e) {
				console.log('删除横幅:', e)
                this.formData.banner = ''
			},
			
			// 创建活动
			createParty() {
				// 验证结束时间必须晚于开始时间
				if (new Date(this.formData.end_time) <= new Date(this.formData.start_time)) {
					uni.showToast({
						title: '结束时间必须晚于开始时间',
						icon: 'none'
					})
					return
				}
				
				this.$refs.partyForm.validate().then(res => {
					uni.showLoading({
						title: '创建中...'
					})
					
					this.submitPartyData()
					
				}).catch(err => {
					console.log('表单验证失败:', err)
					uni.showToast({
						title: '请检查表单信息',
						icon: 'none'
					})
				})
			},
			
			// 提交活动数据
			async submitPartyData() {
                uni.showLoading({
                    title: '创建中...'
                })
				try {
					const partyData = {
						...this.formData,
						start_time: new Date(this.formData.start_time).getTime() / 1000,
						end_time: new Date(this.formData.end_time).getTime() / 1000,
					}
					
					console.log('提交的活动数据:', partyData)

					const response = await api.createParty(partyData)

					if (response.code === 0) {
						uni.showToast({
							title: '活动创建成功',
							icon: 'success'
						})
                        uni.navigateBack()
					} else {
						uni.showToast({
							title: '活动创建失败',
							icon: 'error'
						})
					}
					
				} catch (error) {
					uni.hideLoading()
					uni.showToast({
						title: '创建失败',
						icon: 'error'
					})
					console.error('创建活动失败:', error)
				}
			}
		}
	}
</script>

<style lang="scss">
page {
	background: linear-gradient(180deg, #f8f9ff 0%, #fff 100%);
}

.container {
	min-height: 100vh;
	background: transparent;
	padding: 0;
}

.header {
	position: relative;
	background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
	padding: 80rpx 40rpx 60rpx;
	margin-bottom: 30rpx;
	overflow: hidden;
	
	&::before {
		content: '';
		position: absolute;
		top: -50%;
		right: -30%;
		width: 200%;
		height: 200%;
		background: radial-gradient(circle, rgba(255, 255, 255, 0.1) 0%, transparent 70%);
		animation: float 6s ease-in-out infinite;
	}
	
	&::after {
		content: '';
		position: absolute;
		bottom: -20%;
		left: -20%;
		width: 150%;
		height: 150%;
		background: radial-gradient(circle, rgba(255, 255, 255, 0.05) 0%, transparent 60%);
		animation: float 8s ease-in-out infinite reverse;
	}
}

@keyframes float {
	0%, 100% { transform: translateY(0) rotate(0deg); }
	50% { transform: translateY(-20rpx) rotate(180deg); }
}

.subtitle {
	position: relative;
	z-index: 1;
	font-size: 32rpx;
	color: #fff;
	line-height: 1.5;
	text-align: center;
	text-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.2);
	font-weight: 500;
}

.form-container {
	background: #fff;
	border-radius: 32rpx 32rpx 0 0;
	padding: 50rpx 40rpx;
	margin: 0 20rpx 120rpx;
	box-shadow: 0 -8rpx 32rpx rgba(102, 126, 234, 0.1);
	position: relative;
	
	&::before {
		content: '';
		position: absolute;
		top: -2rpx;
		left: 50%;
		transform: translateX(-50%);
		width: 60rpx;
		height: 6rpx;
		background: #e0e6ff;
		border-radius: 3rpx;
	}
}

/* 表单项样式 */
:deep(.uni-forms-item) {
	margin-bottom: 40rpx;
	
	&:last-child {
		margin-bottom: 0;
	}
}

:deep(.uni-forms-item__label) {
	color: #333 !important;
	font-weight: 600 !important;
	font-size: 28rpx !important;
	margin-bottom: 16rpx !important;
	position: relative;
	
	&::before {
		content: '';
		position: absolute;
		left: -12rpx;
		top: 50%;
		transform: translateY(-50%);
		width: 4rpx;
		height: 20rpx;
		background: linear-gradient(180deg, #667eea 0%, #764ba2 100%);
		border-radius: 2rpx;
	}
}

/* 输入组合样式 */
.input-group {
	position: relative;
}

.char-counter {
	position: absolute;
	right: 16rpx;
	bottom: 16rpx;
	font-size: 22rpx;
	color: #999;
	background: rgba(255, 255, 255, 0.9);
	padding: 4rpx 8rpx;
	border-radius: 8rpx;
	backdrop-filter: blur(10rpx);
	-webkit-backdrop-filter: blur(10rpx);
}

/* 上传区域样式 */
.upload-section {
	display: flex;
	flex-direction: column;
	gap: 16rpx;
}

.upload-tip {
	font-size: 24rpx;
	color: #999;
	line-height: 1.4;
	padding: 0 8rpx;
}

/* 输入框样式 */
:deep(.uni-easyinput) {
	border: 2rpx solid #e8ecf4 !important;
	border-radius: 16rpx !important;
	background: #fafbff !important;
	transition: all 0.3s ease !important;
	
	&:focus-within {
		border-color: #667eea !important;
		background: #fff !important;
		box-shadow: 0 4rpx 16rpx rgba(102, 126, 234, 0.1) !important;
	}
}

:deep(.uni-easyinput__content-input) {
	font-size: 28rpx !important;
	color: #333 !important;
	padding: 20rpx 24rpx !important;
}

:deep(.uni-easyinput__placeholder-class) {
	color: #bbb !important;
}

/* 文本域样式 */
:deep(.uni-easyinput--textarea) {
	.uni-easyinput__content-textarea {
		padding: 20rpx 24rpx !important;
		font-size: 28rpx !important;
		color: #333 !important;
		line-height: 1.6 !important;
		min-height: 160rpx !important;
	}
}

/* 时间选择器样式 */
:deep(.uni-datetime-picker) {
	border: 2rpx solid #e8ecf4 !important;
	border-radius: 16rpx !important;
	background: #fafbff !important;
	transition: all 0.3s ease !important;
	
	&:active {
		border-color: #667eea !important;
		background: #fff !important;
	}
}

:deep(.uni-datetime-picker-text) {
	font-size: 28rpx !important;
	color: #333 !important;
	padding: 20rpx 24rpx !important;
}

/* 文件选择器样式 */
:deep(.uni-file-picker) {
	border: 2rpx dashed #e8ecf4 !important;
	border-radius: 16rpx !important;
	background: #fafbff !important;
	transition: all 0.3s ease !important;
	
	&:hover {
		border-color: #667eea !important;
		background: #f8f9ff !important;
	}
}

:deep(.uni-file-picker__container) {
	padding: 30rpx !important;
}

:deep(.uni-file-picker__box) {
	border-radius: 12rpx !important;
	border: 2rpx solid #e8ecf4 !important;
	background: #fff !important;
	
	&:active {
		border-color: #667eea !important;
	}
}

/* 按钮区域 */
.button-group {
	position: fixed;
	bottom: 0;
	left: 0;
	right: 0;
	background: linear-gradient(180deg, transparent 0%, rgba(255, 255, 255, 0.95) 20%, #fff 100%);
	backdrop-filter: blur(20rpx);
	-webkit-backdrop-filter: blur(20rpx);
	padding: 30rpx 40rpx;
	padding-bottom: calc(30rpx + env(safe-area-inset-bottom));
	border-top: 1rpx solid rgba(102, 126, 234, 0.1);
}

.submit-btn {
	width: 100% !important;
	height: 88rpx !important;
	background: linear-gradient(135deg, #667eea 0%, #764ba2 100%) !important;
	color: #fff !important;
	border: none !important;
	border-radius: 44rpx !important;
	font-size: 32rpx !important;
	font-weight: 600 !important;
	box-shadow: 0 8rpx 32rpx rgba(102, 126, 234, 0.4) !important;
	transition: all 0.3s ease !important;
	text-shadow: 0 1rpx 2rpx rgba(0, 0, 0, 0.2) !important;
	position: relative !important;
	overflow: hidden !important;
	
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
		transform: translateY(2rpx) !important;
		box-shadow: 0 4rpx 16rpx rgba(102, 126, 234, 0.3) !important;
		
		&::before {
			width: 300rpx;
			height: 300rpx;
		}
	}
	
	&:disabled {
		background: linear-gradient(135deg, #ccc 0%, #999 100%) !important;
		box-shadow: none !important;
		
		&:active {
			transform: none !important;
		}
	}
}

/* 必填标识样式 */
:deep(.uni-forms-item--required) {
	.uni-forms-item__label::after {
		content: '*';
		color: #ff6b6b;
		font-size: 24rpx;
		margin-left: 8rpx;
		font-weight: bold;
	}
}

/* 表单验证错误样式 */
:deep(.uni-forms-item--error) {
	.uni-easyinput,
	.uni-datetime-picker {
		border-color: #ff6b6b !important;
		background: #fff5f5 !important;
	}
}

:deep(.uni-forms-item__error) {
	color: #ff6b6b !important;
	font-size: 24rpx !important;
	margin-top: 8rpx !important;
}
</style>