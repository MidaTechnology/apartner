<template>
	<view class="container">
		<!-- 页面标题 -->
		<view class="header-section">
			<view class="header-content">
				<text class="page-title">活动行程</text>
				<text class="page-subtitle">查看详细行程安排</text>
			</view>
		</view>
		
		<!-- 行程列表 -->
		<view class="itinerary-section" v-if="itineraryList && itineraryList.length > 0">
			<view 
				class="itinerary-item" 
				v-for="(item, index) in itineraryList" 
				:key="index"
			>
				<!-- 时间轴 -->
				<view class="timeline">
					<view class="timeline-dot"></view>
					<view class="timeline-line" v-if="index < itineraryList.length - 1"></view>
				</view>
				
				<!-- 行程内容 -->
				<view class="itinerary-content">
					<!-- 时间信息 -->
					<view class="time-info">
						<text class="start-time">{{ formatTime(item.start_time) }}</text>
						<text class="time-separator">-</text>
						<text class="end-time">{{ formatTime(item.end_time) }}</text>
					</view>
					
					<!-- 标题和描述 -->
					<view class="content-info">
						<text class="item-title">{{ item.title }}</text>
						<text class="item-description" v-if="item.description">{{ item.description }}</text>
						<view class="item-remark" v-if="item.remark">
							<text class="remark-label">备注：</text>
							<text class="remark-text">{{ item.remark }}</text>
						</view>
					</view>
				</view>
			</view>
		</view>
		
		<!-- 空状态 -->
		<view class="empty-state" v-else-if="!isLoading">
			<view class="empty-icon">📅</view>
			<text class="empty-title">暂无行程安排</text>
			<text class="empty-subtitle">活动主理人在下方可以提交建议，AI 将为您生成行程</text>
		</view>
		
		<!-- 加载状态 -->
		<view class="loading-state" v-if="isLoading">
			<uni-load-more status="loading" content-text="加载中..."></uni-load-more>
		</view>
		
		<!-- AI 建议输入区域 -->
		<view class="suggestion-section" v-if="party && party.owner_id == user.id">
			<view class="section-title">
				<text class="title-text">💡 AI 行程建议</text>
				<text class="title-desc">描述您的需求，AI 将为您优化行程安排</text>
			</view>
			
			<view class="suggestion-input">
				<view class="input-container">
					<uni-easyinput 
						type="textarea" 
						v-model="suggestionText" 
						placeholder="请输入您的建议或需求，例如：
