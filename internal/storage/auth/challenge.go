package auth

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	challengeIDBytes       = 16
	challengeStateFilename = "challenge.json"
	challengeImageFilename = "captcha.gif"
	challengeDirectoryMode = 0o700
	challengeFileMode      = 0o600
)

// LoginChallenge 保存跨调用所需的验证码、线路和设备上下文，账号密码与 token 由账号文件持有。
type LoginChallenge struct {
	Host       string    `json:"host"`
	Proxy      string    `json:"proxy,omitempty"`
	DeviceUUID string    `json:"device_uuid"`
	Lang       string    `json:"lang"`
	CaptchaKey string    `json:"captcha_key"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// SaveLoginChallenge 创建独立私有目录，保存挑战与图片，失败时清理本次目录。
func SaveLoginChallenge(root string, challenge LoginChallenge, image []byte) (id, imagePath string, err error) {
	// 1. 随机分配独立私有目录，发布失败时只清理本次挑战。
	if err = os.MkdirAll(root, challengeDirectoryMode); err != nil {
		return "", "", err
	}
	var random [challengeIDBytes]byte
	if _, err = rand.Read(random[:]); err != nil {
		return "", "", err
	}
	id = hex.EncodeToString(random[:])
	dir := filepath.Join(root, id)
	if err = os.Mkdir(dir, challengeDirectoryMode); err != nil {
		return "", "", err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(dir))
		}
	}()

	// 2. 保存恢复登录所需的上下文与图片，向调用方返回本地引用。
	data, err := json.Marshal(challenge)
	if err != nil {
		return "", "", err
	}
	if err = os.WriteFile(filepath.Join(dir, challengeStateFilename), data, challengeFileMode); err != nil {
		return "", "", err
	}
	imagePath = filepath.Join(dir, challengeImageFilename)
	if err = os.WriteFile(imagePath, image, challengeFileMode); err != nil {
		return "", "", err
	}
	return id, imagePath, nil
}

// LoadLoginChallenge 按外部挑战 ID 读取私有状态，ID 必须为生成的十六进制形式。
func LoadLoginChallenge(root, id string) (LoginChallenge, error) {
	dir, err := loginChallengePath(root, id)
	if err != nil {
		return LoginChallenge{}, err
	}
	data, err := os.ReadFile(filepath.Join(dir, challengeStateFilename))
	if err != nil {
		return LoginChallenge{}, err
	}
	var challenge LoginChallenge
	if err := json.Unmarshal(data, &challenge); err != nil {
		return LoginChallenge{}, err
	}
	return challenge, nil
}

// RemoveLoginChallenge 删除指定已完成或过期挑战的状态与图片。
func RemoveLoginChallenge(root, id string) error {
	dir, err := loginChallengePath(root, id)
	if err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

// loginChallengePath 校验外部 ID，并返回 root 内对应的挑战目录。
func loginChallengePath(root, id string) (string, error) {
	// ID 来自 CLI 输入，解码生成格式后再拼接路径，避免越过私有目录。
	if len(id) != challengeIDBytes*2 {
		return "", fmt.Errorf("invalid login challenge ID")
	}
	if _, err := hex.DecodeString(id); err != nil {
		return "", fmt.Errorf("invalid login challenge ID: %w", err)
	}
	return filepath.Join(root, id), nil
}
