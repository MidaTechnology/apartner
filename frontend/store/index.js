import { createStore } from 'vuex'
import { api } from '@/api/api.js'
const store = createStore({
	state: {
		user: {},
	},
	mutations: {
		login(state, access_token) {
			uni.setStorageSync('access_token', access_token);
			// 清空之前的用户信息，等待重新获取
			state.user = {};
		},
		logout(state) {
			uni.removeStorageSync('access_token');
			// 完全清空用户状态
			state.user = {};
		},
		saveUser(state, user) {
			state.user = {
				id: user.id,
				email: user.email || '',
				name: user.name || 'dodo',
				gender: user.gender || 0,
				avatar: user.avatar || '/static/avatar.png',
				bio: user.bio || '',
				region: user.region || '',
				labels: user.labels || []
			};
		},
		// 新增：清空用户信息的 mutation
		clearUser(state) {
			state.user = {};
		}
	},
	getters: {
		getUser(state) {
			return state.user;
		},
	},
	actions: {
		async fetchUser({ state, commit }) {
			try {
				const resp = await api.getUser();
				commit('saveUser', resp.data.user);
				return state.user;
			} catch (error) {
				console.error('获取用户信息失败:', error);
				// 如果获取用户信息失败，清空登录状态
				commit('logout');
				throw error;
			}
		},
		async checkLoginAndFetchUser({ state, dispatch, getters, commit }) {
			const at = uni.getStorageSync('access_token');
			if (!at || at === 'undefined' || at === 'null') {
				console.log('检查登录状态: 未登录');
				commit('clearUser');
				return false;
			}
			
			// 如果没有用户信息或用户ID无效，重新获取
			if (!state.user.id || state.user.id < 0) {
				console.log("重新获取用户信息");
				try {
					await dispatch('fetchUser');
					console.log('用户信息获取成功:', state.user);
					return true;
				} catch (error) {
					console.error('获取用户信息失败，清空登录状态');
					return false;
				}
			}
			
			console.log('检查登录状态: 已登录，用户信息存在');
			return true;
		}
	}
})

export default store