• 希望增加更多户外活动
• 调整时间安排，下午有空闲时间
• 加入美食体验环节
• 安排拍照时间..."
						:styles="textareaStyles"
						maxlength="500"
						:auto-height="true"
					/>
					
					<!-- 录音按钮 -->
					<view class="voice-input-button" @click="openVoiceRecorder">
						<uni-icons type="mic" color="#667eea" size="24"></uni-icons>
						<text class="voice-button-text">语音输入</text>
					</view>
				</view>
				
				<view class="char-count">
					<text class="count-text">{{ suggestionText.length }}/500</text>
				</view>
			</view>
			
			<button 
				class="submit-button" 
				@click="submitAISuggestion" 
				:disabled="isSubmitting || !suggestionText.trim()"
			>
				<text class="button-text">
					{{ isSubmitting ? 'AI 生成中...' : '🤖 AI 生成行程' }}
				</text>
			</button>
		</view>
		
		<!-- AI录音弹窗 -->
		<uni-popup ref="voiceRecorder" type="center" :mask-click="false" backgroundColor="transparent">
			<view class="voice-recorder-overlay" @touchmove.stop>
				<view class="voice-recorder-container" @click.stop>
					<!-- 关闭按钮 -->
					<view class="close-button" @click="closeVoiceRecorder">
						<uni-icons type="close" color="#fff" size="24"></uni-icons>
					</view>
					
					<!-- 标题区域 -->
					<view class="recorder-header">
						<text class="recorder-title">语音输入</text>
						<text class="recorder-subtitle">{{ recordingStatus }}</text>
					</view>
					
					<!-- 录音按钮区域 -->
					<view class="recorder-main">
						<view class="voice-waves" v-if="isRecording">
							<view class="wave wave-1"></view>
							<view class="wave wave-2"></view>
							<view class="wave wave-3"></view>
							<view class="wave wave-4"></view>
						</view>
						
						<view 
							class="record-button" 
							:class="{ 'recording': isRecording }"
							@touchstart="startRecording"
							@touchend="stopRecording"
							@touchcancel="stopRecording"
						>
							<view class="button-inner">
								<uni-icons 
									:type="isRecording ? 'sound-filled' : 'sound'" 
									color="#fff" 
									size="48"
								></uni-icons>
							</view>
							<view class="ripple" v-if="isRecording"></view>
						</view>
						
						<view class="recording-time" v-if="isRecording">
							{{ formatRecordingTime(recordingTime) }}
						</view>
					</view>
					
					<!-- 提示文字 -->
					<view class="recorder-tips">
						<text class="tip-text">{{ isRecording ? '松开完成录音' : '按住开始录音' }}</text>
					</view>
					
					<!-- 录音结果展示 -->
					<view class="recording-result" v-if="audioFilePath && !isRecording">
						<view class="result-header" v-if="!isTranscribing && !isTranscribed">
							<uni-icons type="checkmarkempty" color="#28a745" size="20"></uni-icons>
							<text class="result-title">录音完成，正在转换...</text>
						</view>
						<view class="result-header" v-if="isTranscribing">
							<uni-icons type="loop" color="#667eea" size="20"></uni-icons>
							<text class="result-title">AI转换中...</text>
						</view>
						<view class="result-header" v-if="isTranscribed">
							<uni-icons type="checkmarkempty" color="#28a745" size="20"></uni-icons>
							<text class="result-title">{{ transcriptionText || '我不太清楚您说了什么，请重说 ~~' }}</text>
						</view>
						
						<!-- 操作按钮 -->
						<view class="voice-actions" v-if="isTranscribed">
							<button 
								class="voice-action-btn cancel-btn" 
								@click="closeVoiceRecorder"
							>
								<text class="action-text">取消</text>
							</button>
							<button 
								class="voice-action-btn confirm-btn" 
								:disabled="!transcriptionText.trim()"
								@click="confirmVoiceInput"
							>
								<text class="action-text">确认</text>
							</button>
						</view>
					</view>
				</view>
			</view>
		</uni-popup>
	</view>
</template>

