package stock

import (
	"context"
	"stock_service/dao/mysql"
	"stock_service/proto"
)

// biz层业务代码
// biz -> dao

func GetStockByGoodsId(ctx context.Context, goodsId int64) (*proto.GoodsStockInfo, error) {
	// 先查MySQL数据库
	data, err := mysql.GetStockByGoodsId(ctx, goodsId)
	if err != nil {
		return nil, err
	}
	// 拼装数据
	return &proto.GoodsStockInfo{GoodsId: goodsId, Num: data.Num}, nil
}

// ReduceStockByGoodsId 根据商品id扣减库存
func ReduceStockByGoodsId(ctx context.Context, goodsId, num int64, orderId int64) error {
	// 执行数据库操作
	_, err := mysql.ReduceStock(ctx, goodsId, num, orderId)
	return err
}

// RollbackStock 回滚库存
func RollbackStock(ctx context.Context, data []*proto.GoodsStockInfo) error {
	return mysql.RollbackStock(ctx, data)
}
