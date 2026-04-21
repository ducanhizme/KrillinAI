package handler

import (
	"krillin-ai/config"
	"krillin-ai/internal/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

var configUpdated bool

type ConfigRequest struct {
	App struct {
		SegmentDuration       int    `json:"segmentDuration"`
		TranscribeParallelNum int    `json:"transcribeParallelNum"`
		TranslateParallelNum  int    `json:"translateParallelNum"`
		TranscribeMaxAttempts int    `json:"transcribeMaxAttempts"`
		TranslateMaxAttempts  int    `json:"translateMaxAttempts"`
		MaxSentenceLength     int    `json:"maxSentenceLength"`
		Proxy                 string `json:"proxy"`
	} `json:"app"`
	Server struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	} `json:"server"`
	Llm struct {
		BaseUrl string `json:"baseUrl"`
		ApiKey  string `json:"apiKey"`
		Model   string `json:"model"`
	} `json:"llm"`
	Transcribe struct {
		Provider              string `json:"provider"`
		EnableGpuAcceleration bool   `json:"enableGpuAcceleration"`
		Openai                struct {
			BaseUrl string `json:"baseUrl"`
			ApiKey  string `json:"apiKey"`
			Model   string `json:"model"`
		} `json:"openai"`
		Fasterwhisper struct {
			Model string `json:"model"`
		} `json:"fasterwhisper"`
		Whisperkit struct {
			Model string `json:"model"`
		} `json:"whisperkit"`
		Whispercpp struct {
			Model string `json:"model"`
		} `json:"whispercpp"`
		Aliyun struct {
			Oss struct {
				AccessKeyId     string `json:"accessKeyId"`
				AccessKeySecret string `json:"accessKeySecret"`
				Bucket          string `json:"bucket"`
			} `json:"oss"`
			Speech struct {
				AccessKeyId     string `json:"accessKeyId"`
				AccessKeySecret string `json:"accessKeySecret"`
				AppKey          string `json:"appKey"`
			} `json:"speech"`
		} `json:"aliyun"`
		Gemini struct {
			ApiKey string `json:"apiKey"`
			Model  string `json:"model"`
		} `json:"gemini"`
	} `json:"transcribe"`
	Tts struct {
		Provider string `json:"provider"`
		Openai   struct {
			BaseUrl string `json:"baseUrl"`
			ApiKey  string `json:"apiKey"`
			Model   string `json:"model"`
		} `json:"openai"`
		Aliyun struct {
			Oss struct {
				AccessKeyId     string `json:"accessKeyId"`
				AccessKeySecret string `json:"accessKeySecret"`
				Bucket          string `json:"bucket"`
			} `json:"oss"`
			Speech struct {
				AccessKeyId     string `json:"accessKeyId"`
				AccessKeySecret string `json:"accessKeySecret"`
				AppKey          string `json:"appKey"`
			} `json:"speech"`
		} `json:"aliyun"`
		Gemini struct {
			ApiKey string `json:"apiKey"`
			Model  string `json:"model"`
		} `json:"gemini"`
	} `json:"tts"`
}

