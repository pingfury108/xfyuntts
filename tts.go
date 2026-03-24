package xfyuntts

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const (
	VoiceAmanda    = "x4_enuk_amanda_education"
	VoiceGavin     = "x4_enus_gavin_assist"
	VoiceCatherine = "x4_enus_catherine_profnews"
)

type Client struct {
	appID     string
	apiKey    string
	apiSecret string
}

func NewClient(appID, apiKey, apiSecret string) *Client {
	return &Client{
		appID:     appID,
		apiKey:    apiKey,
		apiSecret: apiSecret,
	}
}

// Synthesize connects to iFlytek TTS WebSocket and returns audio data.
// format: "mp3" or "raw" (pcm)
func (c *Client) Synthesize(text, voice, format string) ([]byte, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("empty text")
	}

	wsURL := c.createAuthURL()
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("websocket dial: %w", err)
	}
	defer conn.Close()

	business := ttsBusiness{
		Auf:    "audio/L16;rate=16000",
		Vcn:    voice,
		Tte:    "utf8",
		Speed:  50,
		Volume: 100,
		Pitch:  50,
		Bgs:    0,
		Reg:    "0",
		Rdn:    "0",
	}
	if format == "mp3" {
		business.Aue = "lame"
		business.Sfl = 1
	} else {
		business.Aue = "raw"
	}

	req := ttsRequest{
		Common:   ttsCommon{AppID: c.appID},
		Business: business,
		Data: ttsData{
			Status: 2,
			Text:   base64.StdEncoding.EncodeToString([]byte(text)),
		},
	}
	if err := conn.WriteJSON(req); err != nil {
		return nil, fmt.Errorf("write request: %w", err)
	}

	var audio []byte
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return nil, fmt.Errorf("read message: %w", err)
		}
		var resp ttsResponse
		if err := json.Unmarshal(msg, &resp); err != nil {
			return nil, fmt.Errorf("unmarshal: %w", err)
		}
		if resp.Code != 0 {
			return nil, fmt.Errorf("tts error sid:%s code:%d msg:%s", resp.Sid, resp.Code, resp.Message)
		}
		if resp.Data.Audio != "" {
			chunk, err := base64.StdEncoding.DecodeString(resp.Data.Audio)
			if err != nil {
				return nil, fmt.Errorf("decode audio: %w", err)
			}
			audio = append(audio, chunk...)
		}
		if resp.Data.Status == 2 {
			break
		}
	}
	return audio, nil
}

// createAuthURL builds HMAC-SHA256 signed WebSocket URL for iFlytek TTS.
func (c *Client) createAuthURL() string {
	date := time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05") + " GMT"

	signatureOrigin := fmt.Sprintf("host: tts-api.xfyun.cn\ndate: %s\nGET /v2/tts HTTP/1.1", date)

	mac := hmac.New(sha256.New, []byte(c.apiSecret))
	mac.Write([]byte(signatureOrigin))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	authOrigin := fmt.Sprintf(
		`api_key="%s", algorithm="hmac-sha256", headers="host date request-line", signature="%s"`,
		c.apiKey, signature,
	)
	authorization := base64.StdEncoding.EncodeToString([]byte(authOrigin))

	v := url.Values{}
	v.Set("authorization", authorization)
	v.Set("date", date)
	v.Set("host", "tts-api.xfyun.cn")
	return "wss://tts-api.xfyun.cn/v2/tts?" + v.Encode()
}

type ttsRequest struct {
	Common   ttsCommon   `json:"common"`
	Business ttsBusiness `json:"business"`
	Data     ttsData     `json:"data"`
}

type ttsCommon struct {
	AppID string `json:"app_id"`
}

type ttsBusiness struct {
	Aue    string `json:"aue"`              // 音频编码
	Auf    string `json:"auf"`              // 音频采样率
	Vcn    string `json:"vcn"`              // 发音人
	Tte    string `json:"tte"`              // 文本编码
	Speed  int    `json:"speed,omitempty"`  // 语速 0-100，默认50
	Volume int    `json:"volume,omitempty"` // 音量 0-100，默认50
	Pitch  int    `json:"pitch,omitempty"`  // 音高 0-100，默认50
	Bgs    int    `json:"bgs,omitempty"`    // 背景音 0=无 1=有，默认0
	Reg    string `json:"reg,omitempty"`    // 英文发音方式 0/1/2，默认"0"
	Rdn    string `json:"rdn,omitempty"`    // 数字发音方式 0/1/2/3，默认"0"
	Sfl    int    `json:"sfl,omitempty"`    // 1 = MP3 with rate=16000
}

type ttsData struct {
	Status int    `json:"status"`
	Text   string `json:"text"`
}

type ttsResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Sid     string `json:"sid"`
	Data    struct {
		Audio  string `json:"audio"`
		Status int    `json:"status"`
	} `json:"data"`
}
