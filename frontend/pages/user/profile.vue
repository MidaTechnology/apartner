<template>
	<view class="container">
		<!-- 头部区域 -->
		<view class="header-section">
			<view class="header-background">
				<view class="background-gradient"></view>
			</view>
			
			<!-- 头像编辑区域 -->
			<view class="avatar-section">
				<view class="avatar-wrapper" @click="chooseAvatar">
					<image class="avatar" :src="avatarUrl || '/static/avatar.png'" mode="aspectFill"></image>
					<view class="avatar-overlay">
						<text class="camera-icon">📷</text>
						<text class="edit-text">编辑头像</text>
					</view>
				</view>
			</view>
		</view>
		
		<!-- 表单区域 -->
		<view class="form-section">
			<uni-forms ref="baseForm" :model="formData" label-width="120px">
				<!-- 基本信息 -->
				<view class="form-group">
					<view class="group-title">
						<text class="title-text">基本信息</text>
					</view>
					
					<view class="form-card">
						<uni-forms-item label="昵称" required>
							<uni-easyinput 
								v-model="formData.name" 
								placeholder="请输入昵称" 
								:styles="inputStyles"
								trim="both"
							/>
						</uni-forms-item>
						
						<uni-forms-item label="邮箱" required>
							<uni-easyinput 
								v-model="formData.email" 
								placeholder="请输入邮箱地址" 
								:styles="inputStyles"
								trim="both"
							/>
						</uni-forms-item>
						
						<uni-forms-item label="性别">
							<uni-data-checkbox 
								v-model="formData.gender" 
								:localdata="genders"
								selectedColor="#667eea"
							/>
						</uni-forms-item>
					</view>
				</view>
				
				<!-- 详细信息 -->
				<view class="form-group">
					<view class="group-title">
						<text class="title-text">详细信息</text>
					</view>
					
					<view class="form-card">
						<uni-forms-item label="自我介绍">
							<uni-easyinput 
								type="textarea" 
								v-model="formData.bio" 
								placeholder="写一些关于自己的介绍吧~"
								:styles="textareaStyles"
								maxlength="200"
							/>
						</uni-forms-item>
						
						<uni-forms-item label="所在城市">
							<uni-data-select 
								v-model="formData.region" 
								:localdata="cities"
								placeholder="请选择城市"
							/>
						</uni-forms-item>
						
						<uni-forms-item label="个人标签">
							<view class="labels-container">
								<!-- 已选择的标签 -->
								<view class="selected-labels" v-if="formData.labels && formData.labels.length > 0">
									<view 
										class="label-tag selected" 
										v-for="(label, index) in formData.labels" 
										:key="index"
										@click="removeLabel(index)"
									>
										<text class="label-text">{{ label }}</text>
										<text class="remove-icon">×</text>
									</view>
								</view>
								
								<!-- 预设标签选择 -->
								<view class="preset-labels">
									<view 
										class="label-tag preset" 
										v-for="(label, index) in presetLabels" 
										:key="'preset-' + index"
										@click="addPresetLabel(label)"
										:class="{ disabled: isLabelSelected(label) }"
									>
										<text class="label-text">{{ label }}</text>
									</view>
								</view>
								
								<!-- 自定义标签输入 -->
								<view class="custom-label-input">
									<uni-easyinput 
										v-model="customLabel" 
										placeholder="添加自定义标签"
										:styles="labelInputStyles"
										trim="both"
										@confirm="addCustomLabel"
									/>
									<button class="add-label-btn" @click="addCustomLabel" :disabled="!customLabel.trim()">
										<text class="add-icon">+</text>
									</button>
								</view>
								
								<!-- 标签说明 -->
								<view class="label-tips">
									<text class="tips-text">点击预设标签添加，或输入自定义标签。点击已选标签可移除。</text>
								</view>
							</view>
						</uni-forms-item>
					</view>
				</view>
			</uni-forms>
		</view>
		
		<!-- 底部按钮 -->
		<view class="footer-section">
			<button class="save-button" @click="update" :disabled="isUpdating">
				<text class="button-text">{{ isUpdating ? '保存中...' : '保存修改' }}</text>
			</button>
		</view>
	</view>
</template>

