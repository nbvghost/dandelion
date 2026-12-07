package model

import (
	"github.com/nbvghost/dandelion/entity/sqltype"
	"github.com/shopspring/decimal"

	"strings"
	"time"

	"github.com/nbvghost/dandelion/library/dao"
)

type OrdersGoodsStatus string

const (
	OrdersGoodsStatusOGNone           OrdersGoodsStatus = ""                 // none
	OrdersGoodsStatusOGAskRefund      OrdersGoodsStatus = "OGAskRefund"      // OGAskRefund=申请，申请退货退款
	OrdersGoodsStatusOGRefundNo       OrdersGoodsStatus = "OGRefundNo"       // OGRefundOK=拒绝子商品，确认退货款
	OrdersGoodsStatusOGRefundOk       OrdersGoodsStatus = "OGRefundOk"       // OGRefundOK=允许子商品，确认退货款
	OrdersGoodsStatusOGRefundInfo     OrdersGoodsStatus = "OGRefundInfo"     // OGRefundInfo=用户填写信息，允许子商品，确认退货款
	OrdersGoodsStatusOGRefundComplete OrdersGoodsStatus = "OGRefundComplete" // OGRefund=完成子商品，用户邮寄商品，商家待收货
	//重新定义
	OrdersGoodsStatusPending    OrdersGoodsStatus = "PENDING"    //
	OrdersGoodsStatusProduction OrdersGoodsStatus = "PRODUCTION" //
	OrdersGoodsStatusComplete   OrdersGoodsStatus = "COMPLETE"   //
)

type RefundStatus string

const (
	RefundStatusRefund         RefundStatus = "Refund"         // 申请退款退货，等待客服确认
	RefundStatusRefundAgree    RefundStatus = "RefundAgree"    // 同意退货
	RefundStatusRefundReject   RefundStatus = "RefundReject"   // 拒绝退货
	RefundStatusRefundShip     RefundStatus = "RefundShip"     // 退货货品邮寄中
	RefundStatusRefundComplete RefundStatus = "RefundComplete" // 收到退货货品，客服放款
	RefundStatusRefundPay      RefundStatus = "RefundPay"      // 买家已经收到退款
)

type OrdersGoodsRefund struct {
	dao.Entity
	OID           dao.PrimaryKey `gorm:"column:OID"`
	OrdersID      dao.PrimaryKey `gorm:"column:OrdersID"`
	OrdersGoodsID dao.PrimaryKey `gorm:"column:OrdersGoodsID"`
	Status        RefundStatus   `gorm:"column:Status"`
	ShipInfo      OrdersShipping `gorm:"column:ShipInfo;serializer:json;type:json"`
	HasGoods      bool           `gorm:"column:HasGoods"`
	Reason        string         `gorm:"column:Reason"` //原因
	ApplyAt       time.Time      `gorm:"column:ApplyAt"`
}

func (OrdersGoodsRefund) TableName() string {
	return "OrdersGoodsRefund"
}

var OrdersGoodsStatusFlow = []OrdersGoodsStatus{OrdersGoodsStatusPending, OrdersGoodsStatusProduction, OrdersGoodsStatusComplete}

type OrdersGoods struct {
	dao.Entity
	OID                dao.PrimaryKey                  `gorm:"column:OID"`
	OrdersGoodsNo      string                          `gorm:"column:OrdersGoodsNo;unique"` //
	Status             OrdersGoodsStatus               `gorm:"column:Status"`               //OGAskRefund，OGRefundNo，OGRefundOk，OGRefundInfo，OGRefundComplete
	RefundID           dao.PrimaryKey                  `gorm:"column:RefundID"`             //RefundInfo json 退款退货信息
	OrdersID           dao.PrimaryKey                  `gorm:"column:OrdersID;index"`       //
	GoodsID            dao.PrimaryKey                  `gorm:"column:GoodsID"`
	SpecificationID    dao.PrimaryKey                  `gorm:"column:SpecificationID"`
	Goods              Goods                           `gorm:"column:Goods;serializer:json;type:json"`         //josn,快照使用
	Specification      Specification                   `gorm:"column:Specification;serializer:json;type:json"` //json,快照使用
	GoodsSkus          Array[GoodsSku]                 `gorm:"column:GoodsSkus;type:json"`                     //json,只是对Specification进行分组选择使用的
	Discounts          sqltype.Array[sqltype.Discount] `gorm:"column:Discounts;type:json"`
	Quantity           uint                            `gorm:"column:Quantity"`                            //数量
	CostPrice          decimal.Decimal                 `gorm:"column:CostPrice;type:numeric(24,6)"`        //单价-原价
	CostPriceTaxRate   decimal.Decimal                 `gorm:"column:CostPriceTaxRate;type:numeric(24,6)"` //成本价,含多少的税率，百分比，13%
	SellPrice          decimal.Decimal                 `gorm:"column:SellPrice;type:numeric(24,6)"`        //单价-销售价
	Currency           Currency                        `gorm:"column:Currency"`                            //销售价-货币
	TotalBrokerage     decimal.Decimal                 `gorm:"column:TotalBrokerage;type:numeric(24,6)"`   //总佣金
	Remark             string                          `gorm:"column:Remark"`                              //备注信息，可填写说明、报错详情
	RemarkColor        string                          `gorm:"column:RemarkColor"`                         //E53935
	Image              string                          `gorm:"column:Image"`                               //Deprecated:当前规格的图片，如果规格没有图片，使用产品主图的第一张
	TotalCostPrice     decimal.Decimal                 `gorm:"column:TotalCostPrice;type:numeric(24,6)"`   //总价-原价
	TotalSellPrice     decimal.Decimal                 `gorm:"column:TotalSellPrice;type:numeric(24,6)"`   //总价-销售价
	CustomsDeclaration bool                            `gorm:"column:CustomsDeclaration"`                  //报关
	//TotalNetWeight  uint                            `gorm:"column:TotalNetWeight"` //总的净重,包含所有的数量,在收到货盘点得出
	//Pictures        sqltype.Array[sqltype.Image]    `gorm:"column:Pictures;type:JSON"` //规格的多张图片,当前规格的图片，如果规格没有图片，使用产品主图的第一张
	//SpecificationID uint `gorm:"column:SpecificationID"`             //
	//CollageNo     string `gorm:"column:CollageNo"` //拼团码，每个订单都是唯一
	//TimeSellID     uint `gorm:"column:TimeSellID"`             //限时抢购ID
	//TimeSell       string `gorm:"column:TimeSell;type:text"` //json
	//GoodsID         uint `gorm:"column:GoodsID"`                     //
}

func (m *OrdersGoods) GetTotalNetWeight() decimal.Decimal {
	return m.Specification.Weight.Mul(decimal.NewFromUint64(uint64(m.Quantity)))
}

/*
	func (m OrdersGoods) GetGoods() *Goods {
		var goods Goods
		_ = json.Unmarshal([]byte(m.Goods), &goods)
		return &goods
	}

	func (m OrdersGoods) GetSpecification() *Specification {
		var specification Specification
		_ = json.Unmarshal([]byte(m.Specification), &specification)
		return &specification
	}
*/
func (m *OrdersGoods) AddError(err string) {
	if strings.EqualFold(m.Remark, "") {
		m.Remark = err
	} else {
		m.Remark = m.Remark + "|" + err
	}
}
func (OrdersGoods) TableName() string {
	return "OrdersGoods"
}