func (h *Handler) GetConfig(c *gin.Context) {
	configResponse := ConfigRequest{
		App: struct {
			SegmentDuration       int    `json:"segmentDuration"`
			TranscribeParallelNum int    `json:"transcribeParallelNum"`
			TranslateParallelNum  int    `json:"translateParallelNum"`
			TranscribeMaxAttempts int    `json:"transcribeMaxAttempts"`
			TranslateMaxAttempts  int    `json:"translateMaxAttempts"`
			MaxSentenceLength     int    `json:"maxSentenceLength"`
			Proxy                 string `json:"proxy"`
		}{
			SegmentDuration:       config.Conf.App.SegmentDuration,
			TranscribeParallelNum: config.Conf.App.TranscribeParallelNum,
			TranslateParallelNum:  config.Conf.App.TranslateParallelNum,
			TranscribeMaxAttempts: config.Conf.App.TranscribeMaxAttempts,
			TranslateMaxAttempts:  config.Conf.App.TranslateMaxAttempts,
			MaxSentenceLength:     config.Conf.App.MaxSentenceLength,
			Proxy:                 config.Conf.App.Proxy,
		},
		Server: struct {
			Host string `json:"host"`
			Port int    `json:"port"`
		}{
			Host: config.Conf.Server.Host,
			Port: config.Conf.Server.Port,
		},
		Llm: struct {
			BaseUrl string `json:"baseUrl"`
			ApiKey  string `json:"apiKey"`
			Model   string `json:"model"`
		}{
			BaseUrl: config.Conf.Llm.BaseUrl,
			ApiKey:  config.Conf.Llm.ApiKey,
			Model:   config.Conf.Llm.Model,
		},
	}

	configResponse.Transcribe.Provider = config.Conf.Transcribe.Provider
	configResponse.Transcribe.EnableGpuAcceleration = config.Conf.Transcribe.EnableGpuAcceleration
	configResponse.Transcribe.Openai.BaseUrl = config.Conf.Transcribe.Openai.BaseUrl
	configResponse.Transcribe.Openai.ApiKey = config.Conf.Transcribe.Openai.ApiKey
	configResponse.Transcribe.Openai.Model = config.Conf.Transcribe.Openai.Model
	configResponse.Transcribe.Fasterwhisper.Model = config.Conf.Transcribe.Fasterwhisper.Model
	configResponse.Transcribe.Whisperkit.Model = config.Conf.Transcribe.Whisperkit.Model
	configResponse.Transcribe.Whispercpp.Model = config.Conf.Transcribe.Whispercpp.Model
	configResponse.Transcribe.Aliyun.Oss.AccessKeyId = config.Conf.Transcribe.Aliyun.Oss.AccessKeyId
	configResponse.Transcribe.Aliyun.Oss.AccessKeySecret = config.Conf.Transcribe.Aliyun.Oss.AccessKeySecret
	configResponse.Transcribe.Aliyun.Oss.Bucket = config.Conf.Transcribe.Aliyun.Oss.Bucket
	configResponse.Transcribe.Aliyun.Speech.AccessKeyId = config.Conf.Transcribe.Aliyun.Speech.AccessKeyId
	configResponse.Transcribe.Aliyun.Speech.AccessKeySecret = config.Conf.Transcribe.Aliyun.Speech.AccessKeySecret
	configResponse.Transcribe.Aliyun.Speech.AppKey = config.Conf.Transcribe.Aliyun.Speech.AppKey
	configResponse.Transcribe.Gemini.ApiKey = config.Conf.Transcribe.Gemini.ApiKey
	configResponse.Transcribe.Gemini.Model = config.Conf.Transcribe.Gemini.Model

	configResponse.Tts.Provider = config.Conf.Tts.Provider
	configResponse.Tts.Openai.BaseUrl = config.Conf.Tts.Openai.BaseUrl
	configResponse.Tts.Openai.ApiKey = config.Conf.Tts.Openai.ApiKey
	configResponse.Tts.Openai.Model = config.Conf.Tts.Openai.Model
	configResponse.Tts.Aliyun.Oss.AccessKeyId = config.Conf.Tts.Aliyun.Oss.AccessKeyId
	configResponse.Tts.Aliyun.Oss.AccessKeySecret = config.Conf.Tts.Aliyun.Oss.AccessKeySecret
	configResponse.Tts.Aliyun.Oss.Bucket = config.Conf.Tts.Aliyun.Oss.Bucket
	configResponse.Tts.Aliyun.Speech.AccessKeyId = config.Conf.Tts.Aliyun.Speech.AccessKeyId
	configResponse.Tts.Aliyun.Speech.AccessKeySecret = config.Conf.Tts.Aliyun.Speech.AccessKeySecret
	configResponse.Tts.Aliyun.Speech.AppKey = config.Conf.Tts.Aliyun.Speech.AppKey
	configResponse.Tts.Gemini.ApiKey = config.Conf.Tts.Gemini.ApiKey
	configResponse.Tts.Gemini.Model = config.Conf.Tts.Gemini.Model

	c.JSON(http.StatusOK, response.Response{
		Error:  0,
		Msg:   "success",
		Data:  configResponse,
	})
}

