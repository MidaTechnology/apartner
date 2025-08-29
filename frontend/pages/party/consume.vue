<template>
	<view class="container">
		<view class="header">
			<text class="title">添加消费记录</text>
			<text class="subtitle">记录活动中的各项消费，方便后续分摊</text>
		</view>
		
		<view class="form-container">
			<uni-forms ref="consumeForm" :model="formData" :rules="rules" labelWidth="100px">
				<!-- 消费标题 -->
				<uni-forms-item label="消费标题" required name="title">
					<uni-easyinput 
						v-model="formData.title" 
						placeholder="请输入消费标题，如：午餐费用" 
						maxlength="50"
					/>
				</uni-forms-item>

				<!-- 消费类型 -->
				<uni-forms-item label="消费类型" required name="consume_type">
					<uni-data-select 
						v-model="formData.consume_type"
						:localdata="consumeTypes"
						placeholder="请选择消费类型"
					/>
				</uni-forms-item>
				
				<!-- 消费金额 -->
				<uni-forms-item label="消费金额" required name="amount">
					<uni-easyinput 
						v-model="formData.amount" 
						type="number"
						placeholder="请输入消费金额"
						:input-border="false"
					>
						<template #right>
							<text class="currency">元</text>
						</template>
					</uni-easyinput>
				</uni-forms-item>

				<!-- 备注 -->
				<uni-forms-item label="备注" name="remark">
					<uni-easyinput 
						type="textarea" 
						v-model="formData.remark" 
						placeholder="请输入备注信息（可选）"
						maxlength="200"
						:auto-height="true"
					/>
				</uni-forms-item>

				<!-- 分摊参与者 -->
				<uni-forms-item label="分摊参与者" name="split_participant_ids">
					<view class="participants-section">
						<view class="participants-tip">
							<uni-icons type="info" color="#999" size="16"></uni-icons>
							<text class="tip-text">不选择任何成员将默认全员均摊</text>
						</view>
						
						<view class="selected-summary" v-if="selectedParticipants.length > 0">
							<text class="summary-text">已选择 {{selectedParticipants.length}} 人分摊此消费</text>
						</view>
						
						<view class="participants-grid" v-if="participants.length > 0">
							<view 
								class="participant-card" 
								v-for="participant in participants" 
								:key="participant.id"
								:class="{ 'selected': isParticipantSelected(participant.id) }"
								@click="toggleParticipant(participant)"
							>
								<view class="card-content">
									<image 
										class="participant-avatar" 
										:src="participant.avatar || '/static/avatar.png'"
										mode="aspectFill"
									/>
									<text class="participant-name">{{participant.name || participant.username}}</text>
									<view class="check-icon">
										<uni-icons 
											:type="isParticipantSelected(participant.id) ? 'checkmarkempty' : ''" 
											color="#fff"
											size="16"
										/>
									</view>
								</view>
							</view>
						</view>
						
						<view class="no-participants" v-else>
							<uni-icons type="person" color="#ccc" size="48"></uni-icons>
							<text class="no-data-text">暂无可选择的参与者</text>
						</view>
					</view>
				</uni-forms-item>
			</uni-forms>
		</view>
		
		<!-- 操作按钮 -->
		<view class="button-group">
			<button class="cancel-btn" @click="goBack">取消</button>
			<button class="submit-btn" type="primary" @click="submitConsume">保存</button>
		</view>
	</view>
</template>

<script>
	import { api } from '@/api/api'
	
	export default {
		data() {
			return {
				partyId: '', // 从路由参数获取
				formData: {
					title: '',
					consume_type: '',
					amount: '',
					remark: '',
					split_participant_ids: []
				},
				
				// 消费类型选项
                consumeTypes: [
                    { value: 0, text: '其它' },
                    { value: 1, text: '餐饮' },
                    { value: 2, text: '酒店' },
                    { value: 3, text: '交通' },
                    { value: 4, text: '娱乐' },
                    { value: 5, text: '服务' },
                    { value: 6, text: '礼品' }
				],
				
				// 活动参与者列表
				participants: [],
				selectedParticipants: [],
				
				// 表单验证规则
				rules: {
					title: {
						rules: [{
							required: true,
							errorMessage: '请输入消费标题'
						}, {
							minLength: 1,
							maxLength: 50,
							errorMessage: '标题长度在1-50个字符之间'
						}]
					},
					consume_type: {
						rules: [{
							required: true,
							errorMessage: '请选择消费类型'
						}]
					},
					amount: {
						rules: [{
							required: true,
							errorMessage: '请输入消费金额'
						}, {
							pattern: /^\d+(\.\d{1,2})?$/,
							errorMessage: '请输入正确的金额格式'
						}]
					}
				}
			}
		},
		
		onLoad(options) {
			this.partyId = options.partyId || ''
			if (this.partyId) {
				this.loadParticipants()
			}
		},
		
		methods: {
			// 加载活动参与者
			async loadParticipants() {
				try {
					console.log('加载参与者:', this.partyId)
					uni.showLoading({ title: '加载中...' })
					const res = await api.getParty(this.partyId)
                    this.participants = res.data.party.participants || []
                    console.log('加载参与者成功:', res.data.party.participants)
				} catch (error) {
					console.error('加载参与者失败:', error)
					uni.showToast({
						title: '加载参与者失败',
						icon: 'none'
					})
				} finally {
					uni.hideLoading()
				}
			},
			
			// 切换参与者选择状态
			toggleParticipant(participant) {
				const index = this.selectedParticipants.findIndex(p => p.id === participant.id)
				if (index > -1) {
					// 取消选择
					this.selectedParticipants.splice(index, 1)
				} else {
					// 选择
					this.selectedParticipants.push(participant)
				}
				// 更新表单数据
				this.formData.split_participant_ids = this.selectedParticipants.map(p => p.id)
			},
			
			// 检查参与者是否被选中
			isParticipantSelected(participantId) {
				return this.selectedParticipants.some(p => p.id === participantId)
			},
			
			// 提交消费记录
			async submitConsume() {
				try {
					// 表单验证
					await this.$refs.consumeForm.validate()
					
					// 构建提交数据
					const submitData = {
						title: this.formData.title,
						consume_type: this.formData.consume_type,
						amount: parseFloat(this.formData.amount),
						remark: this.formData.remark || ''
					}

                    if (this.formData.split_participant_ids.length > 0) {
                        submitData.split_participant_ids = this.formData.split_participant_ids
                    }
					
					uni.showLoading({ title: '保存中...' })
                    api.addConsume(this.partyId, submitData).then(res => {
                        uni.showToast({
                            title: '保存成功',
                            icon: 'success'
                        })
                        // 延迟返回上一页
						setTimeout(() => {
							uni.navigateBack()
						}, 1500)
                    })
					
				} catch (error) {
					console.error('保存消费记录失败:', error)
					uni.showToast({
						title: error.message || '保存失败',
						icon: 'none'
					})
				} finally {
					uni.hideLoading()
				}
			},
			
			// 返回上一页
			goBack() {
				uni.navigateBack()
			}
		}
	}