<script>
	import { mapState, mapMutations, mapActions } from 'vuex'
	import { api } from '../../api/api'
	import { upload } from '../../api/upload'

	export default {
		data() {
			return {
				formData: {
                    email: '',
					name: '',
                    gender: 0,
                    bio: "",
					region: 'beijing',
					labels: []
				},
				avatarUrl: '',
				isUpdating: false,
				customLabel: '',
				inputStyles: {
					borderColor: '#e9ecef',
					borderRadius: '12rpx',
					backgroundColor: '#f8f9fa'
				},
				textareaStyles: {
					borderColor: '#e9ecef',
					borderRadius: '12rpx',
					backgroundColor: '#f8f9fa',
					minHeight: '120rpx'
				},
				labelInputStyles: {
					borderColor: '#e9ecef',
					borderRadius: '8rpx',
					backgroundColor: '#fff',
					fontSize: '26rpx'
				},
				presetLabels: [
					'技术达人', '设计师', '产品经理', '创业者', '投资人',
					'音乐爱好者', '摄影师', '旅行达人', '美食家', '健身达人',
					'读书爱好者', '电影迷', '游戏玩家', '艺术爱好者', '运动达人',
					'咖啡控', '猫奴', '狗奴', '植物爱好者', '极简主义者'
				],
                genders: [{
					text: '男',
					value: 1
				}, {
					text: '女',
					value: 2
				}, {
					text: '保密',
					value: 0
				}],
                cities: [{
					text: '北京',
					value: 'beijing'
				}, {
					text: '上海',
					value: 'shanghai'
				}, {
					text: '广州',
					value: 'guangzhou'
				}, {
					text: '深圳',
					value: 'shenzhen'
				}, {
					text: '杭州',
					value: 'hangzhou'
				}, {
					text: '成都',
					value: 'chengdu'
				}],
			}
		},
		computed: {
			...mapState(['user'])
		},
		onLoad() {
			this.loadUserData()
		},
		methods: {
			...mapMutations(['saveUser']),
			...mapActions(['fetchUser']),

			// 加载用户数据
			loadUserData() {
				uni.showLoading({ title: '加载中...' })
				this.fetchUser().then(user => {
					this.formData.name = user.name || '';
	                this.formData.email = user.email || '';
	                this.formData.gender = user.gender || 0;
	                this.formData.bio = user.bio || '';
	                this.formData.region = user.region || 'beijing';
					this.formData.labels = user.labels || [];
					this.avatarUrl = user.avatar || '';

					console.log('User data loaded:', user);

					// 确保 labels 是数组
					if (!Array.isArray(this.formData.labels)) {
						console.log('Labels is not an array, resetting to empty array');
						this.formData.labels = [];
					}
				}).catch(() => {
					uni.showToast({
						title: '加载失败',
						icon: 'none'
					})
				}).finally(() => {
					uni.hideLoading()
				})
			},

			// 选择头像
			chooseAvatar() {
				uni.showActionSheet({
					itemList: ['拍照', '从相册选择'],
					success: (res) => {
						const sourceType = res.tapIndex === 0 ? ['camera'] : ['album']
						this.selectImage(sourceType)
					}
				})
			},

			// 选择图片
			selectImage(sourceType) {
				uni.chooseImage({
					count: 1,
					sizeType: ['compressed'],
					sourceType: sourceType,
					success: (res) => {
						const tempFilePath = res.tempFilePaths[0]
						this.uploadAvatar(tempFilePath)
					},
					fail: () => {
						uni.showToast({
							title: '选择图片失败',
							icon: 'none'
						})
					}
				})
			},

			// 上传头像
			uploadAvatar(filePath) {
				uni.showLoading({ title: '上传中...' })
				
				upload(filePath).then((res) => {
					if (res.data && res.data.urls && res.data.urls.length > 0) {
						this.avatarUrl = res.data.urls[0]
						uni.showToast({
							title: '上传成功',
							icon: 'success'
						})
					} else {
						throw new Error('上传失败')
					}
				}).catch(() => {
					uni.showToast({
						title: '上传失败',
						icon: 'none'
					})
				}).finally(() => {
					uni.hideLoading()
				})
			},

			// 标签相关方法
			// 检查标签是否已选择
			isLabelSelected(label) {
				return this.formData.labels.includes(label);
			},
			
			// 添加预设标签
			addPresetLabel(label) {
				if (this.isLabelSelected(label)) {
					uni.showToast({
						title: '标签已存在',
						icon: 'none'
					});
					return;
				}
				
				if (this.formData.labels.length >= 10) {
					uni.showToast({
						title: '最多只能选择10个标签',
						icon: 'none'
					});
					return;
				}
				
				this.formData.labels.push(label);
			},
			
			// 添加自定义标签
			addCustomLabel() {
				const label = this.customLabel.trim();
				
				if (!label) {
					uni.showToast({
						title: '请输入标签内容',
						icon: 'none'
					});
					return;
				}
				
				if (label.length > 10) {
					uni.showToast({
						title: '标签长度不能超过10个字符',
						icon: 'none'
					});
					return;
				}
				
				if (this.isLabelSelected(label)) {
					uni.showToast({
						title: '标签已存在',
						icon: 'none'
					});
					return;
				}
				
				if (this.formData.labels.length >= 10) {
					uni.showToast({
						title: '最多只能选择10个标签',
						icon: 'none'
					});
					return;
				}
				
				this.formData.labels.push(label);
				this.customLabel = '';
			},
			
			// 移除标签
			removeLabel(index) {
				this.formData.labels.splice(index, 1);
			},

			// 更新用户信息
			update() {
				// 表单验证
				if (!this.formData.name.trim()) {
					uni.showToast({
						title: '请输入昵称',
						icon: 'none'
					})
					return
				}

				if (!this.formData.email.trim()) {
					uni.showToast({
						title: '请输入邮箱',
						icon: 'none'
					})
					return
				}

				// 邮箱格式验证
				const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
				if (!emailPattern.test(this.formData.email)) {
					uni.showToast({
						title: '邮箱格式不正确',
						icon: 'none'
					})
					return
				}

				this.isUpdating = true
				
				const updateData = {
					...this.formData,
					avatar: this.avatarUrl
				}

				api.updateUser(updateData).then((res) => {
					uni.showToast({
						title: '保存成功',
						icon: 'success'
					})
					this.saveUser(res.data.user)
					setTimeout(() => {
						uni.navigateBack()
					}, 1500)
				}).catch(() => {
					uni.showToast({
						title: '保存失败',
						icon: 'none'
					})
				}).finally(() => {
					this.isUpdating = false
				})
			},
		}
	}
