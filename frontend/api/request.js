let BASE_URL
// #ifdef H5
BASE_URL = '/api/v1'
// #endif

// #ifdef MP-WEIXIN
BASE_URL = 'https://xxx/api/v1'
// #endif

export function request(options) {
  return new Promise((resolve, reject) => {
    uni.showLoading()
    uni.request({
      url: BASE_URL + options.url,
      method: options.method || 'GET',
      data: options.data || {},
      header: {
        'Content-Type': 'application/json',
        'Authorization': uni.getStorageSync('access_token') || ''
      },
      success: (res) => {
        try {
          if (res.statusCode === 200) {
              // 确保数据被正确解析为JSON
              try {
                  const data = typeof res.data === 'string' ? JSON.parse(res.data) : res.data
                  resolve(data)
              } catch (error) {
                  console.error('JSON解析失败:', error)
                  resolve(res.data) // 如果解析失败，返回原始数据
              }
          } else {
              console.log(res.statusCode)
              if (res.statusCode === 401) {
                  uni.showToast({
                      title: '登录已过期，请重新登录',
                      icon: 'none'
                  })
                  
                  // 获取当前页面路径作为回调参数
                  const pages = getCurrentPages()
                  if (pages.length > 0) {
                      const currentPage = pages[pages.length - 1]
                      const currentRoute = '/' + currentPage.route
                      const currentOptions = currentPage.options || {}
                      
                      // 构建完整的当前页面URL（包含参数）
                      let currentUrl = currentRoute
                      const params = Object.keys(currentOptions)
                      if (params.length > 0) {
                          const queryString = params.map(key => `${key}=${currentOptions[key]}`).join('&')
                          currentUrl += `?${queryString}`
                      }
                      
                      // 避免循环跳转到登录页
                      if (!currentUrl.includes('/pages/session/login')) {
                          const encodedUrl = encodeURIComponent(currentUrl)
                          const loginUrl = `/pages/session/login?redirect=${encodedUrl}`
                          console.log('API 401错误，跳转到登录页，回调地址:', currentUrl)
                          
                          // 延迟跳转，确保Toast显示
                          setTimeout(() => {
                              uni.reLaunch({
                                  url: loginUrl
                              })
                          }, 1500);
                          return
                      }
                  }
                  
                  // 默认跳转（无回调参数）
                  setTimeout(() => {
                      uni.reLaunch({
                          url: '/pages/session/login'
                      })
                  }, 1500);
              } else {
                  let errorData = res.data
                  try {
                      errorData = typeof res.data === 'string' ? JSON.parse(res.data) : res.data
                  } catch (error) {
                      console.error('错误响应JSON解析失败:', error)
                  }
                  uni.showToast({
                      title: errorData.message || '请求失败',
                      icon: 'none'
                  })
              }
              reject(res)
          }
        } catch (error) {
          console.error('处理响应时出错:', error)
          reject(error)
        }
      },
      fail: (err) => {
        try {
          console.log(err)
          uni.showToast({
            title: '请求失败',
            icon: 'none'
          })
          reject(err)
        } catch (error) {
          console.error('处理错误时出错:', error)
          reject(error)
        }
      },
      complete: () => {
        try {
          uni.hideLoading()
        } catch (error) {
          console.error('hideLoading失败:', error)
        }
      }
    })
  })
}