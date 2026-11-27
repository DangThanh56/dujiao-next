package vietqradapter

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/dujiao-next/internal/constants"
	paymentcontract "github.com/dujiao-next/internal/modules/payment/contract"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

// vietqrAdapter generates dynamic VietQR image URLs for Vietnamese bank transfers.
type vietqrAdapter struct{}

// NewVietQRAdapter instantiates the VietQR adapter.
func NewVietQRAdapter() paymentcontract.GatewayProvider { return &vietqrAdapter{} }

var _ paymentcontract.GatewayProvider = (*vietqrAdapter)(nil)

func (a *vietqrAdapter) Type() string {
	return constants.PaymentProviderVietQR + ":"
}

func resolveConfig(raw jsonmap.JSON) (bankID, accountNo, accountName, prefix string) {
	bankID = strings.TrimSpace(stringField(raw, "bank_id"))
	if bankID == "" {
		bankID = "BIDV"
	}
	accountNo = strings.TrimSpace(stringField(raw, "account_no"))
	if accountNo == "" {
		accountNo = "2141638767"
	}
	accountName = strings.TrimSpace(stringField(raw, "account_name"))
	if accountName == "" {
		accountName = "TRUONG DANG THANH"
	}
	prefix = strings.TrimSpace(stringField(raw, "transfer_prefix"))
	if prefix == "" {
		prefix = "TAPHOAAI"
	}
	return
}

func (a *vietqrAdapter) ValidateConfig(_ jsonmap.JSON, _ string) error {
	return nil
}

func (a *vietqrAdapter) CreatePayment(_ context.Context, raw jsonmap.JSON, input paymentcontract.GatewayCreateInput) (*paymentcontract.GatewayCreateResult, error) {
	bankID, accountNo, accountName, prefix := resolveConfig(raw)

	transferContent := strings.TrimSpace(prefix + " " + input.OrderNo)
	amountStr := input.Amount.Decimal.Round(0).String()

	qrURL := fmt.Sprintf(
		"https://img.vietqr.io/image/%s-%s-compact2.png?amount=%s&addInfo=%s&accountName=%s",
		url.PathEscape(bankID),
		url.PathEscape(accountNo),
		url.QueryEscape(amountStr),
		url.QueryEscape(transferContent),
		url.QueryEscape(accountName),
	)

	return &paymentcontract.GatewayCreateResult{
		ProviderRef:  input.OrderNo,
		QRCodeURL:    qrURL,
		AmountSent:   amountStr,
		CurrencySent: "VND",
		Payload: jsonmap.JSON{
			"bank_id":          bankID,
			"account_no":       accountNo,
			"account_name":     accountName,
			"transfer_content": transferContent,
		},
	}, nil
}

func stringField(m jsonmap.JSON, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return fmt.Sprint(v)
	}
	return s
}