</script>
<style lang="scss" scoped>
	.container {
		background-color: #f8f9fa;
		min-height: 100vh;
	}
	
	.header-section {
		position: relative;
		padding-bottom: 100rpx;
	}
	
	.header-background {
		height: 300rpx;
		overflow: hidden;
		
		.background-gradient {
			width: 100%;
			height: 100%;
			background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		}
	}
	
	.avatar-section {
		position: absolute;
		bottom: 0;
		left: 50%;
		transform: translateX(-50%);
		
		.avatar-wrapper {
			position: relative;
			width: 200rpx;
			height: 200rpx;
			cursor: pointer;
			
			.avatar {
				width: 100%;
				height: 100%;
				border-radius: 50%;
				border: 8rpx solid #fff;
				box-shadow: 0 8rpx 32rpx rgba(0, 0, 0, 0.15);
			}
			
			.avatar-overlay {
				position: absolute;
				top: 0;
				left: 0;
				right: 0;
				bottom: 0;
				background: rgba(0, 0, 0, 0.5);
				border-radius: 50%;
				display: flex;
				flex-direction: column;
				align-items: center;
				justify-content: center;
				opacity: 0;
				transition: opacity 0.3s ease;
				
				.camera-icon {
					font-size: 48rpx;
					margin-bottom: 8rpx;
				}
				
				.edit-text {
					color: #fff;
					font-size: 24rpx;
					font-weight: 500;
				}
			}
			
			&:active .avatar-overlay {
				opacity: 1;
			}
		}
	}
	
	.form-section {
		padding: 0 30rpx 30rpx;
	}
	
	.form-group {
		margin-bottom: 40rpx;
		
		.group-title {
			margin-bottom: 20rpx;
			
			.title-text {
				font-size: 32rpx;
				font-weight: 600;
				color: #333;
			}
		}
		
		.form-card {
			background-color: #fff;
			border-radius: 20rpx;
			padding: 30rpx;
			box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.08);
		}
	}
	
	.footer-section {
		position: fixed;
		bottom: 0;
		left: 0;
		right: 0;
		padding: 30rpx;
		background-color: #fff;
		border-top: 1rpx solid #f0f0f0;
		box-shadow: 0 -2rpx 12rpx rgba(0, 0, 0, 0.05);
		
		.save-button {
			width: 100%;
			height: 88rpx;
			background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
			border-radius: 24rpx;
			border: none;
			display: flex;
			align-items: center;
			justify-content: center;
			transition: all 0.3s ease;
			
			&:disabled {
				opacity: 0.6;
			}
			
			&:not(:disabled):active {
				transform: translateY(2rpx);
				box-shadow: 0 4rpx 12rpx rgba(102, 126, 234, 0.3);
			}
			
			.button-text {
				color: #fff;
				font-size: 32rpx;
				font-weight: 600;
			}
		}
	}
	
	// 自定义uni-forms样式
	:deep(.uni-forms-item__label) {
		font-size: 28rpx !important;
		font-weight: 500 !important;
		color: #333 !important;
	}
	
	:deep(.uni-forms-item__content) {
		.uni-easyinput__content {
			border-radius: 12rpx !important;
			background-color: #f8f9fa !important;
			border: 1rpx solid #e9ecef !important;
		}
		
		.uni-easyinput__content-input {
			font-size: 28rpx !important;
			color: #333 !important;
		}
		
		.uni-easyinput__placeholder-class {
			color: #999 !important;
		}
	}
	
	:deep(.checklist-group) {
		.checklist-box {
			margin-right: 30rpx !important;
			
			.radio__inner {
				border-color: #e9ecef !important;
			}
			
			.radio__inner-icon {
				background-color: #667eea !important;
			}
			
			.checklist-text {
				font-size: 28rpx !important;
				color: #333 !important;
			}
		}
	}
	
	:deep(.uni-data-select) {
		.uni-select {
			border-radius: 12rpx !important;
			background-color: #f8f9fa !important;
			border: 1rpx solid #e9ecef !important;
		}
		
		.uni-select__input-text {
			font-size: 28rpx !important;
			color: #333 !important;
		}
		
		.uni-select__input-placeholder {
			color: #999 !important;
		}
	}
	
	// 标签相关样式
	.labels-container {
		.selected-labels {
			margin-bottom: 20rpx;
			display: flex;
			flex-wrap: wrap;
			gap: 12rpx;
		}
		
		.preset-labels {
			margin-bottom: 20rpx;
			display: flex;
			flex-wrap: wrap;
			gap: 12rpx;
		}
		
		.label-tag {
			display: inline-flex;
			align-items: center;
			padding: 8rpx 16rpx;
			border-radius: 20rpx;
			font-size: 24rpx;
			transition: all 0.3s ease;
			cursor: pointer;
			
			&.selected {
				background-color: #667eea;
				color: #fff;
				
				.label-text {
					margin-right: 8rpx;
				}
				
				.remove-icon {
					font-size: 28rpx;
					font-weight: bold;
					opacity: 0.8;
					
					&:hover {
						opacity: 1;
					}
				}
			}
			
			&.preset {
				background-color: #f8f9fa;
				border: 1rpx solid #e9ecef;
				color: #666;
				
				&:active {
					background-color: #e9ecef;
				}
				
				&.disabled {
					opacity: 0.5;
					background-color: #f0f0f0;
					color: #ccc;
					cursor: not-allowed;
				}
			}
		}
		
		.custom-label-input {
			display: flex;
			align-items: center;
			gap: 12rpx;
			margin-bottom: 20rpx;
			
			:deep(.uni-easyinput) {
				flex: 1;
			}
			
			.add-label-btn {
				width: 60rpx;
				height: 60rpx;
				background-color: #667eea;
				border: none;
				border-radius: 12rpx;
				display: flex;
				align-items: center;
				justify-content: center;
				
				&:disabled {
					opacity: 0.5;
					background-color: #ccc;
				}
				
				.add-icon {
					color: #fff;
					font-size: 32rpx;
					font-weight: bold;
				}
			}
		}
		
		.label-tips {
			.tips-text {
				font-size: 22rpx;
				color: #999;
				line-height: 1.4;
			}
		}
	}
</style>