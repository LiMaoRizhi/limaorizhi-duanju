package services

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"duanjuhouduan/config"
	"duanjuhouduan/dto"

	"github.com/shopspring/decimal"
)

// ========== 微信支付 V3 API ==========

var (
	wxPayPrivateKey *rsa.PrivateKey
	wxPayKeyParsed  bool
)

// parseWxPayPrivateKey 解析商户私钥（PEM格式，PKCS#1 或 PKCS#8）
func parseWxPayPrivateKey() *rsa.PrivateKey {
	if wxPayKeyParsed {
		return wxPayPrivateKey
	}
	wxPayKeyParsed = true

	keyContent := config.AppConf.WechatMchPrivateKey
	if keyContent == "" {
		log.Println("WARNING: WeChat pay private key not set, wechat pay disabled")
		return nil
	}

	// 如果不是 PEM 格式，尝试作为文件路径读取
	if !strings.Contains(keyContent, "BEGIN") {
		// 尝试从文件读取
		data, err := readFileContent(keyContent)
		if err != nil {
			log.Printf("Failed to read wechat pay private key file: %v", err)
			return nil
		}
		keyContent = string(data)
	}

	block, _ := pem.Decode([]byte(keyContent))
	if block == nil {
		log.Println("Failed to decode wechat pay private key PEM")
		return nil
	}

	// 尝试 PKCS#1（RSA PRIVATE KEY）和 PKCS#8（PRIVATE KEY）
	var err error
	if block.Type == "RSA PRIVATE KEY" {
		wxPayPrivateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
	} else {
		var key interface{}
		key, err = x509.ParsePKCS8PrivateKey(block.Bytes)
		if err == nil {
			var ok bool
			wxPayPrivateKey, ok = key.(*rsa.PrivateKey)
			if !ok {
				err = fmt.Errorf("not RSA private key")
			}
		}
	}

	if err != nil {
		log.Printf("Failed to parse wechat pay private key: %v", err)
		return nil
	}

	return wxPayPrivateKey
}

