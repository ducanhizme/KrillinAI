package gemini

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"go.uber.org/zap"

	"krillin-ai/config"
	"krillin-ai/internal/types"
	"krillin-ai/log"
)

type Client struct {
	ApiKey string
	Model  string
	Proxy  string
}

func NewClient(apiKey string, model string, proxy string) *Client {
	return &Client{
		ApiKey: apiKey,
		Model:  model,
		Proxy:  proxy,
	}
}

// Transcription STT interface
func (c *Client) Transcription(audioFile, language, workDir string) (*types.TranscriptionData, error) {
	audioContent, err := os.ReadFile(audioFile)
	if err != nil {
		log.GetLogger().Error("gemini read audio file failed", zap.Error(err))
		return nil, err
	}

	base64Audio := base64.StdEncoding.EncodeToString(audioContent)
	mimeType := "audio/wav"
	if filepath.Ext(audioFile) == ".mp3" {
		mimeType = "audio/mp3"
	} else if filepath.Ext(audioFile) == ".ogg" {
		mimeType = "audio/ogg"
	}

	prompt := "Transcribe this audio. Return ONLY a valid JSON array of objects. Each object MUST have: 'text' (string): the word spoken, 'start' (number): start time in seconds, 'end' (number): end time in seconds. Do not include markdown blocks like ```json."
	if language != "" {
		prompt = fmt.Sprintf("Transcribe this audio in language: %s. Return ONLY a valid JSON array of objects. Each object MUST have: 'text' (string): the word spoken, 'start' (number): start time in seconds, 'end' (number): end time in seconds. Do not include markdown blocks like ```json.", language)
	}

	reqBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"role": "user",
				"parts": []map[string]interface{}{
					{
						"inlineData": map[string]interface{}{
							"mimeType": mimeType,
							"data":     base64Audio,
						},
					},
					{
						"text": prompt,
					},
				},
			},
		},
		"generationConfig": map[string]interface{}{
			"responseMimeType": "application/json",
		},
	}

	reqBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", c.Model, c.ApiKey)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{}
	if c.Proxy != "" {
		proxyURL, err := http.ProxyFromEnvironment(req)
		if err == nil && proxyURL != nil {
			httpClient.Transport = &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			}
		} else if config.Conf.App.ParsedProxy != nil {
			httpClient.Transport = &http.Transport{
				Proxy: http.ProxyURL(config.Conf.App.ParsedProxy),
			}
		}
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		log.GetLogger().Error("gemini stt request failed", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.GetLogger().Error("gemini stt returned non-200", zap.Int("status", resp.StatusCode), zap.String("body", string(body)))
		return nil, fmt.Errorf("gemini stt returned %d: %s", resp.StatusCode, string(body))
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var responseMap map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &responseMap); err != nil {
		log.GetLogger().Error("gemini stt unmarshal failed", zap.Error(err))
		return nil, err
	}

	// Navigate to candidates[0].content.parts[0].text
	candidates, ok := responseMap["candidates"].([]interface{})
	if !ok || len(candidates) == 0 {
		return nil, fmt.Errorf("no candidates returned")
	}

	candidate := candidates[0].(map[string]interface{})
	content, ok := candidate["content"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("no content in candidate")
	}

	parts, ok := content["parts"].([]interface{})
	if !ok || len(parts) == 0 {
		return nil, fmt.Errorf("no parts in content")
	}

	part := parts[0].(map[string]interface{})
	text, ok := part["text"].(string)
	if !ok {
		return nil, fmt.Errorf("no text in part")
	}

	// The text should be a JSON string representing the array of words
	var words []types.Word
	if err := json.Unmarshal([]byte(text), &words); err != nil {
		log.GetLogger().Error("gemini stt parse word json failed", zap.String("text", text), zap.Error(err))
		return nil, fmt.Errorf("failed to parse gemini JSON response: %v", err)
	}

	// build transcription data
	fullText := ""
	for i, w := range words {
		words[i].Num = i
		fullText += w.Text + " "
	}

	return &types.TranscriptionData{
		Language: language,
		Text:     fullText,
		Words:    words,
	}, nil
}

// Text2Speech TTS interface
func (c *Client) Text2Speech(text string, voice string, outputFile string) error {
	reqBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"role": "user",
				"parts": []map[string]interface{}{
					{
						"text": text,
					},
				},
			},
		},
		"generationConfig": map[string]interface{}{
			"responseModalities": []string{"AUDIO"},
			"speechConfig": map[string]interface{}{
				"voiceConfig": map[string]interface{}{
					"prebuiltVoiceConfig": map[string]interface{}{
						"voiceName": voice,
					},
				},
			},
		},
	}

	reqBytes, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", c.Model, c.ApiKey)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{}
	if c.Proxy != "" {
		proxyURL, err := http.ProxyFromEnvironment(req)
		if err == nil && proxyURL != nil {
			httpClient.Transport = &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			}
		} else if config.Conf.App.ParsedProxy != nil {
			httpClient.Transport = &http.Transport{
				Proxy: http.ProxyURL(config.Conf.App.ParsedProxy),
			}
		}
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		log.GetLogger().Error("gemini tts request failed", zap.Error(err))
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.GetLogger().Error("gemini tts returned non-200", zap.Int("status", resp.StatusCode), zap.String("body", string(body)))
		return fmt.Errorf("gemini tts returned %d: %s", resp.StatusCode, string(body))
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var responseMap map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &responseMap); err != nil {
		log.GetLogger().Error("gemini tts unmarshal failed", zap.Error(err))
		return err
	}

	candidates, ok := responseMap["candidates"].([]interface{})
	if !ok || len(candidates) == 0 {
		return fmt.Errorf("no candidates returned in tts response")
	}

	candidate := candidates[0].(map[string]interface{})
	content, ok := candidate["content"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("no content in candidate")
	}

	parts, ok := content["parts"].([]interface{})
	if !ok || len(parts) == 0 {
		return fmt.Errorf("no parts in content")
	}

	part := parts[0].(map[string]interface{})
	inlineData, ok := part["inlineData"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("no inlineData in part")
	}

	b64Data, ok := inlineData["data"].(string)
	if !ok {
		return fmt.Errorf("no data string in inlineData")
	}

	audioBytes, err := base64.StdEncoding.DecodeString(b64Data)
	if err != nil {
		return fmt.Errorf("failed to decode base64 audio: %v", err)
	}

	file, err := os.Create(outputFile)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Write(audioBytes)
	if err != nil {
		return err
	}

	return nil
}
