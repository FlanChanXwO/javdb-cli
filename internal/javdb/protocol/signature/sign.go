// Package signature 实现 JavDB App API 的 X-JD v2 请求签名。
//
// 待签串以单个换行连接 8 行，末尾没有换行：
//
//	JD2
//	{METHOD}
//	{path}
//	{urlencoded query}
//	{sha256hex(body)}
//	{ts}
//	{nonce}
//	{设备 device_id 或登记设备时的应用标识}
package signature

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

const (
	// Version 是待签串首行的协议版本。
	Version = "JD2"
	// AppKeyID 是登记新设备时 x-jd-key 头使用的公开应用标识。
	AppKeyID = "zgderkluz0"
	// AppKey 是登记新设备请求的签名密钥。
	AppKey = "e1184d85e8e82e466ecc6d6932462eeae0ef6856f15288222234d107b1f812b6"

	// HeaderDevice 携带已登记设备的 device_id。
	HeaderDevice = "x-jd-device"
	// HeaderKey 携带登记设备请求使用的应用标识。
	HeaderKey = "x-jd-key"
	// HeaderNonce 携带每次请求重新生成的随机串。
	HeaderNonce = "x-jd-nonce"
	// HeaderSign 携带 HMAC-SHA256 十六进制签名。
	HeaderSign = "x-jd-sign"
	// HeaderTimestamp 携带秒级 Unix 时间戳。
	HeaderTimestamp = "x-jd-ts"

	// nonceBytes 是随机 nonce 的原始字节数。
	nonceBytes = 16
)

// Sign 返回一次请求的 x-jd-sign 值。
// id 与 secret 是设备的 device_id/device_secret，登记设备时传入 AppKeyID 与 AppKey；
// query 是不带前导 ? 的 urlencoded 内容，body 是实际发送的请求体字节；ts 非正时使用当前秒。
func Sign(id, secret, method, path, query string, body []byte, ts int64, nonce string) string {
	if ts <= 0 {
		ts = time.Now().Unix()
	}
	sum := sha256.Sum256(body)
	message := strings.Join([]string{
		Version,
		method,
		path,
		query,
		hex.EncodeToString(sum[:]),
		strconv.FormatInt(ts, 10),
		nonce,
		id,
	}, "\n")
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}

// Nonce 返回 32 位小写十六进制随机串。
func Nonce() (string, error) {
	raw := make([]byte, nonceBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}
