<template>
	<view class="container">
		<view class="header">
			<text class="title">分账明细</text>
			<text class="subtitle">{{ partyInfo.name || '活动分账' }}</text>
		</view>
		
		<!-- 总览信息 -->
		<view class="summary-card">
			<view class="summary-item">
				<text class="summary-label">总消费</text>
				<text class="summary-value total">¥{{ totalConsume.toFixed(2) }}</text>
			</view>
			<view class="summary-item">
				<text class="summary-label">参与人数</text>
				<text class="summary-value">{{ participants.length }}人</text>
			</view>
			<view class="summary-item">
				<text class="summary-label">转账笔数</text>
				<text class="summary-value transfer">{{ transfers.length }}笔</text>
			</view>
		</view>
		
		<!-- 个人账单 -->
		<view class="section">
			<view class="section-header">
				<uni-icons type="person" color="#007aff" size="20"></uni-icons>
				<text class="section-title">个人账单</text>
			</view>
			
			<view class="participants-list">
				<view 
					v-for="participant in participantBalances" 
					:key="participant.id"
					class="participant-card"
					:class="{ 'positive': participant.balance > 0, 'negative': participant.balance < 0, 'zero': participant.balance === 0 }"
				>
					<view class="participant-info">
						<image 
							class="participant-avatar" 
							:src="participant.avatar || '/static/avatar.png'"
							mode="aspectFill"
						/>
						<view class="participant-details">
							<text class="participant-name">{{ participant.name || participant.username }}</text>
							<view class="balance-details">
								<text class="consume-text">应承担：¥{{ participant.totalConsume.toFixed(2) }}</text>
								<text class="pay-text">实际付：¥{{ participant.totalPay.toFixed(2) }}</text>
							</view>
						</view>
					</view>
					
					<view class="balance-section">
						<view class="balance-amount" :class="getBalanceClass(participant.balance)">
							<text class="balance-prefix">{{ getBalancePrefix(participant.balance) }}</text>
							<text class="balance-value">¥{{ Math.abs(participant.balance).toFixed(2) }}</text>
						</view>
						<text class="balance-status">{{ getBalanceStatus(participant.balance) }}</text>
					</view>
				</view>
			</view>
		</view>
		
		<!-- 最优转账方案 -->
		<view class="section" v-if="transfers.length > 0">
			<view class="section-header">
				<uni-icons type="redo" color="#28a745" size="20"></uni-icons>
				<text class="section-title">最优转账方案</text>
				<view class="optimization-badge">
					<text class="badge-text">已优化</text>
				</view>
			</view>
			
			<view class="transfers-list">
				<view 
					v-for="(transfer, index) in transfers" 
					:key="index"
					class="transfer-card"
				>
					<view class="transfer-content">
						<view class="transfer-from">
							<image 
								class="transfer-avatar" 
								:src="transfer.from.avatar || '/static/avatar.png'"
								mode="aspectFill"
							/>
							<text class="transfer-name">{{ transfer.from.name }}</text>
						</view>
						
						<view class="transfer-middle">
							<uni-icons type="forward" color="#007aff" size="24"></uni-icons>
							<view class="transfer-amount">
								<text class="amount-value">¥{{ transfer.amount.toFixed(2) }}</text>
							</view>
						</view>
						
						<view class="transfer-to">
							<image 
								class="transfer-avatar" 
								:src="transfer.to.avatar || '/static/avatar.png'"
								mode="aspectFill"
							/>
							<text class="transfer-name">{{ transfer.to.name }}</text>
						</view>
					</view>
				</view>
			</view>
		</view>
		
		<!-- 无需转账 -->
		<view class="no-transfers" v-else>
			<uni-icons type="checkmarkempty" color="#28a745" size="48"></uni-icons>
			<text class="no-transfers-title">账单已平衡</text>
			<text class="no-transfers-subtitle">所有成员的账单都已结清，无需转账</text>
		</view>
		
		<!-- 操作按钮 -->
		<view class="button-group">
			<button class="back-btn" @click="goBack">返回</button>
			<button class="export-btn" type="primary" @click="exportDetails">导出明细</button>
		</view>
	</view>
</template>

