let BASE_URL
// #ifdef H5
BASE_URL = '/api/v1'
// #endif

// #ifdef MP-WEIXIN
BASE_URL = 'https://xxx/api/v1'
// #endif
    
export function upload(filepath) {
  return new Promise((resolve, reject) => {
    uni.uploadFile({
      url: BASE_URL + '/user/upload',
      filePath: filepath,
      name: 'file',
      header: {
        'Authorization': uni.getStorageSync('access_token') || ''
      },
      success: (res) => {
        if (res.statusCode === 200) {
            console.log('上传成功:', res.data)
            try {
                const data = typeof res.data === 'string' ? JSON.parse(res.data) : res.data
                resolve(data)
            } catch (error) {
                console.error('JSON解析失败:', error)
                reject(error)
            }
        } else {
            console.log(res.statusCode)
            if (res.statusCode === 401) {
                uni.showToast({
                    title: '未授权，请登录',
                    icon: 'none'
                })
                uni.reLaunch({
                    url: '/pages/session/login'
                })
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
                reject(res)
            }
        }
      },
      fail: (err) => {
        console.log(err)
        uni.showToast({
          title: '请求失败',
          icon: 'none'
        })
        reject(err)
      },
      complete: () => {
      }
    })
  })
}