<template>
	<view class="container">
		<page-head :title="isEdit ? '编辑活动' : '创建活动'"></page-head>
		
		<view class="form-container">
			<uni-forms ref="form" :modelValue="formData" :rules="rules" label-width="80px">
				<!-- 活动名称 -->
				<uni-forms-item label="活动名称" name="name" required>
					<uni-easyinput 
						v-model="formData.name" 
						placeholder="请输入活动名称"
						:clearable="true"
					></uni-easyinput>
				</uni-forms-item>
				
				<!-- 活动描述 -->
				<uni-forms-item label="活动描述" name="description">
					<uni-easyinput 
						v-model="formData.description" 
						type="textarea" 
						placeholder="请输入活动描述"
						:clearable="true"
					></uni-easyinput>
				</uni-forms-item>
				
				<!-- 活动横幅 -->
				<uni-forms-item label="活动横幅" name="banner">
					<view class="banner-upload">
						<image 
							v-if="formData.banner" 
							:src="formData.banner" 
							class="banner-preview"
							mode="aspectFill"
							@click="previewBanner"
						></image>
						<view v-else class="banner-placeholder" @click="chooseBanner">
							<uni-icons type="camera" size="40" color="#999"></uni-icons>
							<text class="placeholder-text">点击上传横幅</text>
						</view>
						<view class="banner-actions" v-if="formData.banner">
							<button size="mini" @click="chooseBanner">重新选择</button>
							<button size="mini" type="warn" @click="removeBanner">删除</button>
						</view>
					</view>
				</uni-forms-item>
			
				<!-- 通知信息 -->
				<uni-forms-item label="通知信息" name="notification">
					<uni-easyinput 
						v-model="formData.notification" 
						type="textarea" 
						placeholder="活动通知信息"
						:clearable="true"
					></uni-easyinput>
				</uni-forms-item>
				
				<!-- 开放招募 -->
				<uni-forms-item label="公开招募" name="open_recruitment">
					<switch :checked="formData.open_recruitment" @change="switchChange" color="#007aff"></switch>
				</uni-forms-item>
			</uni-forms>
		</view>
		
		<!-- 操作按钮 -->
		<view class="button-area">
			<button type="primary" @click="submit" :loading="submitting">
				{{ isEdit ? '保存修改' : '创建活动' }}
			</button>
			<button @click="cancel">取消</button>
		</view>
	</view>
</template>

<script>
	import { api } from '@/api/api'
    import { upload } from '@/api/upload'
	
	export default {
		data() {
			return {
				isEdit: false,
				partyId: null,
				submitting: false,
				formData: {
					name: '',
					description: '',
					banner: '',
					notification: '',
					open_recruitment: true
				},
                bannerUploaded: false,
				rules: {
					name: {
						rules: [
							{ required: true, errorMessage: '请输入活动名称' },
							{ minLength: 2, maxLength: 50, errorMessage: '活动名称长度在2-50个字符之间' }
						]
					}
				}
			}
		},
		onLoad(options) {
			if (options.id) {
				this.isEdit = true
				this.partyId = options.id
				this.loadPartyData()
			}
		},
		methods: {
			// 加载活动数据（编辑模式）
			async loadPartyData() {
				try {
					const res = await api.getParty(this.partyId)
					const party = res.data.party
					this.formData = {
						name: party.name || '',
						description: party.description || '',
						banner: party.banner || '',
						notification: party.notification || '',
						open_recruitment: party.open_recruitment !== false
					}
				} catch (error) {
					uni.showToast({
						title: '加载失败',
						icon: 'none'
					})
				}
			},
			
			// 选择横幅图片
			chooseBanner() {
				uni.chooseImage({
					count: 1,
					sourceType: ['album', 'camera'],
					success: (res) => {
						const tempFilePath = res.tempFilePaths[0]
						this.uploadBanner(tempFilePath)
					}
				})
			},
			
			// 上传横幅图片
			async uploadBanner(filePath) {
				try {
                    console.log('选择横幅:', filePath)
                    upload(filePath).then(res => {
                        console.log('上传成功:', res)
                        this.formData.banner = res.data.urls[0]
                        this.bannerUploaded = true
                    }).catch(err => {
                        console.error('上传失败:', err)
                    })
				} catch (error) {
                    console.log('上传失败:', error)
					uni.hideLoading()
					uni.showToast({
						title: '上传失败',
						icon: 'none'
					})
				}
			},
			
			// 预览横幅
			previewBanner() {
				if (this.formData.banner) {
					uni.previewImage({
						urls: [this.formData.banner],
						current: this.formData.banner
					})
				}
			},
			
			// 删除横幅
			removeBanner() {
				uni.showModal({
					title: '确认删除',
					content: '确定要删除横幅图片吗？',
					success: (res) => {
						if (res.confirm) {
							this.formData.banner = ''
						}
					}
				})
			},
			
			// switch变化处理
			switchChange(e) {
				this.formData.open_recruitment = e.detail.value
			},
			
			// 验证表单
			validateForm() {
				return new Promise((resolve) => {
					this.$refs.form.validate((errors) => {
						if (errors == null || errors.length === 0) {
							resolve(true)
						} else {
							resolve(false)
						}
					})
				})
			},
			
			// 提交表单
			async submit() {
				const isValid = await this.validateForm()
				if (!isValid) return
				
				try {
					this.submitting = true
					
					const submitData = {
						name: this.formData.name,
						description: this.formData.description,
						notification: this.formData.notification,
						open_recruitment: this.formData.open_recruitment
					}

                    if (this.bannerUploaded) {
                        submitData.banner = this.formData.banner
                    }
					
					if (this.isEdit) {
						await api.updateParty(this.partyId, submitData)
						uni.showToast({
							title: '修改成功',
							icon: 'success'
						})
                        uni.navigateBack()
					} else {
						await api.createParty(submitData)
						uni.showToast({
							title: '创建成功',
							icon: 'success'
						})
                        uni.navigateBack()
					}
					
				} catch (error) {
					uni.showToast({
						title: this.isEdit ? '修改失败' : '创建失败',
						icon: 'none'
					})
				} finally {
					this.submitting = false
				}
			},
			
			// 取消操作
			cancel() {
				uni.showModal({
					title: '确认取消',
					content: '确定要取消吗？未保存的内容将丢失',
					success: (res) => {
						if (res.confirm) {
							uni.navigateBack()
						}
					}
				})
			}
		}
	}
</script>

<style>
	.container {
		padding: 20rpx;
		background-color: #f5f5f5;
		min-height: 100vh;
	}
	
	.form-container {
		background-color: #ffffff;
		border-radius: 12rpx;
		padding: 20rpx;
		margin-bottom: 20rpx;
	}
	
	.banner-upload {
		width: 100%;
	}
	
	.banner-preview {
		width: 100%;
		height: 300rpx;
		border-radius: 8rpx;
		margin-bottom: 20rpx;
	}
	
	.banner-placeholder {
		width: 100%;
		height: 300rpx;
		border: 2rpx dashed #dcdcdc;
		border-radius: 8rpx;
		display: flex;
		flex-direction: column;
		justify-content: center;
		align-items: center;
		margin-bottom: 20rpx;
	}
	
	.placeholder-text {
		margin-top: 20rpx;
		font-size: 28rpx;
		color: #999999;
	}
	
	.banner-actions {
		display: flex;
		gap: 20rpx;
	}
	
	.banner-actions button {
		flex: 1;
	}
	
	.button-area {
		padding: 0 20rpx;
	}
	
	.button-area button {
		margin-bottom: 20rpx;
		width: 100%;
	}
</style>