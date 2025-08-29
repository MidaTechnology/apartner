<template>
	<view class="empty-state-container" v-if="selected_party_index < 0">
		<view class="empty-state-content">
			<!-- Logo和欢迎信息 -->
			<view class="welcome-section">
				<image class="app-logo" src="/static/logo.png" mode="aspectFit"></image>
				<text class="welcome-title">{{title}}</text>
				<text class="welcome-subtitle">开始你的搭子之旅</text>
			</view>
			
			<!-- 引导卡片 -->
			<view class="guide-cards">
				<view class="guide-card create-card" @click="createActivity">
					<view class="card-icon create-icon">
						<uni-icons type="plus" color="#fff" size="24"></uni-icons>
					</view>
					<view class="card-content">
						<text class="card-title">创建活动</text>
						<text class="card-subtitle">发起一个新的活动，邀请朋友一起参与</text>
					</view>
					<view class="card-arrow">
						<uni-icons type="forward" color="#667eea" size="16"></uni-icons>
					</view>
				</view>
				
				<view class="guide-card join-card" @click="findActivity">
					<view class="card-icon join-icon">
						<uni-icons type="search" color="#fff" size="24"></uni-icons>
					</view>
					<view class="card-content">
						<text class="card-title">发现活动</text>
						<text class="card-subtitle">浏览并加入感兴趣的活动</text>
					</view>
					<view class="card-arrow">
						<uni-icons type="forward" color="#52c41a" size="16"></uni-icons>
					</view>
				</view>
			</view>
		</view>
	</view>
	<view v-else>
		<view class="content-wrapper">
			<!-- 美化的页面头部 -->
			<view class="custom-page-head">
				<view class="page-head-content">
					<view class="party-title-section">
						<view v-if="party_list[selected_party_index].name" class="loaded-content">
							<text class="party-title">{{ party_list[selected_party_index].name }}</text>
							<view class="party-meta">
								<view class="party-date">
									<uni-icons type="calendar" color="rgba(255,255,255,0.7)" size="14"></uni-icons>
									<text class="date-text">{{ formatPartyDate(party_list[selected_party_index].start_time) }}</text>
								</view>
							</view>
						</view>
						<view v-else class="loading-content">
							<view class="loading-title skeleton"></view>
							<view class="loading-meta">
								<view class="loading-status skeleton"></view>
								<view class="loading-date skeleton"></view>
							</view>
						</view>
					</view>
					<view class="party-actions">
						<view class="share-button" @click="shareParty">
							<uni-icons type="redo" color="#fff" size="18"></uni-icons>
						</view>
						<view class="more-button" @click="showMoreActions">
							<uni-icons type="more-filled" color="#fff" size="18"></uni-icons>
						</view>
					</view>
				</view>
			</view>
			
			<view class="main-content">
				<view class="swiper-container">
				<swiper 
					class="main-swiper" 
					circular 
					:indicator-dots="hasMultipleImages" 
					:indicator-color="'rgba(255,255,255,0.5)'"
					:indicator-active-color="'#667eea'"
					:autoplay="hasMultipleImages" 
					:interval="4000" 
					:duration="800"
				>
					<!-- 主横幅图片 -->
					<swiper-item>
						<view class="swiper-item-wrapper" @click="previewImages(0)">
							<image 
								class="swiper-image" 
								:src="party_list[selected_party_index].banner || '/static/banner.png'" 
								mode="aspectFill"
								:lazy-load="true"
							/>
							<view class="image-overlay">
								<view class="image-badge main-badge">
									<uni-icons type="star-filled" color="#fff" size="14"></uni-icons>
									<text class="badge-text">活动横幅</text>
								</view>
							</view>
						</view>
					</swiper-item>
					
					<!-- 活动图片集 -->
					<swiper-item v-for="(image, index) in party_list[selected_party_index].images" :key="`img-${index}`">
						<view class="swiper-item-wrapper" @click="previewImages(index + 1)">
							<image 
								class="swiper-image" 
								:src="image || '/static/banner.png'" 
								mode="aspectFill"
								:lazy-load="true"
							/>
							<view class="image-overlay">
								<view class="image-badge photo-badge">
									<uni-icons type="camera-filled" color="#fff" size="14"></uni-icons>
									<text class="badge-text">精彩瞬间</text>
								</view>
								<view class="image-count">{{ index + 1 }}/{{ (party_list[selected_party_index].images || []).length }}</view>
							</view>
						</view>
					</swiper-item>
					
					<!-- 空状态提示（当没有活动图片时） -->
					<swiper-item v-if="!party_list[selected_party_index].images || party_list[selected_party_index].images.length === 0">
						<view class="swiper-item-wrapper empty-photos" @click="isPartyMember ? uploadPhoto() : null">
							<view class="empty-photos-content">
								<uni-icons type="camera" color="#ccc" size="48"></uni-icons>
								<text class="empty-title">还没有活动照片</text>
								<text v-if="isPartyMember" class="empty-subtitle">点击添加精彩瞬间</text>
								<text v-else class="empty-subtitle">等待成员分享照片</text>
							</view>
						</view>
					</swiper-item>
				</swiper>
				
				<!-- 图片数量指示器 -->
				<view v-if="party_list[selected_party_index].images && party_list[selected_party_index].images.length > 0" class="image-counter">
					<uni-icons type="image-filled" color="#667eea" size="16"></uni-icons>
					<text class="counter-text">{{ (party_list[selected_party_index].images || []).length + 1 }} 张照片</text>
				</view>
			</view>
			
			<uni-notice-bar 
				v-if="party_list[selected_party_index].notification" 
				show-icon 
				scrollable 
				:text="party_list[selected_party_index].notification"
				background-color="#f0f4ff"
				color="#667eea"
				class="custom-notice-bar"
			/>
			<view class="full-width-card">
				<!-- 主理人信息卡片 -->
				<view class="organizer-card">
					<view class="organizer-header">
						<view class="organizer-avatar-wrapper">
							<image 
								class="organizer-avatar" 
								:src="party_list[selected_party_index].owner?.avatar || '/static/avatar.png'" 
								mode="aspectFill"
							></image>
							<view class="organizer-badge">
								<text class="badge-text">主理人</text>
							</view>
						</view>
						<view class="organizer-info">
							<text class="organizer-name">{{ party_list[selected_party_index].owner?.name || '未知用户' }}</text>
							<text class="organizer-bio">{{ party_list[selected_party_index].owner?.bio || '这个人很懒，什么都没有留下~' }}</text>
						</view>
						<view class="organizer-action">
							<view class="contact-button">
								<uni-icons type="chat" color="#667eea" size="18"></uni-icons>
							</view>
						</view>
					</view>
					<view class="organizer-description">
						<text class="description-text">{{ party_list[selected_party_index].description || '暂无详细信息' }}</text>
					</view>
				</view>
				
				<!-- 参与者信息卡片 -->
				<view class="participants-card" @click="handleParticipantsClick">
					<view class="participants-header">
						<view class="header-left">
							<uni-icons type="person-filled" color="#28a745" size="20"></uni-icons>
							<text class="participants-title">搭子们</text>
							<view class="participants-count">
								<text class="count-text">{{ (party_list[selected_party_index].participants || []).length }}</text>
							</view>
						</view>
						<view class="header-right">
							<view v-if="party_list[selected_party_index].owner_id == user.id" class="manage-button">
								<uni-icons type="settings" color="#667eea" size="16"></uni-icons>
								<text class="manage-text">管理</text>
							</view>
							<view v-else class="capacity-display">
								<text class="capacity-text">
									{{ (party_list[selected_party_index].participants || []).length }}/{{ party_list[selected_party_index].capacity || '∞' }}
								</text>
							</view>
						</view>
					</view>
					
					<view class="participants-content" v-if="party_list[selected_party_index].participants && party_list[selected_party_index].participants.length > 0">
						<view class="participants-grid">
							<view 
								v-for="(participant, index) in party_list[selected_party_index].participants.slice(0, 8)" 
								:key="participant.id"
								class="participant-item"
							>
								<view class="participant-avatar-wrapper">
									<image 
										class="participant-avatar"
										:src="participant.avatar || '/static/avatar.png'"
										mode="aspectFill"
									></image>
									<view v-if="participant.user_id === user.id" class="self-indicator">
										<text class="self-text">我</text>
									</view>
								</view>
								<text class="participant-name">{{ participant.name || '用户' + (index + 1) }}</text>
							</view>
							
							<!-- 显示更多参与者 -->
							<view v-if="(party_list[selected_party_index].participants || []).length > 8" class="more-participants">
								<view class="more-avatar">
									<text class="more-text">+{{ (party_list[selected_party_index].participants || []).length - 8 }}</text>
								</view>
								<text class="more-label">更多</text>
							</view>
						</view>
					</view>
					
					<view class="empty-participants" v-else>
						<uni-icons type="person" color="#ccc" size="32"></uni-icons>
						<text class="empty-text">暂无参与者</text>
					</view>
				</view>
				<uni-card :title="'活动消费'" :isFull="true">
					<view class="consume-info">
						<view class="consume-grid">
							<view class="consume-item total">
								<view class="consume-label">
									<uni-icons type="wallet" color="#FF6B35" size="18"></uni-icons>
									<text class="label-text">总计消费</text>
								</view>
								<view class="consume-amount total-amount">
									¥{{ (party_list[selected_party_index].consume_total || 0).toFixed(2) }}
								</view>
							</view>
							
							<view class="consume-item">
								<view class="consume-label">
									<uni-icons type="person" color="#007AFF" size="18"></uni-icons>
									<text class="label-text">我的消费</text>
								</view>
								<view class="consume-amount">
									¥{{ (userOwnConsume || 0).toFixed(2) }}
								</view>
							</view>
							
							<view class="consume-item">
								<view class="consume-label">
									<uni-icons type="checkmarkempty" color="#28A745" size="18"></uni-icons>
									<text class="label-text">我需承担</text>
								</view>
								<view class="consume-amount deduct-amount">
									¥{{ (userOwnConsumeDeduct || 0).toFixed(2) }}
								</view>
							</view>
						</view>
					</view>
				</uni-card>
				<uni-card :title="'消费明细'" :isFull="true">
					<view class="consume-detail" v-if="party_list[selected_party_index].consumes && party_list[selected_party_index].consumes.length > 0">
						<uni-swipe-action-item 
							v-for="(consume, index) in party_list[selected_party_index].consumes" 
							:key="consume.id"
							:right-options="getSwipeOptions(consume)"
							@click="handleSwipeClick($event, consume)"
						>
							<view class="consume-card">
								<view class="consume-header">
									<view class="consume-title-section">
										<text class="consume-title">{{ consume.title }}</text>
										<view class="consume-type-badge" :class="getConsumeTypeClass(consume.consume_type)">
											<text class="type-text">{{ getConsumeTypeText(consume.consume_type) }}</text>
										</view>
									</view>
									<view class="consume-amount-section">
										<text class="amount">¥{{ (consume.amount || 0).toFixed(2) }}</text>
									</view>
								</view>
								
								<view class="consume-meta">
									<view class="meta-item">
										<uni-icons type="person" color="#999" size="14"></uni-icons>
										<text class="meta-text">消费者：{{ getParticipantName(consume.participant_id) }}</text>
									</view>
									<view class="meta-item">
										<uni-icons type="calendar" color="#999" size="14"></uni-icons>
										<text class="meta-text">{{ formatConsumeTime(consume.created_at) }}</text>
									</view>
								</view>
								
								<view class="consume-participants" v-if="consume.split_participant_ids && (consume.split_participant_ids || []).length > 0">
									<text class="participants-label">分摊成员：</text>
									<view class="participants-avatars">
										<image 
											v-for="participant_id in consume.split_participant_ids" 
											:key="participant_id"
											class="participant-mini-avatar"
											:src="'/static/avatar.png'"
											mode="aspectFill"
										/>
										<view v-if="(consume.split_participant_ids || []).length > 5" class="more-count">
											<text>+{{ (consume.split_participant_ids || []).length - 5 }}</text>
										</view>
									</view>
								</view>
								
								<view class="consume-remark" v-if="consume.remark">
									<uni-icons type="chat" color="#999" size="14"></uni-icons>
									<text class="remark-text">{{ consume.remark }}</text>
								</view>
							</view>
						</uni-swipe-action-item>
					</view>
					<view class="no-consume" v-else>
						<uni-icons type="wallet" color="#ccc" size="48"></uni-icons>
						<text class="no-data-text">暂无消费记录</text>
						<text class="no-data-tip">点击右下角记账按钮添加消费</text>
					</view>
				</uni-card>
			</view>
			
			<!-- 精美的广告位/推广区域 -->
			<view class="promotion-section">

				<!-- 功能推荐卡片 -->
				<view class="feature-grid">
					<view class="feature-item" @click="navigateToSplit">
						<view class="feature-icon gradient-blue">
							<uni-icons type="wallet" color="#fff" size="24"></uni-icons>
						</view>
						<text class="feature-title">智能分账</text>
						<text class="feature-desc">AI智能计算费用</text>
					</view>
					<view class="feature-item" @click="navigateToItinerary">
						<view class="feature-icon gradient-green">
							<uni-icons type="location" color="#fff" size="24"></uni-icons>
						</view>
						<text class="feature-title">行程规划</text>
						<text class="feature-desc">AI智能规划行程</text>
					</view>
				</view>

				<view class="promotion-card">
					<view class="promotion-background">
						<view class="bg-circle circle-1"></view>
						<view class="bg-circle circle-2"></view>
						<view class="bg-circle circle-3"></view>
					</view>
					<view class="promotion-content">
						<view class="promotion-icon">
							<uni-icons type="star-filled" color="#FFD700" size="32"></uni-icons>
						</view>
						<view class="promotion-text">
							<text class="promotion-title">广告位招租</text>
							<text class="promotion-subtitle">澳门新葡京第一家最好吃的香酥荷官上线啦！性感鸡柳, 在线发牌, 同城交友, 这里有您意想不到的精彩 ~</text>
						</view>
						<view class="promotion-action">
							<view class="invite-button" @click="showInviteOptions">
								<uni-icons type="redo" color="#fff" size="16"></uni-icons>
								<!-- <text class="invite-text">邀请</text> -->
							</view>
						</view>
					</view>
				</view>
			</view>

			<!-- 废话信息 -->
			<view class="copyright-info">
				<text class="copyright-text"> 爱搭子 Demo 测试 </text>
			</view>
			</view>
		</view>
	</view>
	<uni-drawer ref="parties" mode="left" :width="320" @change="change($event,'parties')">
		<view class="drawer-container" @touchmove.stop>
			<!-- 抽屉头部 -->
			<view class="drawer-header">
				<view class="header-content">
					<view class="header-title-section">
						<uni-icons type="home-filled" color="#667eea" size="20"></uni-icons>
						<text class="drawer-title">我的活动</text>
					</view>
					<view class="close-button" @click="closeParties('parties')" @tap="closeParties('parties')">
						<uni-icons type="close" color="#999" size="18"></uni-icons>
					</view>
				</view>
				<view class="header-subtitle">
					<text class="subtitle-text">共 {{ party_list.length }} 个活动</text>
				</view>
			</view>
			
			<!-- 活动列表 -->
			<scroll-view class="party-list" scroll-y="true">
				<view 
					v-for="(party, index) in party_list" 
					:key="party.id" 
					class="party-item"
					:class="{ active: index === selected_party_index }"
					@click="selectParty(index)"
					@tap="selectParty(index)"
				>
					<view class="party-item-content" @click.stop @tap.stop>
						<view class="party-info" @click="selectParty(index)" @tap="selectParty(index)">
							<view class="party-name-row">
								<text class="party-name">{{ party.name }}</text>
								<view v-if="index === selected_party_index" class="current-indicator">
									<uni-icons type="checkmarkempty" color="#fff" size="12"></uni-icons>
								</view>
							</view>
							<view class="party-meta-info">
								<view class="meta-item">
									<uni-icons type="person" color="#999" size="12"></uni-icons>
									<text class="meta-text">{{ party.owner?.name || '加载中...' }}</text>
								</view>
								<view class="meta-item">
									<uni-icons type="calendar" color="#999" size="12"></uni-icons>
									<text class="meta-text">{{ formatTimestamp(party.start_time) }}</text>
								</view>
							</view>
							<text class="party-description">{{ party.description || '暂无详细信息' }}</text>
						</view>
						<view class="party-status-badge" :class="getPartyStatusClass(party)" @click="selectParty(index)" @tap="selectParty(index)">
							<text class="status-badge-text">{{ getPartyStatusText(party) }}</text>
						</view>
					</view>
					<view v-if="index === selected_party_index" class="active-line"></view>
				</view>
			</scroll-view>
			
			<!-- 创建按钮 -->
			<view class="drawer-footer">
				<navigator url="/pages/party/create" class="create-button-wrapper">
					<view class="create-button">
						<uni-icons type="plus" color="#fff" size="18"></uni-icons>
						<text class="create-button-text">创建新活动</text>
					</view>
				</navigator>
			</view>
		</view>
	</uni-drawer>
	<view>
		<!-- AI录音弹窗 -->
		<uni-popup ref="ai-recorder" type="center" :mask-click="false" backgroundColor="transparent">
			<view class="voice-recorder-overlay" @touchmove.stop>
				<view class="voice-recorder-container" @click.stop>
					<!-- 关闭按钮 -->
					<view class="close-button" @click="closeVoiceRecorder" @tap="closeVoiceRecorder">
						<uni-icons type="close" color="#fff" size="24"></uni-icons>
					</view>
					
					<!-- 标题区域 -->
					<view class="recorder-header">
						<text class="recorder-title">AI速记</text>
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
						<text class="tip-text">{{ isRecording ? '松开自动转文字' : '按住开始录音' }}</text>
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
							<text class="result-title">{{ transcriptionText == '' ? '我不太清楚您说了什么，请重说 ~~' : transcriptionText }}</text>
						</view>
						
						<!-- 发送AI笔记按钮 -->
						<view class="ai-note-actions" v-if="isTranscribed && transcriptionText && transcriptionText.length >= 5">
							<button 
								class="ai-note-btn" 
								:class="{ 'disabled': isSendingNote || transcriptionText.length < 5 }"
								:disabled="isSendingNote || transcriptionText.length < 5"
								@click="sendAiNote"
								@tap="sendAiNote"
							>
								<uni-icons type="cloud-upload" :color="transcriptionText.length >= 5 ? '#fff' : '#ccc'" size="16"></uni-icons>
								<text class="ai-note-text">{{ isSendingNote ? '发送中...' : '发送笔记' }}</text>
							</button>
						</view>
					</view>
				</view>
			</view>
		</uni-popup>
	</view>
	<uni-fab ref="leftFab" :pattern="{iconColor: '#333333', buttonColor: '#ffffff', icon: 'auth-filled'}" horizontal="left" vertical="bottom" direction="horizontal" @fabClick="leftFabClick" />
	<uni-fab v-if="selected_party_index >= 0 && isPartyMember" ref="rightFab" :pattern="{iconColor: '#333333', buttonColor: '#ffffff', icon: 'compose'}" :content="rightFabContent" horizontal="right" vertical="bottom" direction="vertical" @fabClick="rightFabClick" @trigger="rightFabTrigger" />
