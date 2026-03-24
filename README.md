# xfyuntts

讯飞 TTS（文字转语音）Go SDK。

## 安装

```bash
go get github.com/pingfury108/xfyuntts
```

## 使用

```go
package main

import (
	"fmt"
	"os"

	"github.com/pingfury108/xfyuntts"
)

func main() {
	client := xfyuntts.NewClient(
		"your_app_id",
		"your_api_key",
		"your_api_secret",
	)

	audio, err := client.Synthesize(
		"Hello, world!",
		xfyuntts.VoiceAmanda,
		"mp3",
	)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	os.WriteFile("output.mp3", audio, 0644)
}
```

## 发音人

| 常量 | 发音人 | 说明 |
|------|--------|------|
| `VoiceAmanda` | x4_enuk_amanda_education | 英音 |
| `VoiceGavin` | x4_enus_gavin_assist | 美音 |
| `VoiceCatherine` | x4_enus_catherine_profnews | 例句 |

## API

### NewClient

创建客户端实例。

```go
func NewClient(appID, apiKey, apiSecret string) *Client
```

### Synthesize

合成语音。

```go
func (c *Client) Synthesize(text, voice, format string) ([]byte, error)
```

参数：
- `text`: 要转换的文本
- `voice`: 发音人常量
- `format`: 格式，`"mp3"` 或 `"raw"`

返回：
- `[]byte`: 音频数据
- `error`: 错误信息

## License

MIT
