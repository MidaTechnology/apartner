
import { request } from "./request"

export const api = {
  // 登录
  login(data) {
    return request({
      url: '/session/login',
      method: 'POST',
      data
    })
  },

  // 获取用户信息
  getUser() {
    return request({
      url: '/user',
      method: 'GET'
    })
  },

  // 更新用户信息
  updateUser(data) {
    return request({
      url: '/user',
      method: 'POST',
      data
    })
  },

  getUserInfo(id) {
    return request({
      url: '/user?id=' + id,
      method: 'GET'
    })
  },

  // 获取 Party 列表
  getPartyList(params) {
    return request({
      url: '/party_list',
      method: 'GET',
      params
    })
  },

  // 创建 Party
  createParty(data) {
    return request({
      url: '/party',
      method: 'POST',
      data
    })
  },

  updateParty(id, data) {
    return request({
      url: `/party/${id}`,
      method: 'POST',
      data
    })
  },

  // 查找 Party
  findParty(keyword = null) {
    return request({
      url: '/find_party',
      method: 'GET',
      params: { keyword }
    })
  },

  // 获取 Party 详情
  getParty(id) {
    return request({
      url: `/party/${id}`,
      method: 'GET'
    })
  },

  joinParty(id) {
    return request({
      url: `/party/${id}/join`,
      method: 'POST'
    })
  },

  leaveParty(id) {
    return request({
      url: `/party/${id}/leave`,
      method: 'POST'
    })
  },

  addParticipant(id, data) {
    return request({
      url: `/party/${id}/participant`,
      method: 'POST',
      data
    })
  },

  deleteParticipant(id, participantId) {
    return request({
      url: `/party/${id}/participant/${participantId}/delete`,
      method: 'POST'
    })
  },

  addConsume(id, data) {
    return request({
      url: `/party/${id}/consume`,
      method: 'POST',
      data
    })
  },

  deleteConsume(id, consumeId) {
    return request({
      url: `/party/${id}/consume/${consumeId}/delete`,
      method: 'POST'
    })
  },

  addImage(id, image) {
    return request({
      url: `/party/${id}/image`,
      method: 'POST',
      data: { image: image }
    })
  },

  aiNote(id, text) {
    return request({
      url: `/party/${id}/ai_note`,
      method: 'POST',
      data: { text: text }
    })
  },
  getItinerary(id) {
    return request({
      url: `/party/${id}/itinerary`,
      method: 'GET'
    })
  },
  aiItinerary(id, text) {
    return request({
      url: `/party/${id}/ai_itinerary`,
      method: 'POST',
      data: { text: text }
    })
  },
}