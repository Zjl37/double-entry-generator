package utsz

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/deb-sig/double-entry-generator/v2/pkg/ir"
)

type Utsz struct{}

type Time struct {
	time.Time
}

func (t *Time) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "null" {
		t.Time = time.Time{}
		return nil
	}

	const format = "2006-01-02T15:04:05.000-0700"
	parsed, err := time.Parse(format, s)
	if err != nil {
		return err
	}

	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return err
	}

	t.Time = parsed.In(location)
	return nil
}

type Order struct {
	IsRefund        any     `json:"isRefund"`
	FromAccount     string  `json:"fromAccount"`
	AccType         string  `json:"accType"`
	FromJnNumber    int     `json:"fromJnNumber"`
	ToAccount       int     `json:"toAccount"`
	PosCode         int     `json:"posCode"`
	OperCode        string  `json:"operCode"`
	Jndatetime      Time    `json:"jndatetime"`
	Effectdate      Time    `json:"effectdate"`
	EffectdateStr   string  `json:"effectdateStr"`
	CardBalance     int     `json:"cardBalance"`
	Ebagamt         int     `json:"ebagamt"`
	Usedcardnum     int     `json:"usedcardnum"`
	Tranamt         int     `json:"tranamt"`
	EnsureAmt       int     `json:"ensureAmt"`
	FeeAmt          int     `json:"feeAmt"`
	ConsumeType     string  `json:"consumeType"`
	ConsumeTypeName *string `json:"consumeTypeName"`
	Resume          string  `json:"resume"`
	Bankacc         string  `json:"bankacc"`
	TurnoverType    string  `json:"turnoverType"`
	Icon            string  `json:"icon"`
	TranCode        string  `json:"tranCode"`
	TypeFrom        string  `json:"typeFrom"`
	OrderId         string  `json:"orderId"`
	TypeId          string  `json:"typeId"`
	JndatetimeStr   string  `json:"jndatetimeStr"`
	PayName         string  `json:"payName"`
	PayIcon         string  `json:"payIcon"`
	Remark          string  `json:"remark"`
	UserName        string  `json:"userName"`
	LabelName       string  `json:"labelName"`
	LabelId         string  `json:"labelId"`
	LabelRemark     string  `json:"labelRemark"`
	LocationName    string  `json:"locationName"`
	DineSeq         int     `json:"dineSeq"`
	ThirdOrderId    *string `json:"thirdOrderId"`
	Sno             string  `json:"sno"`
	MsCard          string  `json:"msCard"`
	ToMerchant      string  `json:"toMerchant"`
}

type TurnoverBill struct {
	Code    int  `json:"code"`
	Success bool `json:"success"`
	Data    struct {
		Records     []Order `json:"records"`
		Total       int     `json:"total"`
		Size        int     `json:"size"`
		Current     int     `json:"current"`
		Orders      []any   `json:"orders"`
		SearchCount bool    `json:"searchCount"`
		Pages       int     `json:"pages"`
	} `json:"data"`
	Msg string `json:"msg"`
}

func New() *Utsz {
	return &Utsz{}
}

func (u *Utsz) Translate(filename string) (*ir.IR, error) {
	log.SetPrefix("[Provider-UTSZ] ")
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("cannot open file. %w", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	var bill TurnoverBill
	if err := decoder.Decode(&bill); err != nil {
		return nil, fmt.Errorf("error decoding bill. %w", err)
	}

	if err := bill.SanityCheck(); err != nil {
		return nil, fmt.Errorf("problematic turnover bill: %w", err)
	}

	res := ir.New()
	for _, order := range bill.Data.Records {
		res.Orders = append(res.Orders, u.convertToIR(&order))
	}
	return res, nil
}

func (b *TurnoverBill) SanityCheck() error {
	if !b.Success {
		return fmt.Errorf("bill is not success.")
	}
	if b.Data.Current == 1 && b.Data.Pages > 1 {
		return fmt.Errorf("bill is incomplete. Please try inceasing page size.")
	}
	return nil
}

func (u *Utsz) convertToIR(o *Order) ir.Order {
	return ir.Order{
		OrderType:       ir.OrderTypeNormal,
		Peer:            o.ToMerchant,
		Item:            o.Resume,
		MerchantOrderID: o.ThirdOrderId,
		OrderID:         &o.OrderId,
		Money:           float64(o.Tranamt) / 100.0,
		Note:            o.Remark,
		PayTime:         o.Jndatetime.Time,
		Type:            u.convertToIRType(o.TypeFrom),
		TypeOriginal:    o.TurnoverType,
		Method:          o.PayName,
		Metadata:        u.getMetadata(o),
	}
}

func (u *Utsz) convertToIRType(s string) ir.Type {
	if s == "1" {
		return ir.TypeRecv // 充值
	}
	if s == "2" {
		return ir.TypeSend // 消费、二维码支付
	}
	return ir.TypeUnknown
}

func (u *Utsz) getMetadata(o *Order) map[string]string {
	// meticulous checks for understanding future edge cases
	if o.IsRefund != nil {
		log.Printf("[!] \"isRefund\" is not null for order %v\n", o.OrderId)
	}
	if o.OperCode != "" {
		log.Printf("[!] \"operCode\" is not empty for order %v\n", o.OrderId)
	}
	if o.Ebagamt != 0 {
		log.Printf("[!] \"ebagamt\" is not zero for order %v\n", o.OrderId)
	}
	if o.Usedcardnum != -1 {
		log.Printf("[!] \"usedcardnum\" is not -1 for order %v\n", o.OrderId)
	}
	if o.EnsureAmt != 0 {
		log.Printf("[!] \"ensureAmt\" is not zero for order %v\n", o.OrderId)
	}
	if o.FeeAmt != 0 {
		log.Printf("[!] \"feeAmt\" is not zero for order %v\n", o.OrderId)
	}
	if o.Bankacc != "" {
		log.Printf("[!] \"bankacc\" is not empty for order %v\n", o.OrderId)
	}
	if o.LabelName != "" || o.LabelId != "" || o.LabelRemark != "" {
		log.Printf("[!] \"labelName\", \"labelId\" or \"labelRemark\" is not empty for order %v\n", o.OrderId)
	}
	if o.MsCard != "" {
		log.Printf("[!] \"msCard\" is not empty for order %v\n", o.OrderId)
	}

	// getting metadata
	var thirdOrderId, posCode string
	if o.ThirdOrderId != nil {
		thirdOrderId = *o.ThirdOrderId
	}

	consumeType := o.ConsumeType
	if o.ConsumeTypeName != nil {
		consumeType += " " + *o.ConsumeTypeName
	}

	if o.PosCode != 0 {
		posCode = fmt.Sprint(o.PosCode)
	}

	return map[string]string{
		"source":       fmt.Sprintf("深圳大学城校园卡(%v)", o.FromAccount),
		"jndatetime":   o.JndatetimeStr, // 交易时间
		"effectdate":   o.EffectdateStr, // 入账时间
		"orderId":      o.OrderId,
		"thirdOrderId": thirdOrderId,
		"type":         o.TypeId + " " + o.TurnoverType + " " + consumeType,
		"method":       o.PayName,
		"posCode":      posCode,
		"dineSeq":      fmt.Sprint(o.DineSeq),
		"locationName": o.LocationName,
		"consumeType":  o.ConsumeType,
	}
}