</template>

<script>
	import { api } from '@/api/api'
	import { upload } from '@/api/upload'
	import whisperApi from '@/api/whisper'
	import { mapState } from 'vuex'
	export default {
		data() {
			return {
				parties: false,
				title: '爱搭子',
				selected_party_index: -1,
				party_list: [],
				// 录音相关数据
				isRecording: false,
				recordingTime: 0,
				recordingTimer: null,
				audioFilePath: '',
				recorderManager: null,
				isTranscribing: false,
				isTranscribed: false,
				transcriptionText: '',
				isSendingNote: false,
				isClosingRecorder: false, // 防止循环调用的标志
				// H5录音相关
				isH5Platform: false,
				mediaRecorder: null,
				recordedChunks: [],
				rightFabContent: [{
						iconPath: '/static/star.png',
						selectedIconPath: '/static/star.png',
						text: '记账',
						active: false
					},
					{
						iconPath: '/static/picture.png',
						selectedIconPath: '/static/picture.png',
						text: '照片',
						active: false
					},
					{
						iconPath: '/static/star.png',
						selectedIconPath: '/static/star.png',
						text: 'AI速记',
						active: false
					}
				]
			}
		},
		computed: {
			...mapState(['user']),
			recordingStatus() {
				if (this.isRecording) {
					return '正在录音中...';
				} else if (this.isTranscribing) {
					return 'AI转换中，请稍候...';
				} else if (this.audioFilePath) {
					return '录音已完成';
				} else {
					return '点击下方按钮开始录音';
				}
			},
			isPartyMember() {
				if (this.selected_party_index < 0) return false;
				
				const party = this.party_list[this.selected_party_index];
				// 主理人或参与者都算作活动成员
				const isOwner = party.owner_id === this.user.id;
				const isParticipant = party.participants && party.participants.some(
					participant => participant.user_id === this.user.id
				);
				
				return isOwner || isParticipant;
			},
			hasMultipleImages() {
				if (this.selected_party_index < 0) return false;
				const party = this.party_list[this.selected_party_index];
				const imageCount = (party.images ? party.images.length : 0) + 1; // +1 for banner
				return imageCount > 1;
			},
			
			// 获取活动状态
			partyStatus() {
				if (this.selected_party_index < 0) return { status: 'unknown', text: '未知', color: '#999' };
				
				const party = this.party_list[this.selected_party_index];
				const now = new Date();
				const startTime = new Date(party.start_time * 1000);
				const endTime = new Date(party.end_time * 1000);
				
				if (now < startTime) {
					return { status: 'upcoming', text: '即将开始', color: '#007AFF' };
				} else if (now >= startTime && now <= endTime) {
					return { status: 'active', text: '进行中', color: '#28a745' };
				} else {
					return { status: 'ended', text: '已结束', color: '#999' };
				}
			},
			userOwnConsume() {
				if (this.selected_party_index >= 0) {
					const participants = this.party_list[this.selected_party_index].participants;
					if (participants && participants.length > 0) {
						for (let i = 0; i < participants.length; i++) {
							const participant = participants[i];
							if (participant.user_id == this.user.id) {
								return this.party_list[this.selected_party_index].consume_user_totals[participant.id] || 0;
							}
						}
					}
				}
				return 0;
			},
			userOwnConsumeDeduct() {
				if (this.selected_party_index >= 0) {
					const participants = this.party_list[this.selected_party_index].participants;
					if (participants && participants.length > 0) {
						for (let i = 0; i < participants.length; i++) {
							const participant = participants[i];
							if (participant.user_id == this.user.id) {
								return this.party_list[this.selected_party_index].consume_user_deduct[participant.id] || 0;
							}
						}
					}
				}
				return 0;
			}
		},
		onShow() {
			this.loadPartyData();
			this.initRecorderManager();
		},
		// 下拉刷新
		onPullDownRefresh() {
			console.log('触发下拉刷新');
			this.loadPartyData();
			uni.stopPullDownRefresh();
		},
		
		// 上拉加载更多
		onReachBottom() {
			uni.showToast({
				title: '扯到底啦~~',
				icon: 'none'
			});
		},
		methods: {
			// 创建活动
			createActivity() {
				uni.navigateTo({
					url: '/pages/party/create'
				});
			},
			
			// 发现活动
			findActivity() {
				uni.switchTab({
					url: '/pages/party/find'
				});
			},
			
			// 录音相关方法 - 兼容H5和小程序
			initRecorderManager() {
				// #ifdef H5
				// H5平台使用 MediaRecorder API
				this.isH5Platform = true;
				this.mediaRecorder = null;
				this.recordedChunks = [];
				// #endif
				
				// #ifdef MP-WEIXIN
				// 微信小程序使用 uni.getRecorderManager
				this.isH5Platform = false;
				
				try {
					this.recorderManager = uni.getRecorderManager();
					
					this.recorderManager.onStart(() => {
						console.log('录音开始');
						this.isRecording = true;
					});
					
					this.recorderManager.onStop((res) => {
						console.log('录音结束', res);
						this.audioFilePath = res.tempFilePath;
						this.isRecording = false;
						this.clearRecordingTimer();
					});
					
					this.recorderManager.onError((err) => {
						console.error('录音错误', err);
						
						// 防止循环调用
						if (this.isClosingRecorder) return;
						
						this.isRecording = false;
						this.clearRecordingTimer();
						
						// 安全地隐藏loading
						try {
							uni.hideLoading();
						} catch (e) {
							console.log('hideLoading in error handler failed:', e);
						}
						
						// uni.showToast({
						// 	title: '录音失败',
						// 	icon: 'none'
						// });
						
						// 只重置状态，不关闭弹窗，让用户手动关闭
						this.audioFilePath = '';
						this.isTranscribing = false;
						this.isTranscribed = false;
						this.transcriptionText = '';
					});
					
				} catch (e) {
					console.error('初始化录音管理器失败:', e);
					uni.showToast({
						title: '录音功能初始化失败',
						icon: 'none'
					});
				}
				// #endif
			},
			
			async startRecording() {
				if (this.isRecording) return;
				
				// #ifdef MP-WEIXIN
				// 检查录音权限
				try {
					const setting = await uni.getSetting();
					if (setting.authSetting['scope.record'] === false) {
						// 用户已拒绝录音权限
						uni.showModal({
							title: '需要录音权限',
							content: '使用AI速记功能需要录音权限，请在设置中开启',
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
				
				// 重置所有录音相关状态
				this.audioFilePath = '';
				this.recordingTime = 0;
				this.isTranscribing = false;
				this.isTranscribed = false;
				this.transcriptionText = '';
				this.clearRecordingTimer();
				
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
						
						// 停止音频流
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
				
				// 不强制停止之前的录音，避免触发错误
				// 直接开始新录音，让微信小程序自己处理状态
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
			// #endif
			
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
						// 即使停止失败也要重置状态，但不关闭弹窗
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
				
				// 录音完成后自动开始转文字
				setTimeout(() => {
					if (this.audioFilePath) {
						this.transcribeAudio();
					}
				}, 500); // 稍微延迟确保录音文件生成完成
			},
			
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
			
			closeVoiceRecorder() {
				console.log('closeVoiceRecorder 被调用');
				console.log('当前状态 - isClosingRecorder:', this.isClosingRecorder, 'isRecording:', this.isRecording);
				
				// 防止循环调用
				if (this.isClosingRecorder) return;
				this.isClosingRecorder = true;
				
				// 安全地隐藏loading
				try {
					uni.hideLoading();
				} catch (e) {
					console.log('hideLoading failed:', e);
				}
				
				// 如果正在录音，先停止录音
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
				
				// 清理录音数据（不调用deleteRecording避免再次停止录音器）
				this.audioFilePath = '';
				this.recordingTime = 0;
				this.recordedChunks = [];
				this.isTranscribing = false;
				this.isTranscribed = false;
				this.transcriptionText = '';
				this.isSendingNote = false;
				
				// 确保弹窗能正常关闭
				try {
					this.$refs['ai-recorder'].close();
					console.log('弹窗关闭成功');
				} catch (e) {
					console.log('popup close failed:', e);
				}
				
				// 重置防循环标志
				setTimeout(() => {
					this.isClosingRecorder = false;
					console.log('防循环标志已重置');
				}, 100);
			},
			
			async transcribeAudio() {
				if (!this.audioFilePath) return;
				
				this.isTranscribing = true;
				
				// 安全地显示loading
				try {
					uni.showLoading({
						title: '转换中...'
					});
				} catch (e) {
					console.log('showLoading failed:', e);
				}
				
				try {
					// 调用语音转文字API
					const result = await whisperApi.transcribe(this.audioFilePath, {
						encode: true,
						task: 'transcribe',
						language: 'zh',
						output: 'txt'
					});
					
					// 安全地隐藏loading
					try {
						uni.hideLoading();
					} catch (e) {
						console.log('hideLoading failed:', e);
					}
					
					this.isTranscribing = false;
					
					if (result.success) {
						// 转换成功，显示结果
						this.isTranscribed = true;
						this.saveTranscriptText(result.text);
						console.log('转换成功，文字内容:', result.text);
					} else {
						// 转换失败
						this.isTranscribed = true;
						this.transcriptionText = '';
						console.log('转换失败:', result.message);
						uni.showModal({
							title: '转换失败',
							content: result.message || '语音转文字失败，请重试',
							showCancel: false,
							confirmText: '确定',
							success: () => {
								this.closeVoiceRecorder();
							}
						});
					}
					
				} catch (error) {
					// 安全地隐藏loading
					try {
						uni.hideLoading();
					} catch (e) {
						console.log('hideLoading in catch failed:', e);
					}
					
					this.isTranscribing = false;
					console.error('语音转换错误:', error);
					
					uni.showModal({
						title: '转换失败',
						content: error.message || '网络错误',
						showCancel: false,
						confirmText: '确定',
						success: () => {
							this.closeVoiceRecorder();
						}
					});
				}
			},
			
			saveTranscriptText(text) {
				if (!text || !text.trim()) {
					this.transcriptionText = '';
					return;
				}

				this.transcriptionText = text.trim();
			},
			
			async sendAiNote() {
				console.log('sendAiNote 被调用');
				console.log('transcriptionText:', this.transcriptionText);
				console.log('transcriptionText.length:', this.transcriptionText ? this.transcriptionText.length : 0);
				console.log('isSendingNote:', this.isSendingNote);
				
				if (!this.transcriptionText || this.transcriptionText.length < 5) {
					uni.showToast({
						title: '文字内容太短',
						icon: 'none'
					});
					return;
				}
				
				if (this.selected_party_index < 0) {
					uni.showToast({
						title: '请先选择活动',
						icon: 'none'
					});
					return;
				}
				
				const partyId = this.party_list[this.selected_party_index].id;
				this.isSendingNote = true;
				console.log('开始发送AI笔记, partyId:', partyId);
				
				try {
					uni.showLoading({
						title: '发送中...'
					});
					
					const result = await api.aiNote(partyId, this.transcriptionText);
					console.log('AI笔记发送结果:', result);
					
					uni.hideLoading();
					this.isSendingNote = false;
					
					if (result.code === 0) {
						uni.showToast({
							title: '发送成功',
							icon: 'success'
						});
						
						// 发送成功后关闭录音弹窗
						this.closeVoiceRecorder();
						// 刷新活动列表
						this.loadPartyData();
					} else {
						uni.showToast({
							title: result.message || '发送失败',
							icon: 'none'
						});
					}
				} catch (error) {
					uni.hideLoading();
					this.isSendingNote = false;
					console.error('发送AI笔记失败:', error);
					
					uni.showToast({
						title: '网络错误，请重试',
						icon: 'none'
					});
				}
			},
			
			deleteRecording() {
				// 安全地清理录音状态，不操作录音器避免触发错误
				try {
					// #ifdef H5
					// H5平台需要释放 blob URL
					if (this.audioFilePath && this.audioFilePath.startsWith('blob:')) {
						URL.revokeObjectURL(this.audioFilePath);
					}
					// #endif
					
					this.audioFilePath = '';
					this.recordingTime = 0;
					this.recordedChunks = [];
					this.isTranscribing = false;
					this.isTranscribed = false;
					this.transcriptionText = '';
					this.isSendingNote = false;
					this.isRecording = false;
					
					// 清理定时器
					this.clearRecordingTimer();
					
				} catch (e) {
					console.error('清理录音数据失败:', e);
				}
			},
			
			// 加载活动数据
			loadPartyData() {
				let currentPartyIndex = 0;
				let currentPartyId = 0;
				api.getPartyList().then(res => {
					// 默认打开的活动
					this.party_list = res.data.parties
					
					// 确保每个party都有必要的字段
					this.party_list.forEach(party => {
						if (!party.participants) {
							party.participants = [];
						}
						if (!party.images) {
							party.images = [];
						}
						if (!party.consumes) {
							party.consumes = [];
						}
						
						if (currentPartyId < party.id && this.selected_party_index < 0) {
							currentPartyId = party.id;
							currentPartyIndex = this.party_list.indexOf(party);
						}
					})
					if (currentPartyId > 0) {
						this.selected_party_index = currentPartyIndex;
					}
				}).catch(err => {
					console.error('加载活动数据失败:', err);
					this.party_list = [];
				})
			},
			// 打开 Party 菜单
			showParties(e) {
				this.$refs[e].open()
			},
			// 关闭 Party 菜单
			closeParties(e) {
				this.$refs[e].close()
			},
			// 抽屉状态发生变化触发
			change(e, type) {},
			// Fab
			leftFabClick() {
				this.showParties('parties')
			},
			rightFabClick() {
				// 点击主按钮，展开/收起菜单，不做其他操作
			},
			rightFabTrigger(e) {
				// 处理展开后的子按钮点击事件
				console.log('FAB trigger event:', e);
				
				let clickedItem = null;
				
				if (e && typeof e.index !== 'undefined') {
					// 通过索引获取对应的内容项
					clickedItem = this.rightFabContent[e.index];
				} else if (e && e.item) {
					clickedItem = e.item;
				}
				
				if (clickedItem && clickedItem.text === '记账') {
					// 跳转到消费记录页面
					if (this.selected_party_index >= 0) {
						const partyId = this.party_list[this.selected_party_index].id;
						uni.navigateTo({
							url: `/pages/party/consume?partyId=${partyId}`
						});
					} else {
						uni.showToast({
							title: '请先选择一个活动',
							icon: 'none'
						});
					}
				} else if (clickedItem && clickedItem.text === '照片') {
					// 处理照片功能
					this.uploadPhoto();
				} else if (clickedItem && clickedItem.text === 'AI速记') {
					// 处理 AI 速记功能
					this.startAIRecording();
				}
			},
			// 预览图片（支持轮播图中的所有图片）
			previewImages(currentIndex = 0) {
				if (this.selected_party_index >= 0) {
					const party = this.party_list[this.selected_party_index];
					const allImages = [];
					
					// 添加banner图片
					if (party.banner) {
						allImages.push(party.banner);
					} else {
						allImages.push('/static/banner.png');
					}
					
					// 添加活动图片
					if (party.images && party.images.length > 0) {
						allImages.push(...party.images);
					}
					
					if (allImages.length > 0) {
						uni.previewImage({
							urls: allImages,
							current: allImages[currentIndex] || allImages[0]
						});
					}
				}
			},
			
			// 预览轮播图（保持向后兼容）
			previewBanner() {
				this.previewImages(0);
			},
			// 转换时间戳
			formatTimestamp(timestamp) {
				const date = new Date(timestamp*1000)
				return `${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`
			},
			
			// 格式化活动日期（更友好的显示方式）
			formatPartyDate(timestamp) {
				const date = new Date(timestamp * 1000);
				const now = new Date();
				const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
				const partyDate = new Date(date.getFullYear(), date.getMonth(), date.getDate());
				
				const diffTime = partyDate.getTime() - today.getTime();
				const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
				
				if (diffDays === 0) {
					return '今天';
				} else if (diffDays === 1) {
					return '明天';
				} else if (diffDays === -1) {
					return '昨天';
				} else if (diffDays > 0 && diffDays <= 7) {
					return `${diffDays}天后`;
				} else if (diffDays < 0 && diffDays >= -7) {
					return `${Math.abs(diffDays)}天前`;
				} else {
					return `${date.getMonth() + 1}月${date.getDate()}日`;
				}
			},
			
			// 分享活动
			shareParty() {
				const party = this.party_list[this.selected_party_index];
				uni.showActionSheet({
					itemList: ['复制链接', '分享到微信', '生成海报'],
					success: (res) => {
						switch(res.tapIndex) {
							case 0:
								// 复制链接
								uni.setClipboardData({
									data: `【${party.name}】邀请你参加活动！快来加入我们吧~ https://hackathon.kkwoo.com/#/pages/party/detail?id=${party.id}`,
									success: () => {
										uni.showToast({
											title: '链接已复制',
											icon: 'success'
										});
									}
								});
								break;
							case 1:
								// 分享到微信
								uni.showToast({
									title: '分享功能开发中',
									icon: 'none'
								});
								break;
							case 2:
								// 生成海报
								uni.showToast({
									title: '海报功能开发中',
									icon: 'none'
								});
								break;
						}
					}
				});
			},
			
			// 显示更多操作
			showMoreActions() {
				const isOwner = this.party_list[this.selected_party_index].owner_id === this.user.id;
				const actionItems = isOwner 
					? ['编辑活动', '管理成员', '分账明细']
					: ['分账明细', '退出活动'];
					
				uni.showActionSheet({
					itemList: actionItems,
					success: (res) => {
						if (isOwner) {
							switch(res.tapIndex) {
								case 0:
									// 编辑活动
									uni.navigateTo({
										url: `/pages/party/edit?id=${this.party_list[this.selected_party_index].id}`
									});
									break;
								case 1:
									// 管理成员
									uni.navigateTo({
										url: `/pages/party/participant?id=${this.party_list[this.selected_party_index].id}`
									});
									break;
								case 2:
									// 分账明细
									uni.navigateTo({
										url: `/pages/party/split?id=${this.party_list[this.selected_party_index].id}`
									});
									break;
							}
						} else {
							switch(res.tapIndex) {
								case 0:
									// 分账明细
									uni.navigateTo({
										url: `/pages/party/split?id=${this.party_list[this.selected_party_index].id}`
									});
									break;
								case 1:
									// 退出活动
									this.leaveParty(this.party_list[this.selected_party_index].id);
									break;
							}
						}
					}
				});
			},
			
			// 确认删除活动
			confirmDeleteParty() {
				uni.showModal({
					title: '删除活动',
					content: '确定要删除这个活动吗？此操作不可撤销！',
					confirmColor: '#dd524d',
					success: (res) => {
						if (res.confirm) {
							uni.showToast({
								title: '不能删除活动',
								icon: 'none'
							});
						}
					}
				});
			},
			
			// 获取活动状态类名
			getPartyStatusClass(party) {
				const now = new Date();
				const startTime = new Date(party.start_time * 1000);
				const endTime = new Date(party.end_time * 1000);
				
				if (now < startTime) {
					return 'upcoming';
				} else if (now >= startTime && now <= endTime) {
					return 'active';
				} else {
					return 'ended';
				}
			},
			
			// 获取活动状态文本
			getPartyStatusText(party) {
				const now = new Date();
				const startTime = new Date(party.start_time * 1000);
				const endTime = new Date(party.end_time * 1000);
				
				if (now < startTime) {
					return '即将开始';
				} else if (now >= startTime && now <= endTime) {
					return '进行中';
				} else {
					return '已结束';
				}
			},
			
			// 显示邀请选项
			showInviteOptions() {
				uni.showActionSheet({
					itemList: ['复制邀请链接', '分享到微信', '生成邀请海报'],
					success: (res) => {
						switch(res.tapIndex) {
							case 0:
								// 复制邀请链接
								uni.setClipboardData({
									data: '【爱搭子】邀请你一起记录美好时光！下载链接：https://apartner.app',
									success: () => {
										uni.showToast({
											title: '邀请链接已复制',
											icon: 'success'
										});
									}
								});
								break;
							case 1:
								// 分享到微信
								uni.showToast({
									title: '微信分享功能开发中',
									icon: 'none'
								});
								break;
							case 2:
								// 生成邀请海报
								uni.showToast({
									title: '海报生成功能开发中',
									icon: 'none'
								});
								break;
						}
					}
				});
			},
			
			// 导航到智能分账页面
			navigateToSplit() {
				if (this.party_list.length === 0) {
					uni.showToast({
						title: '请先创建或选择活动',
						icon: 'none',
						duration: 2000
					});
					return;
				}
				
				const currentParty = this.party_list[this.selected_party_index];
				if (!currentParty) {
					uni.showToast({
						title: '请选择一个活动',
						icon: 'none',
						duration: 2000
					});
					return;
				}
				
				// 检查活动是否有消费记录
				if (!currentParty.consume_user_totals || Object.keys(currentParty.consume_user_totals).length === 0) {
					uni.showModal({
						title: '温馨提示',
						content: '当前活动暂无消费记录，是否继续前往分账页面？',
						confirmText: '继续',
						cancelText: '取消',
						confirmColor: '#667eea',
						success: (res) => {
							if (res.confirm) {
								uni.navigateTo({
									url: `/pages/party/split?id=${currentParty.id}`
								});
							}
						}
					});
				} else {
					uni.navigateTo({
						url: `/pages/party/split?id=${currentParty.id}`
					});
				}
			},

			navigateToItinerary() {
				if (this.party_list.length === 0) {
					uni.showToast({
						title: '请先创建或选择活动',
						icon: 'none',
						duration: 2000
					});
					return;
				}
				
				const currentParty = this.party_list[this.selected_party_index];
				if (!currentParty) {
					uni.showToast({
						title: '请选择一个活动',
						icon: 'none',
						duration: 2000
					});
					return;
				}
				uni.navigateTo({
					url: `/pages/party/itinerary?id=${currentParty.id}`
				});
			},
			selectParty(index) {
				console.log('selectParty 被调用, index:', index);
				console.log('当前 selected_party_index:', this.selected_party_index);
				console.log('party_list 长度:', this.party_list.length);
				
				if (index >= 0 && index < this.party_list.length) {
					const party = this.party_list[index];
					
					// 确保必要字段的默认值
					if (!party.participants) {
						party.participants = [];
					}
					if (!party.images) {
						party.images = [];
					}
					if (!party.consumes) {
						party.consumes = [];
					}
					
					this.selected_party_index = index;
					console.log('新的 selected_party_index:', this.selected_party_index);
					console.log('选中的活动:', party.name);
					console.log('活动参与者数量:', party.participants.length);
					console.log('活动图片数量:', party.images.length);
					this.closeParties('parties');
				} else {
					console.error('无效的索引:', index);
				}
			},
			leaveParty(partyId) {
				api.leaveParty(partyId).then(res => {
					this.selected_party_index = -1;
					uni.showToast({
						title: '成功',
						icon: 'success'
					})
					this.loadPartyData()
				}).catch(err => {
					uni.showToast({
						title: '失败',
						icon: 'none'
					})
				})
			},
			
			// 获取滑动操作选项
			getSwipeOptions(consume) {
				const options = [];
				
				// 只有消费创建者或活动主理人可以删除
				// if (consume.creator_id === this.user.id || this.party_list[this.selected_party_index].owner_id === this.user.id) {
					options.push({
						text: '删除',
						style: {
							backgroundColor: '#dd524d'
						}
					});
				// }
				
				return options;
			},
			
			// 处理参与者卡片点击
			handleParticipantsClick() {
				// 只有主理人才能进入管理页面
				if (this.party_list[this.selected_party_index].owner_id == this.user.id) {
					uni.navigateTo({
						url: `/pages/party/participant?id=${this.party_list[this.selected_party_index].id}`
					});
				} else {
					// 非主理人点击时显示提示或者查看详情
					uni.showToast({
						title: '仅主理人可管理成员',
						icon: 'none'
					});
				}
			},
			
			// 处理滑动操作点击
			handleSwipeClick(e, consume) {
				if (e.content.text === '删除') {
					this.deleteConsume(consume);
				}
			},
			
			// 删除消费记录
			deleteConsume(consume) {
				uni.showModal({
					title: '确认删除',
					content: `确定要删除消费记录"${consume.title}"吗？`,
					success: (res) => {
						if (res.confirm) {
							uni.showLoading({ title: '删除中...' });
							api.deleteConsume(this.party_list[this.selected_party_index].id, consume.id).then(response => {
								if (response.code == 0) {
									uni.showToast({
										title: '删除成功',
										icon: 'success'
									});
									// 刷新数据
									this.loadPartyData();
								} else {
									throw new Error(response.message || '删除失败');
								}
							}).catch(error => {
								console.error('删除消费记录失败:', error);
								uni.showToast({
									title: error.message || '删除失败',
									icon: 'none'
								});
							}).finally(() => {
								uni.hideLoading();
							});
						}
					}
				});
			},
			
			// 获取消费类型显示文本
			getConsumeTypeText(type) {
				const typeMap = {
					0: '🎯 其它',
					1: '🍽️ 餐饮',
					2: '🏨 酒店',
					3: '🚗 交通',
					4: '🎮 娱乐',
					5: '💼 服务',
					6: '🎁 礼品'
				};
				return typeMap[type] || '其他';
			},
			
			// 获取消费类型样式类
			getConsumeTypeClass(type) {
				return `type-${type}`;
			},
			
			// 上传照片功能
			uploadPhoto() {
				if (this.selected_party_index < 0) {
					uni.showToast({
						title: '请先选择一个活动',
						icon: 'none'
					});
					return;
				}
				
				const partyId = this.party_list[this.selected_party_index].id;
				
				// 检查是否为主理人或参与者
				const isOwner = this.party_list[this.selected_party_index].owner_id === this.user.id;
				const isParticipant = this.party_list[this.selected_party_index].participants.some(
					participant => participant.user_id === this.user.id
				);
				
				if (!isOwner && !isParticipant) {
					uni.showToast({
						title: '只有活动成员可以添加照片',
						icon: 'none'
					});
					return;
				}
				
				uni.chooseImage({
					count: 9, // 最多选择9张图片
					sizeType: ['original', 'compressed'],
					sourceType: ['album', 'camera'],
					success: (res) => {
						const tempFilePaths = res.tempFilePaths;
						this.uploadImages(partyId, tempFilePaths);
					},
					fail: (err) => {
						console.error('选择图片失败:', err);
						uni.showToast({
							title: '选择图片失败',
							icon: 'none'
						});
					}
				});
			},
			
			// 批量上传图片
			uploadImages(partyId, filePaths) {
				if (!filePaths || filePaths.length === 0) {
					return;
				}
				
				uni.showLoading({
					title: `上传中 0/${filePaths.length}`,
					mask: true
				});
				
				let uploadedCount = 0;
				let failedCount = 0;
				const uploadPromises = [];
				
				// 逐个上传图片
				filePaths.forEach((filePath, index) => {
					const uploadPromise = upload(filePath).then(uploadRes => {
						if (uploadRes.code === 0) {
							// 上传成功，调用API添加到party
							return api.addImage(partyId, uploadRes.data.urls[0]).then(addRes => {
								uploadedCount++;
								uni.showLoading({
									title: `上传中 ${uploadedCount + failedCount}/${filePaths.length}`
								});
								
								if (addRes.code === 0) {
									console.log('图片添加成功:', uploadRes.data.file_url);
								} else {
									throw new Error(addRes.message || '添加图片失败');
								}
							});
						} else {
							throw new Error(uploadRes.message || '上传失败');
						}
					}).catch(error => {
						failedCount++;
						console.error(`第${index + 1}张图片上传失败:`, error);
						uni.showLoading({
							title: `上传中 ${uploadedCount + failedCount}/${filePaths.length}`
						});
					});
					
					uploadPromises.push(uploadPromise);
				});
				
				// 等待所有上传完成
				Promise.allSettled(uploadPromises).then(() => {
					uni.hideLoading();
					
					if (uploadedCount > 0) {
						uni.showToast({
							title: `成功上传${uploadedCount}张图片`,
							icon: 'success'
						});
						
						// 刷新活动数据以显示新图片
						this.loadPartyData();
					}
					
					if (failedCount > 0) {
						uni.showToast({
							title: `${failedCount}张图片上传失败`,
							icon: 'none'
						});
					}
				});
			},

			startAIRecording() {
				if (this.selected_party_index < 0) {
					uni.showToast({
						title: '请先选择一个活动',
						icon: 'none'
					});
					return;
				}
				
				const partyId = this.party_list[this.selected_party_index].id;
				
				// 检查是否为主理人或参与者
				const isOwner = this.party_list[this.selected_party_index].owner_id === this.user.id;
				const isParticipant = this.party_list[this.selected_party_index].participants.some(
					participant => participant.user_id === this.user.id
				);
				
				if (!isOwner && !isParticipant) {
					uni.showToast({
						title: '只有活动成员可以使用AI速记',
						icon: 'none'
					});
					return;
				}
				
				// 打开AI速记弹窗
				this.resetRecordingState();
				this.$refs['ai-recorder'].open();
			},
			
			// 重置录音状态
			resetRecordingState() {
				this.isRecording = false;
				this.audioFilePath = '';
				this.recordingTime = 0;
				this.isTranscribing = false;
				this.isTranscribed = false;
				this.transcriptionText = '';
				this.isSendingNote = false;
				this.clearRecordingTimer();
				
				// #ifdef MP-WEIXIN
				// 确保微信小程序录音器状态重置
				if (this.recorderManager) {
					try {
						this.recorderManager.stop();
					} catch (e) {
						// 忽略错误，可能之前没有在录音
						console.log('重置录音状态:', e);
					}
				}
				// #endif
			},
			
			// 格式化消费时间
			formatConsumeTime(timestamp) {
				if (!timestamp) return '';
				const date = new Date(timestamp * 1000);
				const now = new Date();
				const diff = now.getTime() - date.getTime();
				const days = Math.floor(diff / (1000 * 60 * 60 * 24));
				
				if (days === 0) {
					return '今天 ' + date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' });
				} else if (days === 1) {
					return '昨天 ' + date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' });
				} else if (days < 7) {
					return `${days}天前`;
				} else {
					return date.toLocaleDateString('zh-CN');
				}
			},
			
			getParticipantName(participantId) {
				if (this.selected_party_index < 0) return '未知';
				
				const party = this.party_list[this.selected_party_index];
				if (!party.participants) return '未知';
				
				const participant = party.participants.find(p => p.id === participantId);
				return participant ? (participant.name || '未知用户') : '未知';
			}
		}
	}
</script>

<style lang="scss">
	// 原始的.content样式保留（兼容旧代码）
	.content {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
	}
	
	// 新的空状态样式
	.empty-state-container {
		min-height: 100vh;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 40rpx;
		box-sizing: border-box;
	}
	
	.empty-state-content {
		width: 100%;
		max-width: 600rpx;
		background: rgba(255, 255, 255, 0.95);
		border-radius: 24rpx;
		padding: 60rpx 40rpx;
		box-shadow: 0 20rpx 60rpx rgba(0, 0, 0, 0.1);
		backdrop-filter: blur(10rpx);
		-webkit-backdrop-filter: blur(10rpx);
	}
	
	.welcome-section {
		text-align: center;
		margin-bottom: 60rpx;
		
		.app-logo {
			width: 120rpx;
			height: 120rpx;
			margin-bottom: 30rpx;
			border-radius: 24rpx;
			background: rgba(255, 255, 255, 0.8);
			padding: 16rpx;
		}
		
		.welcome-title {
			display: block;
			font-size: 42rpx;
			font-weight: 700;
			color: #333;
			margin-bottom: 12rpx;
		}
		
		.welcome-subtitle {
			font-size: 28rpx;
			color: #666;
		}
	}
	
	.guide-cards {
		margin-bottom: 50rpx;
		
		.guide-card {
			background: #fff;
			border-radius: 16rpx;
			padding: 32rpx;
			margin-bottom: 20rpx;
			display: flex;
			align-items: center;
			box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.06);
			transition: all 0.3s ease;
			border: 2rpx solid transparent;
			
			&:active {
				transform: translateY(2rpx);
				box-shadow: 0 2rpx 10rpx rgba(0, 0, 0, 0.1);
			}
			
			&.create-card:active {
				border-color: #667eea;
				box-shadow: 0 4rpx 20rpx rgba(102, 126, 234, 0.2);
			}
			
			&.join-card:active {
				border-color: #52c41a;
				box-shadow: 0 4rpx 20rpx rgba(82, 196, 26, 0.2);
			}
		}
		
		.card-icon {
			width: 60rpx;
			height: 60rpx;
			border-radius: 12rpx;
			display: flex;
			align-items: center;
			justify-content: center;
			margin-right: 24rpx;
			
			&.create-icon {
				background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
			}
			
			&.join-icon {
				background: linear-gradient(135deg, #52c41a 0%, #389e0d 100%);
			}
		}
		
		.card-content {
			flex: 1;
			
			.card-title {
				display: block;
				font-size: 32rpx;
				font-weight: 600;
				color: #333;
				margin-bottom: 8rpx;
			}
			
			.card-subtitle {
				font-size: 26rpx;
				color: #666;
				line-height: 1.4;
			}
		}
		
		.card-arrow {
			width: 32rpx;
			height: 32rpx;
			display: flex;
			align-items: center;
			justify-content: center;
		}
	}
	
	.features-section {
		.features-title {
			display: block;
			font-size: 28rpx;
			font-weight: 600;
			color: #333;
			text-align: center;
			margin-bottom: 30rpx;
		}
		
		.features-list {
			display: flex;
			justify-content: space-around;
			
			.feature-item {
				display: flex;
				flex-direction: column;
				align-items: center;
				gap: 12rpx;
				
				.feature-text {
					font-size: 24rpx;
					color: #666;
				}
			}
		}
	}
	
	.content-wrapper {
		width: 100%;
		min-height: 100vh;
		display: flex;
		flex-direction: column;
	}
	
	.main-content {
		flex: 1;
		padding: 0 20rpx;
		width: 100%;
		box-sizing: border-box;
	}

	.uni-margin-wrap {
		width: 100%;
	}
	
	/* 自定义页面头部样式 */
	.custom-page-head {
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		padding: 40rpx 30rpx 30rpx;
		width: 100%;
		position: relative;
		overflow: hidden;
		box-sizing: border-box;
	}
	
	.custom-page-head::before {
		content: '';
		position: absolute;
		top: 0;
		right: 0;
		width: 200rpx;
		height: 200rpx;
		background: radial-gradient(circle, rgba(255,255,255,0.1) 0%, transparent 70%);
		border-radius: 50%;
		transform: translate(50%, -50%);
	}
	
	.custom-page-head::after {
		content: '';
		position: absolute;
		bottom: 0;
		left: 0;
		width: 150rpx;
		height: 150rpx;
		background: radial-gradient(circle, rgba(255,255,255,0.05) 0%, transparent 70%);
		border-radius: 50%;
		transform: translate(-25%, 25%);
	}
	
	.page-head-content {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		position: relative;
		z-index: 1;
		width: 100%;
		max-width: 750rpx;
		margin: 0 auto;
	}
	
	.party-title-section {
		flex: 1;
		margin-right: 20rpx;
	}
	
	.loaded-content {
		animation: fadeIn 0.5s ease-in-out;
	}
	
	.loading-content {
		.loading-title {
			width: 200rpx;
			height: 44rpx;
			border-radius: 8rpx;
			margin-bottom: 16rpx;
		}
		
		.loading-meta {
			display: flex;
			gap: 20rpx;
			
			.loading-status {
				width: 80rpx;
				height: 28rpx;
				border-radius: 14rpx;
			}
			
			.loading-date {
				width: 60rpx;
				height: 28rpx;
				border-radius: 14rpx;
			}
		}
	}
	
	.skeleton {
		background: linear-gradient(90deg, rgba(255,255,255,0.2) 25%, rgba(255,255,255,0.4) 50%, rgba(255,255,255,0.2) 75%);
		background-size: 200% 100%;
		animation: shimmer 1.5s infinite;
	}
	
	@keyframes shimmer {
		0% { background-position: -200% 0; }
		100% { background-position: 200% 0; }
	}
	
	@keyframes fadeIn {
		from { opacity: 0; transform: translateY(10rpx); }
		to { opacity: 1; transform: translateY(0); }
	}
	
	.party-title {
		font-size: 40rpx;
		font-weight: 700;
		color: #fff;
		line-height: 1.2;
		margin-bottom: 12rpx;
		text-shadow: 0 2rpx 4rpx rgba(0, 0, 0, 0.3);
	}
	
	.party-meta {
		display: flex;
		align-items: center;
		gap: 20rpx;
		flex-wrap: wrap;
	}
	
	.party-status {
		display: flex;
		align-items: center;
		gap: 6rpx;
		padding: 6rpx 12rpx;
		background: rgba(255, 255, 255, 0.2);
		border-radius: 16rpx;
		backdrop-filter: blur(10rpx);
		-webkit-backdrop-filter: blur(10rpx);
		border: 1rpx solid rgba(255, 255, 255, 0.3);
		
		&.active {
			background: rgba(40, 167, 69, 0.3);
			border-color: rgba(40, 167, 69, 0.5);
		}
		
		&.upcoming {
			background: rgba(0, 122, 255, 0.3);
			border-color: rgba(0, 122, 255, 0.5);
		}
		
		&.ended {
			background: rgba(153, 153, 153, 0.3);
			border-color: rgba(153, 153, 153, 0.5);
		}
	}
	
	.status-text {
		font-size: 22rpx;
		color: #fff;
		font-weight: 500;
	}
	
	.party-date {
		display: flex;
		align-items: center;
		gap: 6rpx;
	}
	
	.date-text {
		font-size: 24rpx;
		color: rgba(255, 255, 255, 0.9);
		font-weight: 400;
	}
	
	.party-actions {
		display: flex;
		gap: 16rpx;
		align-items: center;
	}
	
	.share-button, .more-button {
		width: 64rpx;
		height: 64rpx;
		background: rgba(255, 255, 255, 0.15);
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		backdrop-filter: blur(10rpx);
		-webkit-backdrop-filter: blur(10rpx);
		border: 1rpx solid rgba(255, 255, 255, 0.2);
		cursor: pointer;
		transition: all 0.3s ease;
	}
	
	.share-button:active, .more-button:active {
		transform: scale(0.9);
		background: rgba(255, 255, 255, 0.25);
	}
	
	.share-button:hover, .more-button:hover {
		background: rgba(255, 255, 255, 0.2);
		border-color: rgba(255, 255, 255, 0.4);
	}
	
	/* 轮播图容器样式 */
	.swiper-container {
		position: relative;
		width: 100%;
		margin: 20rpx 0;
		border-radius: 24rpx;
		overflow: hidden;
		box-shadow: 0 8rpx 32rpx rgba(0, 0, 0, 0.12);
	}
	
	.main-swiper {
		width: 100%;
		height: 400rpx;
		border-radius: 24rpx;
	}
	
	.swiper-item-wrapper {
		position: relative;
		width: 100%;
		height: 100%;
		cursor: pointer;
		transition: all 0.3s ease;
		overflow: hidden;
	}
	
	.swiper-item-wrapper:active {
		transform: scale(0.98);
	}
	
	.swiper-image {
		width: 100%;
		height: 100%;
		transition: transform 0.5s ease;
	}
	
	.swiper-image:hover {
		transform: scale(1.05);
	}
	
	.image-overlay {
		position: absolute;
		top: 0;
		left: 0;
		right: 0;
		bottom: 0;
		background: linear-gradient(
			to bottom,
			rgba(0, 0, 0, 0.3) 0%,
			transparent 30%,
			transparent 70%,
			rgba(0, 0, 0, 0.4) 100%
		);
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		padding: 20rpx;
		pointer-events: none;
	}
	
	.image-badge {
		display: flex;
		align-items: center;
		gap: 8rpx;
		padding: 8rpx 16rpx;
		border-radius: 20rpx;
		backdrop-filter: blur(10rpx);
		-webkit-backdrop-filter: blur(10rpx);
		align-self: flex-start;
		
		&.main-badge {
			background: linear-gradient(135deg, rgba(255, 107, 53, 0.9), rgba(255, 107, 53, 0.7));
			border: 1rpx solid rgba(255, 255, 255, 0.2);
		}
		
		&.photo-badge {
			background: linear-gradient(135deg, rgba(102, 126, 234, 0.9), rgba(102, 126, 234, 0.7));
			border: 1rpx solid rgba(255, 255, 255, 0.2);
		}
	}
	
	.badge-text {
		color: #fff;
		font-size: 22rpx;
		font-weight: 500;
		text-shadow: 0 1rpx 2rpx rgba(0, 0, 0, 0.3);
	}
	
	.image-count {
		align-self: flex-end;
		background: rgba(0, 0, 0, 0.6);
		color: #fff;
		padding: 6rpx 12rpx;
		border-radius: 12rpx;
		font-size: 20rpx;
		font-weight: 500;
		backdrop-filter: blur(5rpx);
		-webkit-backdrop-filter: blur(5rpx);
	}
	
	.image-counter {
		position: absolute;
		bottom: 20rpx;
		right: 20rpx;
		display: flex;
		align-items: center;
		gap: 8rpx;
		background: rgba(255, 255, 255, 0.95);
		padding: 8rpx 16rpx;
		border-radius: 20rpx;
		box-shadow: 0 4rpx 12rpx rgba(0, 0, 0, 0.15);
		backdrop-filter: blur(10rpx);
		-webkit-backdrop-filter: blur(10rpx);
	}
	
	.counter-text {
		color: #667eea;
		font-size: 24rpx;
		font-weight: 500;
	}
	
	/* 空状态样式 */
	.empty-photos {
		background: linear-gradient(135deg, #f8f9fa 0%, #e9ecef 100%);
		cursor: pointer;
	}
	
	.empty-photos:active {
		transform: scale(0.98);
	}
	
	.empty-photos-content {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		height: 100%;
		gap: 16rpx;
		text-align: center;
		padding: 40rpx;
	}
	
	.empty-title {
		font-size: 28rpx;
		color: #666;
		font-weight: 500;
	}
	
	.empty-subtitle {
		font-size: 24rpx;
		color: #999;
		line-height: 1.4;
	}
	
	/* 自定义通知栏样式 */
	.custom-notice-bar {
		margin: 20rpx 0;
		border-radius: 16rpx;
		overflow: hidden;
		box-shadow: 0 2rpx 8rpx rgba(102, 126, 234, 0.1);
	}
	
	.full-width-card {
		width: 100%;
	}
	
	/* 轮播图样式（保持向后兼容） */
	.swiper-item {
		cursor: pointer;
		transition: transform 0.2s ease;
	}
	
	.swiper-item:active {
		transform: scale(0.98);
	}
	
	/* 主理人信息卡片样式 */
	.organizer-card {
		background-color: #fff;
		border-radius: 20rpx;
		padding: 30rpx;
		margin-bottom: 24rpx;
		box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.08);
		border: 1rpx solid #f0f0f0;
	}
	
	.organizer-header {
		display: flex;
		align-items: flex-start;
		margin-bottom: 20rpx;
	}
	
	.organizer-avatar-wrapper {
		position: relative;
		margin-right: 20rpx;
		
		.organizer-avatar {
			width: 100rpx;
			height: 100rpx;
			border-radius: 50%;
			border: 3rpx solid #fff;
			box-shadow: 0 4rpx 12rpx rgba(0, 0, 0, 0.15);
		}
		
		.organizer-badge {
			position: absolute;
			bottom: -5rpx;
			right: -5rpx;
			background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
			border-radius: 12rpx;
			padding: 4rpx 8rpx;
			border: 2rpx solid #fff;
			
			.badge-text {
				color: #fff;
				font-size: 18rpx;
				font-weight: 500;
			}
		}
	}
	
	.organizer-info {
		flex: 1;
		
		.organizer-name {
			display: block;
			font-size: 32rpx;
			font-weight: 600;
			color: #333;
			margin-bottom: 8rpx;
		}
		
		.organizer-bio {
			font-size: 24rpx;
			color: #666;
			line-height: 1.4;
		}
	}
	
	.organizer-action .contact-button {
		width: 60rpx;
		height: 60rpx;
		background-color: #f8f9fa;
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		transition: all 0.3s ease;
	}
	
	.organizer-action .contact-button:active {
		background-color: #e9ecef;
		transform: scale(0.95);
	}
	
	.organizer-description {
		padding: 20rpx;
		background-color: #f8f9fa;
		border-radius: 12rpx;
		border-left: 4rpx solid #667eea;
		
		.description-text {
			font-size: 26rpx;
			color: #555;
			line-height: 1.5;
		}
	}
	
	/* 参与者信息卡片样式 */
	.participants-card {
		background-color: #fff;
		border-radius: 20rpx;
		padding: 30rpx;
		margin-bottom: 24rpx;
		box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.08);
		border: 1rpx solid #f0f0f0;
		cursor: pointer;
		transition: all 0.3s ease;
	}
	
	.participants-card:active {
		transform: translateY(2rpx);
		box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.12);
	}
	
	.participants-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 24rpx;
	}
	
	.participants-header .header-left {
		display: flex;
		align-items: center;
		gap: 12rpx;
	}
	
	.participants-header .header-left .participants-title {
		font-size: 30rpx;
		font-weight: 600;
		color: #333;
	}
	
	.participants-header .header-left .participants-count {
		background-color: #28a745;
		border-radius: 50%;
		width: 40rpx;
		height: 40rpx;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	
	.participants-header .header-left .participants-count .count-text {
		color: #fff;
		font-size: 20rpx;
		font-weight: bold;
	}
	
	.participants-header .header-right .manage-button {
		display: flex;
		align-items: center;
		gap: 6rpx;
		background-color: #f0f4ff;
		padding: 8rpx 16rpx;
		border-radius: 20rpx;
		border: 1rpx solid #e3f2fd;
		transition: all 0.3s ease;
	}
	
	.participants-header .header-right .manage-button:active {
		background-color: #e3f2fd;
		transform: scale(0.95);
	}
	
	.participants-header .header-right .manage-button .manage-text {
		font-size: 24rpx;
		color: #667eea;
		font-weight: 500;
	}
	
	.participants-header .header-right .capacity-display .capacity-text {
		font-size: 24rpx;
		color: #999;
		background-color: #f8f9fa;
		padding: 6rpx 12rpx;
		border-radius: 12rpx;
	}
	
	.participants-content .participants-grid {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 24rpx;
		justify-items: center;
	}
	
	.participants-content .participant-item {
		display: flex;
		flex-direction: column;
		align-items: center;
	}
	
	.participants-content .participant-item .participant-avatar-wrapper {
		position: relative;
		margin-bottom: 8rpx;
	}
	
	.participants-content .participant-item .participant-avatar-wrapper .participant-avatar {
		width: 80rpx;
		height: 80rpx;
		border-radius: 50%;
		border: 2rpx solid #fff;
		box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.1);
	}
	
	.participants-content .participant-item .participant-avatar-wrapper .self-indicator {
		position: absolute;
		bottom: -3rpx;
		right: -3rpx;
		width: 28rpx;
		height: 28rpx;
		background-color: #ff6b35;
		border-radius: 50%;
		border: 2rpx solid #fff;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	
	.participants-content .participant-item .participant-avatar-wrapper .self-indicator .self-text {
		color: #fff;
		font-size: 16rpx;
		font-weight: bold;
	}
	
	.participants-content .participant-item .participant-name {
		font-size: 22rpx;
		color: #666;
		text-align: center;
		max-width: 80rpx;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	
	.participants-content .more-participants {
		display: flex;
		flex-direction: column;
		align-items: center;
	}
	
	.participants-content .more-participants .more-avatar {
		width: 80rpx;
		height: 80rpx;
		border-radius: 50%;
		background-color: #f0f0f0;
		border: 2rpx solid #fff;
		box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.1);
		display: flex;
		align-items: center;
		justify-content: center;
		margin-bottom: 8rpx;
	}
	
	.participants-content .more-participants .more-avatar .more-text {
		font-size: 20rpx;
		color: #999;
		font-weight: 500;
	}
	
	.participants-content .more-participants .more-label {
		font-size: 22rpx;
		color: #999;
	}
	
	.empty-participants {
		text-align: center;
		padding: 60rpx 20rpx;
	}
	
	.empty-participants .empty-text {
		display: block;
		margin-top: 16rpx;
		font-size: 26rpx;
		color: #ccc;
	}
	
	/* 叠放头像样式 */
	.participants-avatars {
		margin-top: 5rpx;
		padding: 10rpx 0;
	}
	
	.avatar-stack {
		position: relative;
		display: flex;
		align-items: center;
		height: 50rpx;
		margin-bottom: 5rpx;
	}
	
	.avatar-circle {
		position: absolute;
		width: 40rpx;
		height: 40rpx;
		border-radius: 50%;
		border: 2rpx solid #ffffff;
		box-shadow: 0 1rpx 4rpx rgba(0, 0, 0, 0.1);
		background-color: #f5f5f5;
	}
	.consume-info {
		padding: 20rpx 0;
	}
	
	.consume-grid {
		display: flex;
		flex-direction: column;
		gap: 20rpx;
	}
	
	.consume-item {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 24rpx 20rpx;
		background: linear-gradient(135deg, #f8f9fa 0%, #ffffff 100%);
		border-radius: 16rpx;
		border-left: 4rpx solid #e9ecef;
		box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.04);
		transition: all 0.3s ease;
	}
	
	.consume-item.total {
		border-left-color: #FF6B35;
		background: linear-gradient(135deg, #fff5f2 0%, #ffffff 100%);
	}
	
	.consume-item:hover {
		box-shadow: 0 4rpx 16rpx rgba(0, 0, 0, 0.08);
		transform: translateY(-2rpx);
	}
	
	.consume-label {
		display: flex;
		align-items: center;
		gap: 12rpx;
		
		.label-text {
			font-size: 28rpx;
			color: #666;
			font-weight: 500;
		}
	}
	
	.consume-amount {
		font-size: 32rpx;
		font-weight: bold;
		color: #333;
		
		&.total-amount {
			font-size: 36rpx;
			color: #FF6B35;
		}
		
		&.deduct-amount {
			color: #28A745;
		}
	}
	
	.button-area {
		margin: 40rpx 0;
		padding: 20rpx 0;
		display: flex;
		flex-direction: column;
		gap: 20rpx;
		width: 100%;
	}
	
	.action-button {
		width: 100%;
		border-radius: 8rpx;
		height: 80rpx;
		line-height: 80rpx;
		font-size: 32rpx;
	}
	
	/* 消费明细样式 */
	.consume-detail {
		padding: 10rpx 0;
	}
	
	.consume-card {
		background-color: #fff;
		border-radius: 16rpx;
		padding: 24rpx;
		margin-bottom: 16rpx;
		box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.08);
		border: 1rpx solid #f0f0f0;
		transition: all 0.3s ease;
		
		&:last-child {
			margin-bottom: 0;
		}
		
		&:hover {
			box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.12);
		}
	}
	
	.consume-header {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		margin-bottom: 16rpx;
	}
	
	.consume-title-section {
		flex: 1;
		margin-right: 20rpx;
	}
	
	.consume-title {
		font-size: 32rpx;
		font-weight: 600;
		color: #333;
		margin-bottom: 8rpx;
		line-height: 1.4;
	}
	
	.consume-type-badge {
		display: inline-block;
		padding: 4rpx 12rpx;
		border-radius: 12rpx;
		font-size: 20rpx;
		
		&.type-food { background-color: #fff2e8; color: #ff6b35; }
		&.type-transport { background-color: #e8f4ff; color: #1890ff; }
		&.type-accommodation { background-color: #f6ffed; color: #52c41a; }
		&.type-entertainment { background-color: #fff0f6; color: #eb2f96; }
		&.type-shopping { background-color: #f9f0ff; color: #722ed1; }
		&.type-ticket { background-color: #fff7e6; color: #fa8c16; }
		&.type-other { background-color: #f5f5f5; color: #666; }
	}
	
	.type-text {
		font-weight: 500;
	}
	
	.consume-amount-section {
		text-align: right;
	}
	
	.amount {
		font-size: 36rpx;
		font-weight: bold;
		color: #ff6b35;
	}
	
	.consume-meta {
		display: flex;
		justify-content: space-between;
		margin-bottom: 16rpx;
		flex-wrap: wrap;
		gap: 12rpx;
	}
	
	.meta-item {
		display: flex;
		align-items: center;
		gap: 6rpx;
	}
	
	.meta-text {
		font-size: 24rpx;
		color: #999;
	}
	
	.consume-participants {
		display: flex;
		align-items: center;
		margin-bottom: 12rpx;
		gap: 12rpx;
	}
	
	.participants-label {
		font-size: 24rpx;
		color: #666;
		white-space: nowrap;
	}
	
	.participants-avatars {
		display: flex;
		align-items: center;
		gap: 8rpx;
	}
	
	.participant-mini-avatar {
		width: 32rpx;
		height: 32rpx;
		border-radius: 50%;
		border: 1rpx solid #fff;
		box-shadow: 0 1rpx 3rpx rgba(0, 0, 0, 0.1);
	}
	
	.more-count {
		width: 32rpx;
		height: 32rpx;
		border-radius: 50%;
		background-color: #f0f0f0;
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: 18rpx;
		color: #666;
	}
	
	.consume-remark {
		display: flex;
		align-items: flex-start;
		gap: 8rpx;
		padding: 12rpx;
		background-color: #f8f9fa;
		border-radius: 8rpx;
		border-left: 3rpx solid #e9ecef;
	}
	
	.remark-text {
		font-size: 24rpx;
		color: #666;
		line-height: 1.5;
		flex: 1;
	}
	
	.no-consume {
		text-align: center;
		padding: 80rpx 20rpx;
		
		.no-data-text {
			display: block;
			margin-top: 20rpx;
			font-size: 28rpx;
			color: #999;
		}
		
		.no-data-tip {
			display: block;
			margin-top: 12rpx;
			font-size: 24rpx;
			color: #ccc;
		}
	}
	
	/* 抽屉菜单样式 */
	.drawer-container {
		height: 100vh;
		background: linear-gradient(to bottom, #f8f9fa 0%, #ffffff 100%);
		display: flex;
		flex-direction: column;
	}
	
	.drawer-header {
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		padding: 60rpx 30rpx 30rpx;
		color: #fff;
		position: relative;
		overflow: hidden;
		
		&::before {
			content: '';
			position: absolute;
			top: 0;
			right: 0;
			width: 120rpx;
			height: 120rpx;
			background: radial-gradient(circle, rgba(255,255,255,0.1) 0%, transparent 70%);
			border-radius: 50%;
			transform: translate(30%, -30%);
		}
	}
	
	.header-content {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 16rpx;
		position: relative;
		z-index: 1;
	}
	
	.header-title-section {
		display: flex;
		align-items: center;
		gap: 12rpx;
	}
	
	.drawer-title {
		font-size: 36rpx;
		font-weight: 700;
		color: #fff;
		text-shadow: 0 2rpx 4rpx rgba(0, 0, 0, 0.3);
	}
	
	.close-button {
		width: 48rpx;
		height: 48rpx;
		background: rgba(255, 255, 255, 0.15);
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		transition: all 0.3s ease;
		
		&:active {
			transform: scale(0.9);
			background: rgba(255, 255, 255, 0.25);
		}
	}
	
	.header-subtitle {
		position: relative;
		z-index: 1;
	}
	
	.subtitle-text {
		font-size: 24rpx;
		color: rgba(255, 255, 255, 0.8);
		font-weight: 400;
	}
	
	.party-list {
		flex: 1;
		padding: 20rpx 0;
		overflow-y: auto;
	}
	
	.party-item {
		position: relative;
		margin: 0 20rpx 16rpx;
		background: #fff;
		border-radius: 20rpx;
		overflow: hidden;
		cursor: pointer;
		transition: all 0.3s ease;
		box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.08);
		border: 2rpx solid transparent;
		
		&:active {
			transform: translateY(2rpx);
			box-shadow: 0 1rpx 6rpx rgba(0, 0, 0, 0.12);
		}
		
		&.active {
			border-color: #667eea;
			box-shadow: 0 8rpx 24rpx rgba(102, 126, 234, 0.25);
			transform: translateY(-2rpx);
			
			.party-item-content {
				background: linear-gradient(135deg, rgba(102, 126, 234, 0.03) 0%, rgba(255, 255, 255, 1) 100%);
			}
		}
	}
	
	.party-item-content {
		padding: 24rpx;
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
	}
	
	.party-info {
		flex: 1;
		margin-right: 16rpx;
	}
	
	.party-name-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-bottom: 12rpx;
	}
	
	.party-name {
		font-size: 30rpx;
		font-weight: 600;
		color: #333;
		line-height: 1.3;
		max-width: 200rpx;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	
	.current-indicator {
		width: 32rpx;
		height: 32rpx;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		box-shadow: 0 2rpx 8rpx rgba(102, 126, 234, 0.3);
		animation: pulse 2s infinite;
	}
	
	@keyframes pulse {
		0%, 100% { transform: scale(1); }
		50% { transform: scale(1.1); }
	}
	
	.party-meta-info {
		display: flex;
		flex-direction: column;
		gap: 8rpx;
		margin-bottom: 12rpx;
	}
	
	.meta-item {
		display: flex;
		align-items: center;
		gap: 8rpx;
	}
	
	.meta-text {
		font-size: 22rpx;
		color: #666;
		max-width: 160rpx;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	
	.party-description {
		font-size: 24rpx;
		color: #999;
		line-height: 1.4;
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	
	.party-status-badge {
		padding: 6rpx 12rpx;
		border-radius: 12rpx;
		min-width: 60rpx;
		text-align: center;
		
		&.active {
			background: linear-gradient(135deg, #28a745 0%, #20c997 100%);
		}
		
		&.upcoming {
			background: linear-gradient(135deg, #007bff 0%, #6610f2 100%);
		}
		
		&.ended {
			background: linear-gradient(135deg, #6c757d 0%, #495057 100%);
		}
	}
	
	.status-badge-text {
		font-size: 20rpx;
		color: #fff;
		font-weight: 500;
		text-shadow: 0 1rpx 2rpx rgba(0, 0, 0, 0.2);
	}
	
	.active-line {
		position: absolute;
		left: 0;
		top: 50%;
		transform: translateY(-50%);
		width: 6rpx;
		height: 60%;
		background: linear-gradient(to bottom, #667eea 0%, #764ba2 100%);
		border-radius: 0 3rpx 3rpx 0;
		box-shadow: 2rpx 0 8rpx rgba(102, 126, 234, 0.4);
	}
	
	.drawer-footer {
		padding: 20rpx 30rpx 40rpx;
		border-top: 1rpx solid #f0f0f0;
		background: #fff;
	}
	
	.create-button-wrapper {
		width: 100%;
		text-decoration: none;
	}
	
	.create-button {
		width: 100%;
		height: 80rpx;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		border-radius: 16rpx;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 12rpx;
		cursor: pointer;
		transition: all 0.3s ease;
		box-shadow: 0 4rpx 16rpx rgba(102, 126, 234, 0.3);
		
		&:active {
			transform: translateY(2rpx);
			box-shadow: 0 2rpx 8rpx rgba(102, 126, 234, 0.4);
		}
	}
	
	.create-button-text {
		font-size: 28rpx;
		color: #fff;
		font-weight: 600;
		text-shadow: 0 1rpx 2rpx rgba(0, 0, 0, 0.2);
	}
	
	/* 推广区域样式 */
	.promotion-section {
		margin-top: 40rpx;
		padding-bottom: 40rpx;
	}
	
	.promotion-card {
		position: relative;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		border-radius: 24rpx;
		margin-top: 30rpx;
		margin-bottom: 100rpx;
		overflow: hidden;
		box-shadow: 0 12rpx 40rpx rgba(102, 126, 234, 0.3);
	}
	
	.promotion-background {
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
			width: 120rpx;
			height: 120rpx;
			top: -20rpx;
			right: -20rpx;
			animation: float1 6s ease-in-out infinite;
		}
		
		&.circle-2 {
			width: 80rpx;
			height: 80rpx;
			bottom: -10rpx;
			left: 30rpx;
			animation: float2 8s ease-in-out infinite;
		}
		
		&.circle-3 {
			width: 60rpx;
			height: 60rpx;
			top: 50%;
			right: 80rpx;
			animation: float3 7s ease-in-out infinite;
		}
	}
	
	@keyframes float1 {
		0%, 100% { transform: translateY(0) rotate(0deg); }
		50% { transform: translateY(-10rpx) rotate(180deg); }
	}
	
	@keyframes float2 {
		0%, 100% { transform: translateX(0) scale(1); }
		50% { transform: translateX(10rpx) scale(1.1); }
	}
	
	@keyframes float3 {
		0%, 100% { transform: scale(1) rotate(0deg); }
		50% { transform: scale(1.2) rotate(180deg); }
	}
	
	.promotion-content {
		position: relative;
		z-index: 1;
		padding: 40rpx 30rpx;
		display: flex;
		align-items: center;
		gap: 20rpx;
	}
	
	.promotion-icon {
		width: 80rpx;
		height: 80rpx;
		background: rgba(255, 255, 255, 0.15);
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		backdrop-filter: blur(10rpx);
		-webkit-backdrop-filter: blur(10rpx);
		border: 2rpx solid rgba(255, 255, 255, 0.2);
	}
	
	.promotion-text {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 8rpx;
	}
	
	.promotion-title {
		font-size: 32rpx;
		font-weight: 700;
		color: #fff;
		text-shadow: 0 2rpx 4rpx rgba(0, 0, 0, 0.3);
	}
	
	.promotion-subtitle {
		font-size: 24rpx;
		color: rgba(255, 255, 255, 0.8);
		line-height: 1.4;
	}
	
	.promotion-action {
		flex-shrink: 0;
	}
	
	.invite-button {
		background: rgba(255, 255, 255, 0.2);
		border: 2rpx solid rgba(255, 255, 255, 0.3);
		border-radius: 50rpx;
		padding: 16rpx 24rpx;
		display: flex;
		align-items: center;
		gap: 8rpx;
		cursor: pointer;
		transition: all 0.3s ease;
		backdrop-filter: blur(10rpx);
		-webkit-backdrop-filter: blur(10rpx);
		
		&:active {
			transform: scale(0.95);
			background: rgba(255, 255, 255, 0.3);
		}
	}
	
	.invite-text {
		font-size: 26rpx;
		color: #fff;
		font-weight: 500;
		text-shadow: 0 1rpx 2rpx rgba(0, 0, 0, 0.2);
	}
	
	.feature-grid {
		display: grid;
		grid-template-columns: repeat(2, 1fr);
		gap: 20rpx;
	}
	
	.feature-item {
		background: #fff;
		border-radius: 20rpx;
		padding: 30rpx 20rpx;
		display: flex;
		flex-direction: column;
		align-items: center;
		text-align: center;
		cursor: pointer;
		transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
		box-shadow: 0 4rpx 16rpx rgba(0, 0, 0, 0.08);
		border: 2rpx solid transparent;
		position: relative;
		overflow: hidden;
		
		&::before {
			content: '';
			position: absolute;
			top: 0;
			left: 0;
			right: 0;
			bottom: 0;
			background: linear-gradient(135deg, transparent 0%, rgba(102, 126, 234, 0.02) 100%);
			transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
		}
		
		&::after {
			content: '';
			position: absolute;
			top: 50%;
			left: 50%;
			width: 0;
			height: 0;
			background: radial-gradient(circle, rgba(102, 126, 234, 0.1) 0%, transparent 70%);
			border-radius: 50%;
			transform: translate(-50%, -50%);
			transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
		}
		
		&:active {
			transform: translateY(2rpx) scale(0.98);
			box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.15);
			border-color: rgba(102, 126, 234, 0.3);
			
			&::before {
				background: linear-gradient(135deg, rgba(102, 126, 234, 0.05) 0%, rgba(102, 126, 234, 0.12) 100%);
			}
			
			&::after {
				width: 200rpx;
				height: 200rpx;
			}
			
			.feature-icon {
				transform: scale(1.1);
			}
		}
	}
	.feature-icon {
		width: 64rpx;
		height: 64rpx;
		border-radius: 16rpx;
		display: flex;
		align-items: center;
		justify-content: center;
		margin-bottom: 16rpx;
		position: relative;
		z-index: 1;
		transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
		
		&.gradient-blue {
			background: linear-gradient(135deg, #007AFF 0%, #5856D6 100%);
			box-shadow: 0 4rpx 12rpx rgba(0, 122, 255, 0.3);
			
			&:active {
				box-shadow: 0 6rpx 16rpx rgba(0, 122, 255, 0.4);
			}
		}
		
		&.gradient-green {
			background: linear-gradient(135deg, #28A745 0%, #20C997 100%);
			box-shadow: 0 4rpx 12rpx rgba(40, 167, 69, 0.3);
			
			&:active {
				box-shadow: 0 6rpx 16rpx rgba(40, 167, 69, 0.4);
			}
		}
		
		&.gradient-purple {
			background: linear-gradient(135deg, #6F42C1 0%, #E83E8C 100%);
			box-shadow: 0 4rpx 12rpx rgba(111, 66, 193, 0.3);
			
			&:active {
				box-shadow: 0 6rpx 16rpx rgba(111, 66, 193, 0.4);
			}
		}
		
		&.gradient-orange {
			background: linear-gradient(135deg, #FF6B35 0%, #F89500 100%);
			box-shadow: 0 4rpx 12rpx rgba(255, 107, 53, 0.3);
			
			&:active {
				box-shadow: 0 6rpx 16rpx rgba(255, 107, 53, 0.4);
			}
		}
	}
	
	.feature-title {
		font-size: 28rpx;
		font-weight: 600;
		color: #333;
		margin-bottom: 8rpx;
		position: relative;
		z-index: 1;
	}
	
	.feature-desc {
		font-size: 22rpx;
		color: #999;
		line-height: 1.3;
		position: relative;
		z-index: 1;
	}
	
	/* 录音弹窗样式 */
	.voice-recorder-overlay {
		position: fixed;
		top: 0;
		left: 0;
		right: 0;
		bottom: 0;
		background: rgba(0, 0, 0, 0.8);
		backdrop-filter: blur(20rpx);
		-webkit-backdrop-filter: blur(20rpx);
		display: flex;
		align-items: center;
		justify-content: center;
		z-index: 9999;
	}
	
	.voice-recorder-container {
		width: 600rpx;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		border-radius: 40rpx;
		padding: 60rpx 40rpx;
		position: relative;
		box-shadow: 0 20rpx 60rpx rgba(0, 0, 0, 0.3);
	}
	
	.close-button {
		position: absolute;
		top: 30rpx;
		right: 30rpx;
		width: 60rpx;
		height: 60rpx;
		background: rgba(255, 255, 255, 0.2);
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		transition: all 0.3s ease;
		
		&:active {
			background: rgba(255, 255, 255, 0.3);
			transform: scale(0.95);
		}
	}
	
	.recorder-header {
		text-align: center;
		margin-bottom: 60rpx;
	}
	
	.recorder-title {
		font-size: 36rpx;
		font-weight: 700;
		color: #fff;
		display: block;
		margin-bottom: 16rpx;
		text-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.3);
	}
	
	.recorder-subtitle {
		font-size: 26rpx;
		color: rgba(255, 255, 255, 0.8);
		text-shadow: 0 1rpx 4rpx rgba(0, 0, 0, 0.2);
	}
	
	.recorder-main {
		display: flex;
		flex-direction: column;
		align-items: center;
		position: relative;
		margin-bottom: 60rpx;
	}
	
	.voice-waves {
		position: absolute;
		top: 50%;
		left: 50%;
		transform: translate(-50%, -50%);
		pointer-events: none;
	}
	
	.wave {
		position: absolute;
		border: 2rpx solid rgba(255, 255, 255, 0.3);
		border-radius: 50%;
		animation: wave-animation 2s ease-out infinite;
		
		&.wave-1 {
			width: 200rpx;
			height: 200rpx;
			top: -100rpx;
			left: -100rpx;
			animation-delay: 0s;
		}
		
		&.wave-2 {
			width: 240rpx;
			height: 240rpx;
			top: -120rpx;
			left: -120rpx;
			animation-delay: 0.5s;
		}
		
		&.wave-3 {
			width: 280rpx;
			height: 280rpx;
			top: -140rpx;
			left: -140rpx;
			animation-delay: 1s;
		}
		
		&.wave-4 {
			width: 320rpx;
			height: 320rpx;
			top: -160rpx;
			left: -160rpx;
			animation-delay: 1.5s;
		}
	}
	
	@keyframes wave-animation {
		0% {
			opacity: 1;
			transform: scale(0.5);
		}
		100% {
			opacity: 0;
			transform: scale(1);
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
	}
	
	.button-inner {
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
	}
	
	.recorder-tips {
		text-align: center;
		margin-bottom: 40rpx;
	}
	
	.tip-text {
		font-size: 24rpx;
		color: rgba(255, 255, 255, 0.7);
		text-shadow: 0 1rpx 2rpx rgba(0, 0, 0, 0.2);
	}
	
	.recording-result {
		background: rgba(255, 255, 255, 0.1);
		border-radius: 20rpx;
		padding: 30rpx;
		backdrop-filter: blur(10rpx);
		-webkit-backdrop-filter: blur(10rpx);
	}
	
	.result-header {
		display: flex;
		align-items: flex-start;
		gap: 12rpx;
		margin-bottom: 0;
	}
	
	.result-title {
		font-size: 28rpx;
		font-weight: 600;
		color: #fff;
		line-height: 1.5;
		word-wrap: break-word;
		word-break: break-all;
		flex: 1;
	}
	
	.ai-note-actions {
		margin-top: 32rpx;
		padding-top: 24rpx;
		border-top: 1rpx solid rgba(255, 255, 255, 0.2);
		display: flex;
		justify-content: center;
	}
	
	.ai-note-btn {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 12rpx;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		border: none;
		border-radius: 30rpx;
		padding: 20rpx 40rpx;
		font-size: 28rpx;
		font-weight: 600;
		color: #fff;
		transition: all 0.3s ease;
		box-shadow: 0 8rpx 25rpx rgba(102, 126, 234, 0.4);
		min-width: 200rpx;
		
		&:active {
			transform: scale(0.95);
			box-shadow: 0 6rpx 18rpx rgba(102, 126, 234, 0.3);
		}
		
		&.disabled {
			background: rgba(255, 255, 255, 0.2);
			box-shadow: none;
			opacity: 0.6;
			transform: none;
			
			&:active {
				transform: none;
			}
		}
	}
	
	.ai-note-text {
		font-size: 28rpx;
		font-weight: 600;
	}
	
	.result-actions {
		display: flex;
		gap: 20rpx;
		justify-content: center;
	}
	
	.action-btn {
		flex: 1;
		height: 64rpx;
		background: rgba(255, 255, 255, 0.2);
		border: 2rpx solid rgba(255, 255, 255, 0.3);
		border-radius: 32rpx;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8rpx;
		font-size: 24rpx;
		color: #fff;
		transition: all 0.3s ease;
		
		&:active {
			transform: scale(0.95);
			background: rgba(255, 255, 255, 0.3);
		}
		
		&.save-btn:active {
			background: rgba(40, 167, 69, 0.6);
		}
		
		&.delete-btn:active {
			background: rgba(255, 107, 107, 0.6);
		}
	}
	.copyright-info {
		text-align: center;
		margin-bottom: 100rpx;
		font-size: 24rpx;
		color: rgba(255, 255, 255, 0.2);
	}
	.copyright-text {
		font-size: 24rpx;
		color: rgba(0, 0, 0, 0.2);
	}
</style>