func (h *Handler) UpdateConfig(c *gin.Context) {
	var req ConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.Response{
			Error:  -1,
			Msg:   "invalid request",
			Data:  nil,
		})
		return
	}

	config.ConfigBackup = config.Conf

	// 更新标记为已更新
	configUpdated = true

	// 更新配置
	config.Conf.App.SegmentDuration = req.App.SegmentDuration
	config.Conf.App.TranscribeParallelNum = req.App.TranscribeParallelNum
	config.Conf.App.TranslateParallelNum = req.App.TranslateParallelNum
	config.Conf.App.TranscribeMaxAttempts = req.App.TranscribeMaxAttempts
	config.Conf.App.TranslateMaxAttempts = req.App.TranslateMaxAttempts
	config.Conf.App.MaxSentenceLength = req.App.MaxSentenceLength
	config.Conf.App.Proxy = req.App.Proxy

	// 更新服务器配置
	config.Conf.Server.Host = req.Server.Host
	config.Conf.Server.Port = req.Server.Port

	// 更新 LLM 配置
	config.Conf.Llm.BaseUrl = req.Llm.BaseUrl
	config.Conf.Llm.ApiKey = req.Llm.ApiKey
	config.Conf.Llm.Model = req.Llm.Model

	// 更新转写配置
	config.Conf.Transcribe.Provider = req.Transcribe.Provider
	config.Conf.Transcribe.EnableGpuAcceleration = req.Transcribe.EnableGpuAcceleration
	config.Conf.Transcribe.Openai.BaseUrl = req.Transcribe.Openai.BaseUrl
	config.Conf.Transcribe.Openai.ApiKey = req.Transcribe.Openai.ApiKey
	config.Conf.Transcribe.Openai.Model = req.Transcribe.Openai.Model
	config.Conf.Transcribe.Fasterwhisper.Model = req.Transcribe.Fasterwhisper.Model
	config.Conf.Transcribe.Whisperkit.Model = req.Transcribe.Whisperkit.Model
	config.Conf.Transcribe.Whispercpp.Model = req.Transcribe.Whispercpp.Model
	config.Conf.Transcribe.Aliyun.Oss.AccessKeyId = req.Transcribe.Aliyun.Oss.AccessKeyId
	config.Conf.Transcribe.Aliyun.Oss.AccessKeySecret = req.Transcribe.Aliyun.Oss.AccessKeySecret
	config.Conf.Transcribe.Aliyun.Oss.Bucket = req.Transcribe.Aliyun.Oss.Bucket
	config.Conf.Transcribe.Aliyun.Speech.AccessKeyId = req.Transcribe.Aliyun.Speech.AccessKeyId
	config.Conf.Transcribe.Aliyun.Speech.AccessKeySecret = req.Transcribe.Aliyun.Speech.AccessKeySecret
	config.Conf.Transcribe.Aliyun.Speech.AppKey = req.Transcribe.Aliyun.Speech.AppKey
	config.Conf.Transcribe.Gemini.ApiKey = req.Transcribe.Gemini.ApiKey
	config.Conf.Transcribe.Gemini.Model = req.Transcribe.Gemini.Model

	// 更新 TTS 配置
	config.Conf.Tts.Provider = req.Tts.Provider
	config.Conf.Tts.Openai.BaseUrl = req.Tts.Openai.BaseUrl
	config.Conf.Tts.Openai.ApiKey = req.Tts.Openai.ApiKey
	config.Conf.Tts.Openai.Model = req.Tts.Openai.Model
	config.Conf.Tts.Aliyun.Oss.AccessKeyId = req.Tts.Aliyun.Oss.AccessKeyId
	config.Conf.Tts.Aliyun.Oss.AccessKeySecret = req.Tts.Aliyun.Oss.AccessKeySecret
	config.Conf.Tts.Aliyun.Oss.Bucket = req.Tts.Aliyun.Oss.Bucket
	config.Conf.Tts.Aliyun.Speech.AccessKeyId = req.Tts.Aliyun.Speech.AccessKeyId
	config.Conf.Tts.Aliyun.Speech.AccessKeySecret = req.Tts.Aliyun.Speech.AccessKeySecret
	config.Conf.Tts.Aliyun.Speech.AppKey = req.Tts.Aliyun.Speech.AppKey
	config.Conf.Tts.Gemini.ApiKey = req.Tts.Gemini.ApiKey
	config.Conf.Tts.Gemini.Model = req.Tts.Gemini.Model

	// 验证配置
	if err := config.CheckConfig(); err != nil {
		c.JSON(http.StatusBadRequest, response.Response{
			Error:  -1,
			Msg:   err.Error(),
			Data:  nil,
		})
		// 还原配置
		config.Conf = config.ConfigBackup
		return
	}

	// 保存配置到文件
	if err := config.SaveConfig(); err != nil {
		c.JSON(http.StatusInternalServerError, response.Response{
			Error:  -1,
			Msg:   "failed to save config",
			Data:  nil,
		})
		return
	}

	c.JSON(http.StatusOK, response.Response{
		Error:  0,
		Msg:   "success",
		Data:  nil,
	})
}
