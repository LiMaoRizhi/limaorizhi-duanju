package services

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"sync"

	"duanjuhouduan/config"

	"github.com/smartwalle/alipay/v3"
)

var (
	alipayClient *alipay.Client
	alipayOnce   sync.Once
)

// GetAlipayClient 获取支付宝客户端（单例）
// 在首次调用时初始化，使用 config 中的 APPID、私钥、公钥
func GetAlipayClient() *alipay.Client {
	alipayOnce.Do(func() {
		c := config.AppConf
		if c.AlipayAppID == "" || c.AlipayPrivateKey == "" || c.AlipayPublicKey == "" {
			log.Println("WARNING: Alipay config not set, payment features will be disabled")
			return
		}

		client, err := alipay.New(c.AlipayAppID, c.AlipayPrivateKey, !c.AlipayIsProd)
		if err != nil {
			log.Printf("Failed to init alipay client: %v", err)
			return
		}
		if err := client.LoadAliPayPublicKey(c.AlipayPublicKey); err != nil {
			log.Printf("Failed to load alipay public key: %v", err)
			return
		}
		alipayClient = client
		log.Println("Alipay client initialized successfully")
	})
	return alipayClient
}

// AlipayTradeCreate 创建支付宝 App 支付交易
// 返回 App 端 Alipay SDK 所需的 orderInfo 字符串
func AlipayTradeCreate(orderNo, subject, amount string) (string, error) {
	client := GetAlipayClient()
	if client == nil {
		return "", NewBusinessError("支付功能暂未开放，请联系管理员")
	}

	c := config.AppConf
	var p = alipay.TradeAppPay{
		Trade: alipay.Trade{
			NotifyURL:   c.AlipayNotifyURL,
			Subject:     subject,
			OutTradeNo:  orderNo,
			TotalAmount: amount,
			ProductCode: "QUICK_MSECURITY_PAY",
		},
	}

	result, err := client.TradeAppPay(p)
	if err != nil {
		return "", fmt.Errorf("创建支付宝交易失败: %w", err)
	}

	return result, nil
}

// AlipayVerifyNotify 验证支付宝异步通知签名
// values: 从支付宝 POST 表单中解析出的 url.Values
func AlipayVerifyNotify(values url.Values) error {
	client := GetAlipayClient()
	if client == nil {
		return NewBusinessError("支付功能暂未开放")
	}

	if err := client.VerifySign(context.Background(), values); err != nil {
		return fmt.Errorf("验签失败: %w", err)
	}
	return nil
}

// AlipayTradeQuery 查询支付宝交易状态
// 返回交易状态: WAIT_BUYER(待支付) / TRADE_SUCCESS(已支付) / TRADE_CLOSED(已关闭)
func AlipayTradeQuery(orderNo string) (string, string, error) {
	client := GetAlipayClient()
	if client == nil {
		return "", "", NewBusinessError("支付功能暂未开放")
	}

	var q = alipay.TradeQuery{
		OutTradeNo: orderNo,
	}

	rsp, err := client.TradeQuery(context.Background(), q)
	if err != nil {
		return "", "", fmt.Errorf("查询交易失败: %w", err)
	}

	if !rsp.IsSuccess() {
		return "", "", fmt.Errorf("查询交易失败: %s", rsp.SubMsg)
	}

	return string(rsp.TradeStatus), rsp.TradeNo, nil
}