</script>

<style lang="scss" scoped>
	.container {
		padding: 20rpx;
		background-color: #f8f9fa;
		min-height: 100vh;
	}
	
	.header {
		text-align: center;
		margin-bottom: 40rpx;
		
		.title {
			font-size: 36rpx;
			font-weight: bold;
			color: #333;
			display: block;
			margin-bottom: 10rpx;
		}
		
		.subtitle {
			font-size: 28rpx;
			color: #666;
		}
	}
	
	.form-container {
		background-color: #fff;
		border-radius: 16rpx;
		padding: 30rpx;
		margin-bottom: 40rpx;
		box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.1);
	}
	
	.currency {
		color: #666;
		font-size: 28rpx;
	}
	
	.participants-section {
		.participants-tip {
			display: flex;
			align-items: center;
			padding: 16rpx 20rpx;
			background-color: #f8f9fa;
			border-radius: 8rpx;
			margin-bottom: 20rpx;
			
			.tip-text {
				font-size: 24rpx;
				color: #666;
				margin-left: 8rpx;
			}
		}
		
		.selected-summary {
			text-align: center;
			padding: 12rpx 0;
			margin-bottom: 20rpx;
			
			.summary-text {
				font-size: 26rpx;
				color: #007aff;
				font-weight: 500;
			}
		}
		
		.participants-grid {
			display: grid;
			grid-template-columns: repeat(auto-fill, minmax(200rpx, 1fr));
			gap: 16rpx;
		}
		
		.participant-card {
			position: relative;
			background-color: #fff;
			border: 2rpx solid #e5e5e5;
			border-radius: 12rpx;
			overflow: hidden;
			transition: all 0.3s ease;
			
			&.selected {
				border-color: #007aff;
				background-color: #007aff;
				color: #fff;
				
				.participant-name {
					color: #fff;
				}
				
				.check-icon {
					opacity: 1;
				}
			}
			
			&:active {
				transform: scale(0.95);
			}
		}
		
		.card-content {
			position: relative;
			padding: 24rpx 16rpx;
			text-align: center;
			
			.participant-avatar {
				width: 80rpx;
				height: 80rpx;
				border-radius: 50%;
				margin-bottom: 12rpx;
				border: 3rpx solid #fff;
				box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.1);
			}
			
			.participant-name {
				font-size: 24rpx;
				color: #333;
				font-weight: 500;
				word-break: break-all;
				transition: color 0.3s ease;
			}
			
			.check-icon {
				position: absolute;
				top: 12rpx;
				right: 12rpx;
				width: 32rpx;
				height: 32rpx;
				background-color: #007aff;
				border-radius: 50%;
				display: flex;
				align-items: center;
				justify-content: center;
				opacity: 0;
				transition: opacity 0.3s ease;
			}
		}
		
		.no-participants {
			text-align: center;
			padding: 80rpx 0;
			
			.no-data-text {
				display: block;
				margin-top: 20rpx;
				color: #999;
				font-size: 28rpx;
			}
		}
	}
	
	.button-group {
		display: flex;
		gap: 20rpx;
		padding: 0 20rpx;
		
		.cancel-btn {
			flex: 1;
			height: 80rpx;
			border-radius: 40rpx;
			background-color: #f8f9fa;
			color: #666;
			border: none;
			font-size: 32rpx;
		}
		
		.submit-btn {
			flex: 2;
			height: 80rpx;
			border-radius: 40rpx;
			font-size: 32rpx;
		}
	}
</style>