// readFileContent 读取文件内容
func readFileContent(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// WxPayCreateOrder 创建微信 JSAPI 支付订单
// 返回前端 wx.requestPayment 所需的参数
func WxPayCreateOrder(orderNo, subject, amount, openid string) (*dto.WxPayParams, error) {
	c := config.AppConf
	if c.WechatMchID == "" || c.WechatAppID == "" {
		return nil, NewBusinessError("微信支付配置未设置")
	}

	privateKey := parseWxPayPrivateKey()
	if privateKey == nil {
		return nil, NewBusinessError("微信支付私钥未配置，支付功能不可用")
	}

	// 构建 API 请求体
	reqBody := map[string]interface{}{
		"appid":          c.WechatAppID,
		"mchid":          c.WechatMchID,
		"description":    subject,
		"out_trade_no":   orderNo,
		"notify_url":     c.WechatPayNotifyURL,
		"amount": map[string]interface{}{
			"total":    parseAmountToFen(amount), // 单位：分
			"currency": "CNY",
		},
		"payer": map[string]interface{}{
			"openid": openid,
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	// 调用微信支付 V3 统一下单接口
	respBody, err := wxPayRequest("POST", "/v3/pay/transactions/jsapi", bodyBytes)
	if err != nil {
		return nil, err
	}

	// 解析响应获取 prepay_id
	var resp struct {
		PrepayID string `json:"prepay_id"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("解析支付响应失败: %w", err)
	}

	if resp.PrepayID == "" {
		return nil, NewBusinessError("创建微信支付订单失败: prepay_id 为空")
	}

	// 构建小程序支付参数并签名
	return buildWxPayParams(resp.PrepayID, privateKey)
}

// buildWxPayParams 构建小程序 wx.requestPayment 所需参数并签名
// 签名串格式: AppID\ntimestamp\nnonceStr\npackage\n
func buildWxPayParams(prepayID string, privateKey *rsa.PrivateKey) (*dto.WxPayParams, error) {
	c := config.AppConf
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	nonceStr := genNonceStr()
	packageStr := "prepay_id=" + prepayID

	// 构建签名串
	signStr := fmt.Sprintf("%s\n%s\n%s\n%s\n", c.WechatAppID, timestamp, nonceStr, packageStr)

	// RSA-SHA256 签名
	hashed := sha256.Sum256([]byte(signStr))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return nil, fmt.Errorf("签名失败: %w", err)
	}
	paySign := base64.StdEncoding.EncodeToString(signature)

	return &dto.WxPayParams{
		TimeStamp: timestamp,
		NonceStr:  nonceStr,
		Package:   packageStr,
		SignType:  "RSA",
		PaySign:   paySign,
	}, nil
}

// wxPayRequest 发送微信支付 V3 API 请求
// urlPath: API 路径，如 /v3/pay/transactions/jsapi
func wxPayRequest(method, urlPath string, body []byte) ([]byte, error) {
	c := config.AppConf
	privateKey := parseWxPayPrivateKey()
	if privateKey == nil {
		return nil, NewBusinessError("微信支付私钥未配置")
	}

	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	nonceStr := genNonceStr()

	// 构建签名串: HTTP_METHOD\nURL_PATH\nTIMESTAMP\nNONCE_STR\nBODY\n
	// V3 规范要求始终包含 body 行（GET 请求 body 为空字符串）
	var bodyStr string
	if body != nil {
		bodyStr = string(body)
	}
	signStr := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n", method, urlPath, timestamp, nonceStr, bodyStr)

	hashed := sha256.Sum256([]byte(signStr))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return nil, fmt.Errorf("签名失败: %w", err)
	}

	// 构建 Authorization header
	auth := fmt.Sprintf(`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",signature="%s",timestamp="%s",serial_no="%s"`,
		c.WechatMchID, nonceStr, base64.StdEncoding.EncodeToString(signature), timestamp, c.WechatMchSerialNo)

	fullURL := "https://api.mch.weixin.qq.com" + urlPath
	var req *http.Request
	if body != nil {
		req, err = http.NewRequest(method, fullURL, bytes.NewReader(body))
	} else {
		req, err = http.NewRequest(method, fullURL, nil)
	}
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", auth)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求微信支付接口失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		// 解析错误信息
		var errResp struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		if json.Unmarshal(respBody, &errResp) == nil && errResp.Message != "" {
			return nil, NewBusinessError(fmt.Sprintf("微信支付错误: %s", errResp.Message))
		}
		return nil, fmt.Errorf("微信支付接口返回错误: HTTP %d", resp.StatusCode)
	}

	return respBody, nil
}

// WxPayNotifyData 微信支付回调通知数据
type WxPayNotifyData struct {
	ID           string `json:"id"`
	EventType    string `json:"event_type"`
	Resource struct {
		Algorithm      string `json:"algorithm"`
		Ciphertext     string `json:"ciphertext"`
		AssociatedData string `json:"associated_data"`
		Nonce          string `json:"nonce"`
	} `json:"resource"`
}

// WxPayNotifyResult 解密后的回调通知结果
type WxPayNotifyResult struct {
	OutTradeNo  string `json:"out_trade_no"`
	TradeState  string `json:"trade_state"` // SUCCESS / NOTPAY / CLOSED ...
	TradeType   string `json:"trade_type"`  // JSAPI
	TransactionID string `json:"transaction_id"` // 微信支付订单号
}

// WxPayNotifyHeaders 微信支付回调请求头
// 微信支付 V3 规范要求验证这些头以确保请求来自微信支付服务器
func WxPayVerifyNotify(body []byte, headers WxPayNotifyHeaders) (*WxPayNotifyResult, error) {
	c := config.AppConf
	if c.WechatMchAPIV3Key == "" {
		return nil, NewBusinessError("微信支付 APIv3 密钥未配置")
	}

	// 1. 验证签名：防止伪造回调
	// 微信支付 V3 回调验签串: timestamp\nnonce\nbody\n
	if c.WechatPayPlatformCert == "" {
		log.Println("WARNING: WECHAT_PAY_PLATFORM_CERT not set, skipping signature verification. This is insecure for production!")
	} else if err := verifyWxPaySignature(headers, body); err != nil {
		return nil, fmt.Errorf("回调签名验证失败: %w", err)
	}

	// 2. 解密通知数据
	var notify WxPayNotifyData
	if err := json.Unmarshal(body, &notify); err != nil {
		return nil, fmt.Errorf("解析通知 JSON 失败: %w", err)
	}

	if notify.Resource.Ciphertext == "" {
		return nil, fmt.Errorf("通知数据为空")
	}

	// AES-256-GCM 解密
	plaintext, err := aesGcmDecrypt(
		notify.Resource.Ciphertext,
		notify.Resource.Nonce,
		notify.Resource.AssociatedData,
		c.WechatMchAPIV3Key,
	)
	if err != nil {
		return nil, fmt.Errorf("解密通知数据失败: %w", err)
	}

	var result WxPayNotifyResult
	if err := json.Unmarshal(plaintext, &result); err != nil {
		return nil, fmt.Errorf("解析解密数据失败: %w", err)
	}

	return &result, nil
}

// WxPayNotifyHeaders 微信支付回调请求头
// 微信支付 V3 规范要求验证这些头以确保请求来自微信支付服务器
type WxPayNotifyHeaders struct {
	Timestamp string
	Nonce     string
	Signature string
	Serial    string
}

// verifyWxPaySignature 验证微信支付回调签名
// 验签串: {timestamp}\n{nonce}\n{body}\n
func verifyWxPaySignature(headers WxPayNotifyHeaders, body []byte) error {
	if headers.Timestamp == "" || headers.Nonce == "" || headers.Signature == "" {
		return fmt.Errorf("回调缺少必要的微信支付签名头")
	}

	// 解析平台证书公钥
	pubKey, err := parseWxPayPlatformCert()
	if err != nil {
		return fmt.Errorf("解析平台证书失败: %w", err)
	}
	if pubKey == nil {
		return fmt.Errorf("平台证书未配置")
	}

	// 构建验签串
	signStr := fmt.Sprintf("%s\n%s\n", headers.Timestamp, headers.Nonce)
	signStr += string(body) + "\n"

	// Base64 解码签名
	sigBytes, err := base64.StdEncoding.DecodeString(headers.Signature)
	if err != nil {
		return fmt.Errorf("签名 Base64 解码失败: %w", err)
	}

	// RSA-SHA256 验签
	hashed := sha256.Sum256([]byte(signStr))
	if err := rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, hashed[:], sigBytes); err != nil {
		return fmt.Errorf("签名验证失败: %w", err)
	}

	return nil
}

// parseWxPayPlatformCert 解析微信支付平台证书
var (
	wxPayPlatformCertParsed bool
	wxPayPlatformPubKey     *rsa.PublicKey
)

func parseWxPayPlatformCert() (*rsa.PublicKey, error) {
	if wxPayPlatformCertParsed {
		return wxPayPlatformPubKey, nil
	}
	wxPayPlatformCertParsed = true

	certContent := config.AppConf.WechatPayPlatformCert
	if certContent == "" {
		return nil, fmt.Errorf("平台证书未配置")
	}

	// 如果不是 PEM 格式，尝试作为文件路径读取
	if !strings.Contains(certContent, "BEGIN") {
		data, err := readFileContent(certContent)
		if err != nil {
			return nil, fmt.Errorf("读取平台证书文件失败: %w", err)
		}
		certContent = string(data)
	}

	block, _ := pem.Decode([]byte(certContent))
	if block == nil {
		return nil, fmt.Errorf("平台证书 PEM 解码失败")
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("解析平台证书失败: %w", err)
	}

	var ok bool
	wxPayPlatformPubKey, ok = cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("平台证书公钥不是 RSA 类型")
	}

	return wxPayPlatformPubKey, nil
}

