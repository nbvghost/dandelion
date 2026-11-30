package goods

import (
	"errors"

	"github.com/nbvghost/dandelion/constrain"
	"github.com/nbvghost/dandelion/entity"
	"github.com/nbvghost/dandelion/entity/model"
	"github.com/nbvghost/dandelion/library/dao"
	"github.com/nbvghost/dandelion/library/db"
	"github.com/nbvghost/dandelion/library/result"
)

type OrdersGoodsRemark struct {
	SessionMappingData *entity.SessionMappingData `mapping:""`
	Post               struct {
		ID          dao.PrimaryKey
		Remark      string
		RemarkColor string
	} `method:"post"`
	Del struct {
		ID dao.PrimaryKey `form:"ID"`
	} `method:"Delete"`
}

func (m *OrdersGoodsRemark) Handle(ctx constrain.IContext) (constrain.IResult, error) {
	//TODO implement me
	panic("implement me")
}

func (m *OrdersGoodsRemark) HandlePost(ctx constrain.IContext) (constrain.IResult, error) {
	var order model.OrdersGoods
	db.GetDB(ctx).Model(&model.OrdersGoods{}).Where(`"OID"=? and "ID"=?`, m.SessionMappingData.OID, m.Post.ID).Find(&order)
	if order.IsZero() {
		return nil, errors.New("找不到数据")
	}
	err := dao.UpdateByPrimaryKey(db.GetDB(ctx), &model.OrdersGoods{}, m.Post.ID, map[string]any{"Remark": m.Post.Remark, "RemarkColor": m.Post.RemarkColor})
	if err != nil {
		return nil, err
	}
	return result.NewSuccess("添加成功"), nil
}
func (m *OrdersGoodsRemark) HandleDelete(ctx constrain.IContext) (constrain.IResult, error) {
	var order model.OrdersGoods
	db.GetDB(ctx).Model(&model.OrdersGoods{}).Where(`"OID"=? and "ID"=?`, m.SessionMappingData.OID, m.Del.ID).Find(&order)
	if order.IsZero() {
		return nil, errors.New("找不到数据")
	}
	err := dao.UpdateByPrimaryKey(db.GetDB(ctx), &model.OrdersGoods{}, m.Post.ID, map[string]any{"Remark": "", "RemarkColor": ""})
	if err != nil {
		return nil, err
	}
	return result.NewSuccess("清空成功"), nil
}