<script>
	import { api } from '@/api/api'
	import whisper from '@/api/whisper'
	import { mapState } from 'vuex'

	export default {
		data() {
			return {
				partyId: '',
                party: null,
				itineraryList: [],
				suggestionText: '',
				isLoading: false,
				isSubmitting: false,
				textareaStyles: {
					borderColor: '#e9ecef',
					borderRadius: '12rpx',
					backgroundColor: '#f8f9fa',
					minHeight: '200rpx'
				},
				// 录音相关数据
				isRecording: false,
				isTranscribing: false,
				isTranscribed: false,
				transcriptionText: '',
				audioFilePath: '',
				recordingTime: 0,
				recordingTimer: null,
				recordedChunks: [],
				mediaRecorder: null,
				recorderManager: null,
				isClosingRecorder: false
			}
		},

		computed: {
			...mapState(['user']),
			
			recordingStatus() {
				if (this.isRecording) {
					return '正在录音中...';
				} else if (this.isTranscribing) {
					return 'AI转换中...';
				} else if (this.isTranscribed) {
					return '转换完成';
				} else {
					return '点击开始录音';
				}
			}
        },
		
		onLoad(options) {
			if (options.id) {
				this.partyId = options.id;
                this.loadParty();
				this.loadItinerary();
			} else {
				uni.showToast({
					title: '缺少活动ID',
					icon: 'none'
				});
				setTimeout(() => {
					uni.navigateBack();
				}, 1500);
			}
		},
		
		methods: {
            // 加载活动信息
            async loadParty() {
                try {
					this.isLoading = true;
					const res = await api.getParty(this.partyId);
					this.party = res.data.party || null;
					console.log('加载的活动数据:', this.party);
				} catch (error) {
					console.error('加载行程失败:', error);
					uni.showToast({
						title: '加载失败',
						icon: 'none'
					});
				} finally {
					this.isLoading = false;
				} 
            },
			// 加载行程信息
			async loadItinerary() {
				try {
					this.isLoading = true;
					const res = await api.getItinerary(this.partyId);
					this.itineraryList = res.data.itinerary || [];
					console.log('加载的行程数据:', this.itineraryList);
				} catch (error) {
					console.error('加载行程失败:', error);
					uni.showToast({
						title: '加载失败',
						icon: 'none'
					});
				} finally {
					this.isLoading = false;
				}
			},
			
			// 提交 AI 建议
			async submitAISuggestion() {
				if (!this.suggestionText.trim()) {
					uni.showToast({
						title: '请输入建议内容',
						icon: 'none'
					});
					return;
				}
				
				try {
					this.isSubmitting = true;
					uni.showLoading({ title: 'AI 生成中...' });
					
					await api.aiItinerary(this.partyId, this.suggestionText.trim());
					
					uni.showToast({
						title: 'AI 生成成功',
						icon: 'success'
					});
					
					// 清空输入框
					this.suggestionText = '';
					
					// 重新加载行程
					setTimeout(() => {
						this.loadItinerary();
					}, 1500);
					
				} catch (error) {
					console.error('AI 生成失败:', error);
					uni.showToast({
						title: 'AI 生成失败，请重试',
						icon: 'none'
					});
				} finally {
					this.isSubmitting = false;
					uni.hideLoading();
				}
			},
			
			// 格式化时间
			formatTime(timestamp) {
				if (!timestamp) return '';
				
				const date = new Date(timestamp * 1000);
				const hours = String(date.getHours()).padStart(2, '0');
				const minutes = String(date.getMinutes()).padStart(2, '0');
				
				return `${hours}:${minutes}`;
			},
			
			// 格式化日期时间（如果需要显示日期）
			formatDateTime(timestamp) {
				if (!timestamp) return '';
				
				const date = new Date(timestamp * 1000);
				const month = String(date.getMonth() + 1).padStart(2, '0');
				const day = String(date.getDate()).padStart(2, '0');
				const hours = String(date.getHours()).padStart(2, '0');
				const minutes = String(date.getMinutes()).padStart(2, '0');
				
				return `${month}-${day} ${hours}:${minutes}`;
			},
			
			// ========== 录音相关方法 ==========
			
			// 打开录音弹窗
			openVoiceRecorder() {
				this.resetRecordingState();
				this.$refs.voiceRecorder.open();
			},
			
			// 关闭录音弹窗
			closeVoiceRecorder() {
				if (this.isClosingRecorder) return;
				this.isClosingRecorder = true;
				
				// 停止录音
				if (this.isRecording) {
					this.isRecording = false;
					this.clearRecordingTimer();
					
					// #ifdef MP-WEIXIN
					if (this.recorderManager) {
						try {
							this.recorderManager.stop();
						} catch (e) {
							console.log('停止录音失败:', e);
						}
					}
					// #endif
				}
				
				this.resetRecordingState();
				this.$refs.voiceRecorder.close();
				
				setTimeout(() => {
					this.isClosingRecorder = false;
				}, 100);
			},
			
			// 重置录音状态
			resetRecordingState() {
				this.audioFilePath = '';
				this.recordingTime = 0;
				this.isTranscribing = false;
				this.isTranscribed = false;
				this.transcriptionText = '';
				this.clearRecordingTimer();
			},
			
			// 开始录音
			async startRecording() {
				if (this.isRecording) return;
				
				// #ifdef MP-WEIXIN
				try {
					const setting = await uni.getSetting();
					if (setting.authSetting['scope.record'] === false) {
						uni.showModal({
							title: '需要录音权限',
							content: '使用语音输入功能需要录音权限，请在设置中开启',
							confirmText: '去设置',
							success: (res) => {
								if (res.confirm) {
									uni.openSetting();
								}
							}
						});
						return;
					}
				} catch (e) {
					console.log('检查权限失败:', e);
				}
				// #endif
				
				this.resetRecordingState();
				
				// #ifdef H5
				await this.startH5Recording();
				// #endif
				
				// #ifdef MP-WEIXIN
				this.startWeixinRecording();
				// #endif
				
				this.isRecording = true;
				this.startRecordingTimer();
			},
			
			// #ifdef H5
			async startH5Recording() {
				try {
					const stream = await navigator.mediaDevices.getUserMedia({ 
						audio: {
							sampleRate: 16000,
							channelCount: 1,
							echoCancellation: true,
							noiseSuppression: true
						} 
					});
					
					this.mediaRecorder = new MediaRecorder(stream, {
						mimeType: 'audio/webm;codecs=opus'
					});
					
					this.recordedChunks = [];
					
					this.mediaRecorder.ondataavailable = (event) => {
						if (event.data.size > 0) {
							this.recordedChunks.push(event.data);
						}
					};
					
					this.mediaRecorder.onstop = () => {
						const blob = new Blob(this.recordedChunks, { 
							type: 'audio/webm;codecs=opus' 
						});
						this.audioFilePath = URL.createObjectURL(blob);
						this.isRecording = false;
						this.clearRecordingTimer();
						
						stream.getTracks().forEach(track => track.stop());
					};
					
					this.mediaRecorder.onerror = (event) => {
						console.error('H5录音错误', event);
						this.isRecording = false;
						this.clearRecordingTimer();
						uni.showToast({
							title: '录音失败',
							icon: 'none'
						});
					};
					
					this.mediaRecorder.start();
					
				} catch (error) {
					console.error('获取麦克风权限失败', error);
					uni.showModal({
						title: '提示',
						content: '请允许使用麦克风权限以便录音',
						showCancel: false
					});
				}
			},
			// #endif
			
			// #ifdef MP-WEIXIN
			startWeixinRecording() {
				if (!this.recorderManager) {
					this.initRecorderManager();
				}
				
				try {
					this.recorderManager.start({
						duration: 60000,
						sampleRate: 16000,
						numberOfChannels: 1,
						encodeBitRate: 96000,
						format: 'mp3'
					});
				} catch (err) {
					console.error('开始录音失败:', err);
					this.isRecording = false;
					this.clearRecordingTimer();
					uni.showToast({
						title: '录音启动失败',
						icon: 'none'
					});
				}
			},
			
			// 初始化录音管理器
			initRecorderManager() {
				this.recorderManager = uni.getRecorderManager();
				
				this.recorderManager.onStart(() => {
					console.log('录音开始');
				});
				
				this.recorderManager.onStop((res) => {
					console.log('录音停止', res);
					this.audioFilePath = res.tempFilePath;
					this.isRecording = false;
					this.clearRecordingTimer();
					
					setTimeout(() => {
						if (this.audioFilePath) {
							this.transcribeAudio();
						}
					}, 500);
				});
				
				this.recorderManager.onError((err) => {
					console.error('录音错误:', err);
					this.isRecording = false;
					this.clearRecordingTimer();
					uni.showToast({
						title: '录音失败',
						icon: 'none'
					});
				});
			},
			// #endif
			
			// 停止录音
			stopRecording() {
				if (!this.isRecording) return;
				
				// #ifdef H5
				if (this.mediaRecorder && this.mediaRecorder.state === 'recording') {
					this.mediaRecorder.stop();
				}
				// #endif
				
				// #ifdef MP-WEIXIN
				if (this.recorderManager) {
					try {
						this.recorderManager.stop();
					} catch (err) {
						console.error('停止录音失败:', err);
						this.isRecording = false;
						this.clearRecordingTimer();
						uni.showToast({
							title: '录音停止异常',
							icon: 'none'
						});
						return;
					}
				}
				// #endif
				
				this.isRecording = false;
				this.clearRecordingTimer();
				
				setTimeout(() => {
					if (this.audioFilePath) {
						this.transcribeAudio();
					}
				}, 500);
			},
			
			// 录音计时器
			startRecordingTimer() {
				this.recordingTimer = setInterval(() => {
					this.recordingTime += 1;
					if (this.recordingTime >= 60) {
						this.stopRecording();
					}
				}, 1000);
			},
			
			clearRecordingTimer() {
				if (this.recordingTimer) {
					clearInterval(this.recordingTimer);
					this.recordingTimer = null;
				}
			},
			
			formatRecordingTime(seconds) {
				const mins = Math.floor(seconds / 60);
				const secs = seconds % 60;
				return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
			},
			
			// 转换音频为文字
			async transcribeAudio() {
				if (!this.audioFilePath) return;
				
				this.isTranscribing = true;
				
				try {
					uni.showLoading({ title: '转换中...' });
					
					const result = await whisper.transcribe(this.audioFilePath, {
						encode: true,
						task: 'transcribe',
						language: 'zh',
						output: 'txt'
					});
					
					uni.hideLoading();
					this.isTranscribing = false;
					
					if (result.success) {
						this.isTranscribed = true;
						this.transcriptionText = result.text.trim();
						console.log('转换成功，文字内容:', result.text);
					} else {
						this.isTranscribed = true;
						this.transcriptionText = '';
						console.log('转换失败:', result.message);
						uni.showToast({
							title: '转换失败，请重试',
							icon: 'none'
						});
					}
					
				} catch (error) {
					uni.hideLoading();
					this.isTranscribing = false;
					console.error('语音转换错误:', error);
					
					uni.showToast({
						title: '转换失败，请重试',
						icon: 'none'
					});
				}
			},
			
			// 确认语音输入
			confirmVoiceInput() {
				if (this.transcriptionText && this.transcriptionText.trim()) {
					// 如果已有文字，追加到现有内容
					if (this.suggestionText.trim()) {
						this.suggestionText += '\n' + this.transcriptionText.trim();
					} else {
						this.suggestionText = this.transcriptionText.trim();
					}
					
					// 限制字符数
					if (this.suggestionText.length > 500) {
						this.suggestionText = this.suggestionText.substring(0, 500);
						uni.showToast({
							title: '内容已达到字数限制',
							icon: 'none'
						});
					}
				}
				
				this.closeVoiceRecorder();
			}
		}
	}