// WxPayQueryOrder 查询微信支付订单状态
// 返回交易状态: SUCCESS / NOTPAY / CLOSED 等
func WxPayQueryOrder(orderNo string) (tradeState, transactionID string, err error) {
	c := config.AppConf
	if c.WechatMchID == "" {
		return "", "", NewBusinessError("微信支付配置未设置")
	}

	urlPath := fmt.Sprintf("/v3/pay/transactions/out-trade-no/%s?mchid=%s", orderNo, c.WechatMchID)
	respBody, err := wxPayRequest("GET", urlPath, nil)
	if err != nil {
		return "", "", err
	}

	var result struct {
		TradeState    string `json:"trade_state"`
		TransactionID string `json:"transaction_id"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", "", fmt.Errorf("解析查询响应失败: %w", err)
	}

	return result.TradeState, result.TransactionID, nil
}

// ========== 工具函数 ==========

// parseAmountToFen 将金额字符串（元）转为分（整数）
// 使用 decimal 运算避免 float64 精度丢失（如 19.99*100=1998.9999... 问题）
func parseAmountToFen(amount string) int {
	amount = strings.TrimSpace(amount)
	d, err := decimal.NewFromString(amount)
	if err != nil {
		log.Printf("parseAmountToFen: invalid amount %q: %v", amount, err)
		return 0
	}
	fen := d.Mul(decimal.NewFromInt(100))
	return int(fen.IntPart())
}

// genNonceStr 生成随机字符串（32位）
func genNonceStr() string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		// 极端情况回退到时间戳，不应发生
		log.Printf("WARNING: rand.Read failed in genNonceStr: %v", err)
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	for i := range b {
		b[i] = charset[b[i]%byte(len(charset))]
	}
	return string(b)
}

// aesGcmDecrypt AES-256-GCM 解密
func aesGcmDecrypt(ciphertext, nonce, associatedData, key string) ([]byte, error) {
	ciphertextBytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, fmt.Errorf("base64解码失败: %w", err)
	}

	keyBytes := []byte(key)
	if len(keyBytes) != 32 {
		return nil, fmt.Errorf("APIv3密钥长度必须为32字节")
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("创建AES cipher失败: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("创建GCM失败: %w", err)
	}

	nonceBytes := []byte(nonce)
	var aad []byte
	if associatedData != "" {
		aad = []byte(associatedData)
	}

	plaintext, err := gcm.Open(nil, nonceBytes, ciphertextBytes, aad)
	if err != nil {
		return nil, fmt.Errorf("GCM解密失败: %w", err)
	}

	return plaintext, nil
}


