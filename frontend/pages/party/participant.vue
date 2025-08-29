<template>
	<view class="container">
		<page-head :title="'搭子管理'">
			<template v-slot:right>
				<view class="header-right">
					<uni-icons type="plus" size="24" color="#007aff" @click="showAddModal"></uni-icons>
				</view>
			</template>
		</page-head>
		
		<!-- 参与人员列表 -->
		<view class="participant-list">
			
			<view>
				<view 
					v-for="(participant, index) in participants" 
					:key="participant.id"
					class="participant-item"
				>
					<uni-swipe-action>
						<uni-swipe-action-item 
							:right-options="getSwipeOptions(participant)"
							@click="handleSwipeClick($event, participant, index)"
						>
							<view class="participant-content">
								<view class="participant-avatar">
									<image 
										:src="participant.avatar || '/static/avatar.png'" 
										mode="aspectFill"
										class="avatar"
									></image>
								</view>
								<view class="participant-info">
									<view class="participant-name">{{ participant.name }}</view>
									<view class="participant-meta">
										<text class="account-type" v-if="participant.user_id > 0">爱搭子号: {{ participant.user_id }}</text>
                                        <text class="account-type" v-else>虚拟搭子</text>
									</view>
								</view>
								<view class="participant-status">
									<uni-tag 
										:text="participant.user_id === party.owner_id ? '主理人' : '搭子'" 
										:type="participant.user_id === party.owner_id ? 'error' : 'primary'"
										size="mini"
									></uni-tag>
								</view>
							</view>
						</uni-swipe-action-item>
					</uni-swipe-action>
				</view>
			</view>

            <view class="empty-state">
				<uni-icons type="person" size="60" color="#ccc"></uni-icons>
				<text class="empty-text">可添加虚拟搭子</text>
				<button size="mini" type="primary" @click="showAddModal">添加</button>
			</view>
		</view>
		
		<!-- 统计信息 -->
		<view class="stats-section">
			<uni-card title="统计信息" :is-full="true">
				<view class="stats-content">
					<view class="stat-item">
						<text class="stat-label">总参与人数：</text>
						<text class="stat-value">{{ participants.length }}人</text>
					</view>
					<view class="stat-item">
						<text class="stat-label">主理人：</text>
						<text class="stat-value">{{ ownerName }}</text>
					</view>
				</view>
			</uni-card>
		</view>
		
		<!-- 添加参与者模态框 -->
		<uni-popup ref="addPopup" type="center" :mask-click="true">
			<view class="add-modal">
				<view class="modal-header">
					<text class="modal-title">添加虚拟搭子</text>
					<uni-icons type="closeempty" size="20" @click="hideAddModal"></uni-icons>
				</view>
				<view class="modal-body">
					<uni-forms ref="addForm" :modelValue="addForm" :rules="addRules">
						<uni-forms-item label="名称" name="name" required>
							<uni-easyinput 
								v-model="addForm.name" 
								placeholder="请输入名称"
								:clearable="true"
							></uni-easyinput>
						</uni-forms-item>
					</uni-forms>
				</view>
				<view class="modal-footer">
					<button @click="hideAddModal">取消</button>
					<button type="primary" @click="addParticipant" :loading="adding">添加</button>
				</view>
			</view>
		</uni-popup>
	</view>
</template>