<script>
	import { api } from '@/api/api'
	
	export default {
		data() {
			return {
				partyId: '',
				partyInfo: {},
				participants: [],
				participantBalances: [],
				transfers: [],
				totalConsume: 0
			}
		},
		
		onLoad(options) {
			this.partyId = options.partyId || options.id || ''
			if (this.partyId) {
				this.loadPartyData()
			}
		},
		
		methods: {
			// 加载活动数据
			async loadPartyData() {
				try {
					uni.showLoading({ title: '计算中...' })
					const response = await api.getParty(this.partyId)
					if (response.code == 0) {
						this.partyInfo = response.data.party
						this.participants = response.data.party.participants || []
						this.calculateBalances()
						this.calculateOptimalTransfers()
					}
				} catch (error) {
					console.error('加载活动数据失败:', error)
					uni.showToast({
						title: '加载失败',
						icon: 'none'
					})
				} finally {
					uni.hideLoading()
				}
			},
			
			// 计算每个参与者的余额
			calculateBalances() {
				this.participantBalances = []
				this.totalConsume = this.partyInfo.consume_total || 0
				
				this.participants.forEach(participant => {
					const shouldPay = this.partyInfo.consume_user_deduct?.[participant.id] || 0 // 应该承担的金额
					const actualPay = this.partyInfo.consume_user_pays?.[participant.id] || 0 // 实际支付的金额
					const balance = actualPay - shouldPay // 实付 - 应付，正数表示多付了，负数表示少付了
					
					this.participantBalances.push({
						id: participant.id,
						user_id: participant.user_id,
						name: participant.name || participant.username,
						avatar: participant.avatar,
						totalConsume: shouldPay, // 应承担金额
						totalPay: actualPay, // 实际支付金额
						balance: balance
					})
				})
				
				// 按余额排序，负数在前（欠钱的），正数在后（多付的）
				this.participantBalances.sort((a, b) => a.balance - b.balance)
			},
			
			// 计算最优转账方案（贪心算法）
			calculateOptimalTransfers() {
				this.transfers = []
				
				// 深拷贝余额数组，避免修改原数据
				const balances = this.participantBalances.map(p => ({
					...p,
					balance: p.balance
				}))
				
				// 过滤出需要收钱的人（余额为负）和需要付钱的人（余额为正）
				const debtors = balances.filter(p => p.balance < -0.01) // 欠钱的人
				const creditors = balances.filter(p => p.balance > 0.01) // 多付钱的人
				
				let debtorIndex = 0
				let creditorIndex = 0
				
				while (debtorIndex < debtors.length && creditorIndex < creditors.length) {
					const debtor = debtors[debtorIndex]
					const creditor = creditors[creditorIndex]
					
					// 计算转账金额（取绝对值较小的那个）
					const transferAmount = Math.min(Math.abs(debtor.balance), creditor.balance)
					
					// 创建转账记录
					this.transfers.push({
						from: {
							id: debtor.id,
							user_id: debtor.user_id,
							name: debtor.name,
							avatar: debtor.avatar
						},
						to: {
							id: creditor.id,
							user_id: creditor.user_id,
							name: creditor.name,
							avatar: creditor.avatar
						},
						amount: transferAmount
					})
					
					// 更新余额
					debtor.balance += transferAmount
					creditor.balance -= transferAmount
					
					// 如果某一方的余额已经归零，移动到下一个
					if (Math.abs(debtor.balance) < 0.01) {
						debtorIndex++
					}
					if (Math.abs(creditor.balance) < 0.01) {
						creditorIndex++
					}
				}
			},
			
			// 获取余额显示类别
			getBalanceClass(balance) {
				if (balance > 0.01) return 'positive'
				if (balance < -0.01) return 'negative'
				return 'zero'
			},
			
			// 获取余额前缀
			getBalancePrefix(balance) {
				if (balance > 0.01) return '+'
				if (balance < -0.01) return '-'
				return ''
			},
			
			// 获取余额状态文本
			getBalanceStatus(balance) {
				if (balance > 0.01) return '待收款'
				if (balance < -0.01) return '待付款'
				return '已结清'
			},
			
			// 导出明细
			exportDetails() {
				// 构建导出文本
				let exportText = `${this.partyInfo.name} - 分账明细\n\n`
				exportText += `总消费：¥${this.totalConsume.toFixed(2)}\n`
				exportText += `参与人数：${this.participants.length}人\n\n`
				
				exportText += '个人账单：\n'
				this.participantBalances.forEach(p => {
					exportText += `${p.name}：应承担¥${p.totalConsume.toFixed(2)}\n`
				})
				
				if (this.transfers.length > 0) {
					exportText += '\n转账方案：\n'
					this.transfers.forEach((t, index) => {
						exportText += `${index + 1}. ${t.from.name} → ${t.to.name}：¥${t.amount.toFixed(2)}\n`
					})
				}
				
				// 复制到剪贴板
				uni.setClipboardData({
					data: exportText,
					success: () => {
						uni.showToast({
							title: '已复制到剪贴板',
							icon: 'success'
						})
					}
				})
			},
			
			// 返回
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
		margin-bottom: 30rpx;
		
		.title {
			font-size: 36rpx;
			font-weight: bold;
			color: #333;
			display: block;
			margin-bottom: 8rpx;
		}
		
		.subtitle {
			font-size: 26rpx;
			color: #666;
		}
	}
	
	.summary-card {
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		border-radius: 20rpx;
		padding: 30rpx;
		margin-bottom: 30rpx;
		display: flex;
		justify-content: space-around;
		
		.summary-item {
			text-align: center;
			color: #fff;
			
			.summary-label {
				font-size: 24rpx;
				opacity: 0.9;
				display: block;
				margin-bottom: 8rpx;
			}
			
			.summary-value {
				font-size: 32rpx;
				font-weight: bold;
				
				&.total {
					font-size: 36rpx;
				}
				
				&.transfer {
					color: #ffeb3b;
				}
			}
		}
	}
	
	.section {
		margin-bottom: 30rpx;
		
		.section-header {
			display: flex;
			align-items: center;
			margin-bottom: 20rpx;
			gap: 12rpx;
			
			.section-title {
				font-size: 30rpx;
				font-weight: 600;
				color: #333;
				flex: 1;
			}
			
			.optimization-badge {
				background-color: #e8f5e8;
				border: 1rpx solid #28a745;
				border-radius: 12rpx;
				padding: 4rpx 12rpx;
				
				.badge-text {
					font-size: 20rpx;
					color: #28a745;
					font-weight: 500;
				}
			}
		}
	}
	
	.participants-list {
		.participant-card {
			background-color: #fff;
			border-radius: 16rpx;
			padding: 24rpx;
			margin-bottom: 16rpx;
			display: flex;
			justify-content: space-between;
			align-items: center;
			box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.08);
			border-left: 4rpx solid #e9ecef;
			
			&.positive {
				border-left-color: #28a745;
				background: linear-gradient(135deg, #f8fff9 0%, #ffffff 100%);
			}
			
			&.negative {
				border-left-color: #dc3545;
				background: linear-gradient(135deg, #fff8f8 0%, #ffffff 100%);
			}
			
			&.zero {
				border-left-color: #6c757d;
				background: linear-gradient(135deg, #f8f9fa 0%, #ffffff 100%);
			}
		}
	}
	
	.participant-info {
		display: flex;
		align-items: center;
		flex: 1;
		
		.participant-avatar {
			width: 80rpx;
			height: 80rpx;
			border-radius: 50%;
			margin-right: 20rpx;
			border: 3rpx solid #fff;
			box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.1);
		}
		
		.participant-details {
			.participant-name {
				font-size: 28rpx;
				font-weight: 600;
				color: #333;
				display: block;
				margin-bottom: 8rpx;
			}
			
			.balance-details {
				display: flex;
				gap: 20rpx;
				
				.consume-text, .pay-text {
					font-size: 24rpx;
					color: #666;
				}
			}
		}
	}
	
	.balance-section {
		text-align: right;
		
		.balance-amount {
			margin-bottom: 6rpx;
			
			.balance-prefix {
				font-size: 24rpx;
				font-weight: 600;
			}
			
			.balance-value {
				font-size: 32rpx;
				font-weight: bold;
			}
			
			&.positive {
				color: #28a745;
			}
			
			&.negative {
				color: #dc3545;
			}
			
			&.zero {
				color: #6c757d;
			}
		}
		
		.balance-status {
			font-size: 22rpx;
			color: #999;
		}
	}
	
	.transfers-list {
		.transfer-card {
			background-color: #fff;
			border-radius: 16rpx;
			padding: 24rpx;
			margin-bottom: 16rpx;
			box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.08);
			border: 1rpx solid #e9ecef;
		}
	}
	
	.transfer-content {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	
	.transfer-from, .transfer-to {
		display: flex;
		align-items: center;
		flex: 1;
		
		.transfer-avatar {
			width: 60rpx;
			height: 60rpx;
			border-radius: 50%;
			margin-right: 12rpx;
		}
		
		.transfer-name {
			font-size: 26rpx;
			color: #333;
			font-weight: 500;
		}
	}
	
	.transfer-to {
		justify-content: flex-end;
		
		.transfer-avatar {
			margin-right: 0;
			margin-left: 12rpx;
		}
	}
	
	.transfer-middle {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 8rpx;
		
		.transfer-amount {
			.amount-value {
				font-size: 28rpx;
				font-weight: bold;
				color: #007aff;
			}
		}
	}
	
	.no-transfers {
		text-align: center;
		padding: 80rpx 20rpx;
		background-color: #fff;
		border-radius: 16rpx;
		margin-bottom: 30rpx;
		
		.no-transfers-title {
			display: block;
			font-size: 32rpx;
			color: #28a745;
			font-weight: 600;
			margin: 20rpx 0 12rpx;
		}
		
		.no-transfers-subtitle {
			font-size: 26rpx;
			color: #666;
		}
	}
	
	.button-group {
		display: flex;
		gap: 20rpx;
		padding: 20rpx 0;
		
		.back-btn {
			flex: 1;
			height: 80rpx;
			border-radius: 40rpx;
			background-color: #f8f9fa;
			color: #666;
			border: none;
			font-size: 32rpx;
		}
		
		.export-btn {
			flex: 2;
			height: 80rpx;
			border-radius: 40rpx;
			font-size: 32rpx;
		}
	}
</style>