</script>

<style lang="scss" scoped>
	.container {
		background-color: #f8f9fa;
		min-height: 100vh;
		padding-bottom: 40rpx;
	}
	
	.header-section {
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		padding: 40rpx 30rpx;
		
		.header-content {
			text-align: center;
			
			.page-title {
				display: block;
				color: #fff;
				font-size: 36rpx;
				font-weight: 600;
				margin-bottom: 12rpx;
			}
			
			.page-subtitle {
				color: rgba(255, 255, 255, 0.8);
				font-size: 26rpx;
			}
		}
	}
	
	.itinerary-section {
		padding: 30rpx;
	}
	
	.itinerary-item {
		display: flex;
		margin-bottom: 30rpx;
		
		&:last-child {
			margin-bottom: 0;
		}
	}
	
	.timeline {
		position: relative;
		width: 40rpx;
		display: flex;
		flex-direction: column;
		align-items: center;
		margin-right: 30rpx;
		
		.timeline-dot {
			width: 20rpx;
			height: 20rpx;
			background-color: #667eea;
			border-radius: 50%;
			border: 4rpx solid #fff;
			box-shadow: 0 2rpx 8rpx rgba(102, 126, 234, 0.3);
			z-index: 2;
		}
		
		.timeline-line {
			flex: 1;
			width: 2rpx;
			background-color: #e9ecef;
			margin-top: 8rpx;
			min-height: 100rpx;
		}
	}
	
	.itinerary-content {
		flex: 1;
		background-color: #fff;
		border-radius: 16rpx;
		padding: 24rpx;
		box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.08);
	}
	
	.time-info {
		display: flex;
		align-items: center;
		margin-bottom: 16rpx;
		
		.start-time,
		.end-time {
			font-size: 24rpx;
			font-weight: 600;
			color: #667eea;
			background-color: #f0f4ff;
			padding: 6rpx 12rpx;
			border-radius: 8rpx;
		}
		
		.time-separator {
			margin: 0 12rpx;
			color: #999;
			font-size: 24rpx;
		}
	}
	
	.content-info {
		.item-title {
			display: block;
			font-size: 30rpx;
			font-weight: 600;
			color: #333;
			margin-bottom: 12rpx;
			line-height: 1.4;
		}
		
		.item-description {
			display: block;
			font-size: 26rpx;
			color: #666;
			line-height: 1.5;
			margin-bottom: 12rpx;
		}
		
		.item-remark {
			background-color: #fef3e2;
			border-left: 4rpx solid #f59e0b;
			padding: 12rpx 16rpx;
			border-radius: 8rpx;
			
			.remark-label {
				font-size: 24rpx;
				font-weight: 600;
				color: #92400e;
				margin-right: 8rpx;
			}
			
			.remark-text {
				font-size: 24rpx;
				color: #92400e;
				line-height: 1.4;
			}
		}
	}
	
	.empty-state {
		text-align: center;
		padding: 100rpx 30rpx;
		
		.empty-icon {
			font-size: 120rpx;
			margin-bottom: 30rpx;
		}
		
		.empty-title {
			display: block;
			font-size: 32rpx;
			font-weight: 600;
			color: #333;
			margin-bottom: 12rpx;
		}
		
		.empty-subtitle {
			font-size: 26rpx;
			color: #999;
			line-height: 1.4;
		}
	}
	
	.loading-state {
		padding: 60rpx;
		text-align: center;
	}
	
	.suggestion-section {
		margin: 30rpx;
		background-color: #fff;
		border-radius: 20rpx;
		padding: 30rpx;
		box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.08);
	}
	
	.section-title {
		margin-bottom: 24rpx;
		text-align: center;
		
		.title-text {
			display: block;
			font-size: 32rpx;
			font-weight: 600;
			color: #333;
			margin-bottom: 8rpx;
		}
		
		.title-desc {
			font-size: 24rpx;
			color: #666;
			line-height: 1.4;
		}
	}
	
	.suggestion-input {
		position: relative;
		margin-bottom: 24rpx;
		
		.input-container {
			position: relative;
		}
		
		.voice-input-button {
			position: absolute;
			bottom: 12rpx;
			right: 12rpx;
			display: flex;
			align-items: center;
			gap: 6rpx;
			padding: 8rpx 12rpx;
			background-color: #fff;
			border: 1rpx solid #e9ecef;
			border-radius: 20rpx;
			box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.1);
			z-index: 10;
			
			&:active {
				background-color: #f8f9fa;
			}
			
			.voice-button-text {
				font-size: 22rpx;
				color: #667eea;
				font-weight: 500;
			}
		}
		
		.char-count {
			position: absolute;
			bottom: 12rpx;
			left: 16rpx;
			
			.count-text {
				font-size: 20rpx;
				color: #999;
			}
		}
	}
	
	.submit-button {
		width: 100%;
		height: 88rpx;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		border-radius: 20rpx;
		border: none;
		display: flex;
		align-items: center;
		justify-content: center;
		transition: all 0.3s ease;
		
		&:disabled {
			opacity: 0.6;
			background: #ccc;
		}
		
		&:not(:disabled):active {
			transform: translateY(2rpx);
			box-shadow: 0 4rpx 12rpx rgba(102, 126, 234, 0.3);
		}
		
		.button-text {
			color: #fff;
			font-size: 30rpx;
			font-weight: 600;
		}
	}
	
	// 自定义 uni-easyinput 样式
	:deep(.uni-easyinput__content) {
		border-radius: 12rpx !important;
		background-color: #f8f9fa !important;
		border: 1rpx solid #e9ecef !important;
		padding-bottom: 40rpx !important; // 为字符计数留出空间
	}
	
	:deep(.uni-easyinput__content-textarea) {
		font-size: 26rpx !important;
		color: #333 !important;
		line-height: 1.5 !important;
	}
	
	:deep(.uni-easyinput__placeholder-class) {
		color: #999 !important;
		line-height: 1.5 !important;
	}
	
	// 录音弹窗样式
	.voice-recorder-overlay {
		position: fixed;
		top: 0;
		left: 0;
		right: 0;
		bottom: 0;
		background: rgba(0, 0, 0, 0.8);
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 40rpx;
	}
	
	.voice-recorder-container {
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		border-radius: 32rpx;
		padding: 60rpx 40rpx;
		width: 100%;
		max-width: 600rpx;
		position: relative;
		box-shadow: 0 20rpx 60rpx rgba(0, 0, 0, 0.3);
	}
	
	.close-button {
		position: absolute;
		top: 20rpx;
		right: 20rpx;
		width: 60rpx;
		height: 60rpx;
		border-radius: 50%;
		background: rgba(255, 255, 255, 0.2);
		display: flex;
		align-items: center;
		justify-content: center;
		backdrop-filter: blur(10rpx);
		
		&:active {
			background: rgba(255, 255, 255, 0.3);
		}
	}
	
	.recorder-header {
		text-align: center;
		margin-bottom: 60rpx;
		
		.recorder-title {
			display: block;
			color: #fff;
			font-size: 36rpx;
			font-weight: 600;
			margin-bottom: 12rpx;
		}
		
		.recorder-subtitle {
			color: rgba(255, 255, 255, 0.8);
			font-size: 26rpx;
		}
	}
	
	.recorder-main {
		display: flex;
		flex-direction: column;
		align-items: center;
		margin-bottom: 40rpx;
	}
	
	.voice-waves {
		display: flex;
		align-items: center;
		gap: 8rpx;
		margin-bottom: 40rpx;
		
		.wave {
			width: 6rpx;
			background: rgba(255, 255, 255, 0.6);
			border-radius: 3rpx;
			animation: wave-animation 1.5s ease-in-out infinite;
			
			&.wave-1 {
				height: 20rpx;
				animation-delay: 0s;
			}
			
			&.wave-2 {
				height: 40rpx;
				animation-delay: 0.2s;
			}
			
			&.wave-3 {
				height: 60rpx;
				animation-delay: 0.4s;
			}
			
			&.wave-4 {
				height: 40rpx;
				animation-delay: 0.6s;
			}
		}
	}
	
	@keyframes wave-animation {
		0%, 100% {
			transform: scaleY(1);
		}
		50% {
			transform: scaleY(1.5);
		}
	}
	
	.record-button {
		position: relative;
		width: 160rpx;
		height: 160rpx;
		background: rgba(255, 255, 255, 0.2);
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		transition: all 0.3s ease;
		border: 4rpx solid rgba(255, 255, 255, 0.3);
		margin-bottom: 30rpx;
		
		&.recording {
			background: rgba(255, 87, 87, 0.8);
			border-color: rgba(255, 255, 255, 0.5);
			transform: scale(1.1);
			box-shadow: 0 0 40rpx rgba(255, 87, 87, 0.5);
		}
		
		&:active {
			transform: scale(0.95);
		}
		
		.button-inner {
			width: 120rpx;
			height: 120rpx;
			border-radius: 50%;
			background: rgba(255, 255, 255, 0.9);
			display: flex;
			align-items: center;
			justify-content: center;
			transition: all 0.3s ease;
		}
		
		.ripple {
			position: absolute;
			top: 50%;
			left: 50%;
			width: 200rpx;
			height: 200rpx;
			border: 2rpx solid rgba(255, 255, 255, 0.5);
			border-radius: 50%;
			transform: translate(-50%, -50%);
			animation: ripple-animation 1.5s ease-out infinite;
		}
	}
	
	@keyframes ripple-animation {
		0% {
			opacity: 1;
			transform: translate(-50%, -50%) scale(0.8);
		}
		100% {
			opacity: 0;
			transform: translate(-50%, -50%) scale(1.5);
		}
	}
	
	.recording-time {
		font-size: 32rpx;
		font-weight: 600;
		color: #fff;
		text-shadow: 0 2rpx 4rpx rgba(0, 0, 0, 0.3);
		font-family: 'Monaco', 'Menlo', monospace;
	}
	
	.recorder-tips {
		text-align: center;
		margin-bottom: 40rpx;
		
		.tip-text {
			color: rgba(255, 255, 255, 0.8);
			font-size: 24rpx;
		}
	}
	
	.recording-result {
		background: rgba(255, 255, 255, 0.1);
		border-radius: 20rpx;
		padding: 30rpx;
		backdrop-filter: blur(10rpx);
		
		.result-header {
			display: flex;
			align-items: center;
			gap: 12rpx;
			margin-bottom: 20rpx;
			
			.result-title {
				color: #fff;
				font-size: 26rpx;
				line-height: 1.4;
				flex: 1;
			}
		}
	}
	
	.voice-actions {
		display: flex;
		gap: 20rpx;
		margin-top: 20rpx;
		
		.voice-action-btn {
			flex: 1;
			height: 72rpx;
			border-radius: 16rpx;
			border: none;
			display: flex;
			align-items: center;
			justify-content: center;
			font-size: 26rpx;
			font-weight: 500;
			
			&.cancel-btn {
				background: rgba(255, 255, 255, 0.2);
				
				.action-text {
					color: #fff;
				}
			}
			
			&.confirm-btn {
				background: rgba(255, 255, 255, 0.9);
				
				&:disabled {
					opacity: 0.5;
				}
				
				.action-text {
					color: #333;
				}
			}
		}
	}
</style>