<script>
	import { api } from '@/api/api'
	import { mapState } from 'vuex'
	
	export default {
		data() {
			return {
				partyId: null,
				party: {},
				participants: [],
				loading: false,
				adding: false,
				addForm: {
					user_id: ''
				},
				addRules: {
					user_id: {
						rules: [
							{ required: true, errorMessage: '请输入用户ID' },
							{ pattern: /^\d+$/, errorMessage: '用户ID必须为数字' }
						]
					}
				}
			}
		},
		computed: {
			...mapState(['user']),
			ownerName() {
				const owner = this.participants.find(p => p.user_id === this.party.owner_id)
				return owner ? owner.name : '未知'
			}
		},
		onLoad(options) {
			if (options.id) {
				this.partyId = options.id
				this.loadData()
			} else {
				uni.showToast({
					title: '缺少活动ID',
					icon: 'none'
				})
				setTimeout(() => {
					uni.navigateBack()
				}, 1500)
			}
		},
		methods: {
			// 加载数据
			async loadData() {
				try {
					this.loading = true
					
					// 获取活动信息
					const partyRes = await api.getParty(this.partyId)
					this.party = partyRes.data.party
					
					// 检查权限（只有主理人可以管理）
					if (this.party.owner_id !== this.user.id) {
						uni.showToast({
							title: '没有管理权限',
							icon: 'none'
						})
						setTimeout(() => {
							uni.navigateBack()
						}, 1500)
						return
					}
					
					// 获取参与者列表
					this.participants = this.party.participants || []
					
					
				} catch (error) {
					uni.showToast({
						title: '加载失败',
						icon: 'none'
					})
				} finally {
					this.loading = false
				}
			},
			
			// // 加载参与者详细信息
			// async loadParticipantDetails() {
			// 	const promises = this.participants.map(async (participant) => {
			// 		try {
			// 			const res = await api.getUserInfo(participant.user_id)
			// 			participant.name = res.data.user.name
			// 			participant.avatar = res.data.user.avatar
			// 		} catch (error) {
			// 			participant.name = `用户${participant.user_id}`
			// 			participant.avatar = '/static/avatar.png'
			// 		}
			// 	})
				
			// 	await Promise.all(promises)
			// },
			
			// 获取滑动操作选项
			getSwipeOptions(participant) {
				// 主理人不能被删除
				if (participant.user_id === this.party.owner_id) {
					return []
				}
				
				return [
					{
						text: '删除',
						style: {
							backgroundColor: '#dd524d'
						}
					}
				]
			},
			
			// 处理滑动操作点击
			handleSwipeClick(e, participant, index) {
				if (e.index === 0) { // 删除操作
					this.confirmRemoveParticipant(participant, index)
				}
			},
			
			// 确认删除参与者
			confirmRemoveParticipant(participant, index) {
				uni.showModal({
					title: '确认删除',
					content: `确定要将 ${participant.name} 移出活动吗？`,
					success: (res) => {
						if (res.confirm) {
							this.removeParticipant(participant, index)
						}
					}
				})
			},
			
			// 删除参与者
			async removeParticipant(participant, index) {
				try {
					await api.deleteParticipant(this.partyId, participant.id)
					
					// 从列表中移除
					this.participants.splice(index, 1)
					
					uni.showToast({
						title: '删除成功',
						icon: 'success'
					})
				} catch (error) {
					uni.showToast({
						title: '删除失败',
						icon: 'none'
					})
				}
			},
			
			// 显示添加模态框
			showAddModal() {
				this.addForm.user_id = ''
				this.$refs.addPopup.open()
			},
			
			// 隐藏添加模态框
			hideAddModal() {
				this.$refs.addPopup.close()
			},
			
			// 添加参与者
			async addParticipant() {
				// 验证表单
				const isValid = await this.validateAddForm()
				if (!isValid) return
				
				try {
					this.adding = true
					const name = this.addForm.name

					// 调用API添加参与者
					await api.addParticipant(this.partyId, {"name": name})

					// 重新加载数据
					await this.loadData()
					
					uni.showToast({
						title: '添加成功',
						icon: 'success'
					})
					
					this.hideAddModal()
					
				} catch (error) {
					uni.showToast({
						title: '添加失败',
						icon: 'none'
					})
				} finally {
					this.adding = false
				}
			},
			
			// 验证添加表单
			validateAddForm() {
				return new Promise((resolve) => {
					this.$refs.addForm.validate((errors) => {
						resolve(errors == null || errors.length === 0)
					})
				})
			},
			
			// 格式化时间
			formatTime(timestamp) {
				if (!timestamp) return '未知'
				const date = new Date(timestamp * 1000)
				const year = date.getFullYear()
				const month = String(date.getMonth() + 1).padStart(2, '0')
				const day = String(date.getDate()).padStart(2, '0')
				return `${year}-${month}-${day}`
			}
		}
	}
</script>

<style>
	.container {
		background-color: #f5f5f5;
		min-height: 100vh;
	}
	
	.header-right {
		padding: 10rpx;
		cursor: pointer;
	}
	
	.participant-list {
		padding: 20rpx;
	}
	
	.empty-state {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		padding: 100rpx 40rpx;
		background-color: #ffffff;
		border-radius: 12rpx;
	}
	
	.empty-text {
		margin: 20rpx 0;
		font-size: 28rpx;
		color: #999999;
	}
	
	.participant-item {
		margin-bottom: 20rpx;
		border-radius: 12rpx;
		overflow: hidden;
		background-color: #ffffff;
	}
	
	.participant-content {
		display: flex;
		align-items: center;
		padding: 20rpx;
		background-color: #ffffff;
	}
	
	.participant-avatar {
		margin-right: 20rpx;
	}
	
	.avatar {
		width: 80rpx;
		height: 80rpx;
		border-radius: 50%;
		border: 2rpx solid #eeeeee;
	}
	
	.participant-info {
		flex: 1;
	}
	
	.participant-name {
		font-size: 32rpx;
		font-weight: bold;
		color: #333333;
		margin-bottom: 8rpx;
	}
	
	.participant-meta {
		font-size: 26rpx;
		color: #999999;
	}
	
	.participant-status {
		margin-left: 20rpx;
	}
	
	.stats-section {
		padding: 0 20rpx 20rpx;
	}
	
	.stats-content {
		padding: 20rpx 0;
	}
	
	.stat-item {
		display: flex;
		justify-content: space-between;
		margin-bottom: 15rpx;
		font-size: 28rpx;
	}
	
	.stat-label {
		color: #666666;
	}
	
	.stat-value {
		color: #333333;
		font-weight: bold;
	}
	
	/* 模态框样式 */
	.add-modal {
		width: 600rpx;
		background-color: #ffffff;
		border-radius: 12rpx;
		overflow: hidden;
	}
	
	.modal-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 30rpx;
		border-bottom: 1rpx solid #eeeeee;
	}
	
	.modal-title {
		font-size: 32rpx;
		font-weight: bold;
		color: #333333;
	}
	
	.modal-body {
		padding: 30rpx;
	}
	
	.form-tip {
		margin-top: 20rpx;
		padding: 15rpx;
		background-color: #f8f9fa;
		border-radius: 8rpx;
	}
	
	.form-tip text {
		font-size: 24rpx;
		color: #666666;
	}
	
	.modal-footer {
		display: flex;
		gap: 20rpx;
		padding: 20rpx 30rpx 30rpx;
	}
	
	.modal-footer button {
		flex: 1;
	}
</style>