let BASE_URL
// #ifdef H5
BASE_URL = '/asr'
// #endif

// #ifdef MP-WEIXIN
BASE_URL = 'https://xxx/asr'
// #endif

// Whisper 语音转文字 API
export const whisperApi = {
	/**
	 * 将音频文件转换为文字
	 * @param {string|Blob} audioFilePath - 音频文件路径或Blob对象
	 * @param {Object} options - 配置选项
	 * @returns {Promise} 转换结果
	 */
	async transcribe(audioFilePath, options = {}) {
		const {
			encode = true,
			task = 'transcribe',
			language = 'zh',
			output = 'txt'
		} = options;
		
		try {
			// 构建请求URL
			const url = `${BASE_URL}?encode=${encode}&task=${task}&language=${language}&output=${output}`;
			
			// #ifdef MP-WEIXIN
			// 微信小程序环境：直接使用 uni.uploadFile
			if (typeof audioFilePath === 'string') {
				return await this.transcribeWithUniUpload(audioFilePath, url);
			} else {
				throw new Error('微信小程序环境下仅支持文件路径');
			}
			// #endif
			
			// #ifdef H5
			// H5环境：使用FormData和fetch
			const formData = new FormData();
			
			// 处理不同类型的音频输入
			if (typeof audioFilePath === 'string') {
				// 如果是blob URL
				if (audioFilePath.startsWith('blob:')) {
					const response = await fetch(audioFilePath);
					const blob = await response.blob();
					formData.append('audio_file', blob, 'recording.webm');
				} else {
					throw new Error('H5环境下不支持文件路径，请使用blob URL');
				}
			} else if (audioFilePath instanceof Blob) {
				// 直接是Blob对象
				formData.append('audio_file', audioFilePath, 'recording.webm');
			} else {
				throw new Error('不支持的音频文件格式');
			}
			
			// 发送请求
			const response = await fetch(url, {
				method: 'POST',
				headers: {
					'accept': 'application/json'
				},
				body: formData
			});
			
			if (!response.ok) {
				throw new Error(`HTTP error! status: ${response.status}`);
			}
			
			const result = await response.text();
			return {
				success: true,
				text: result,
				message: '转换成功'
			};
			// #endif
			
		} catch (error) {
			console.error('Whisper转换失败:', error);
			return {
				success: false,
				text: '',
				message: error.message || '转换失败'
			};
		}
	},
	
	/**
	 * 使用uni.uploadFile处理小程序文件上传
	 * @param {string} filePath - 文件路径
	 * @param {string} url - 上传URL
	 * @returns {Promise} 上传结果
	 */
	async transcribeWithUniUpload(filePath, url) {
		return new Promise((resolve, reject) => {
			console.log('开始上传音频文件:', filePath);
			
			uni.uploadFile({
				url: url,
				filePath: filePath,
				name: 'audio_file',
				header: {
					'accept': 'application/json'
				},
				success: (res) => {
					console.log('上传响应:', res);
					
					if (res.statusCode === 200) {
						try {
							// 尝试解析JSON响应
							let responseData = res.data;
							if (typeof responseData === 'string') {
								// 如果返回的是纯文本，直接使用
								responseData = responseData.trim();
							}
							
							resolve({
								success: true,
								text: responseData,
								message: '转换成功'
							});
						} catch (parseError) {
							console.error('解析响应失败:', parseError);
							resolve({
								success: false,
								text: '',
								message: '响应解析失败'
							});
						}
					} else {
						reject(new Error(`上传失败，状态码: ${res.statusCode}, 响应: ${res.data}`));
					}
				},
				fail: (error) => {
					console.error('上传失败:', error);
					reject(new Error(`上传失败: ${error.errMsg || '未知错误'}`));
				}
			});
		});
	},
};

// 默认导出
export default whisperApi;