package service

import (
    "context"
    "stock_service/dao/mysql"
)

type StockService interface {
    GetStock(ctx context.Context, id int) (*mysql.Stock, error)
    UpdateStock(ctx context.Context, stock *mysql.Stock) error
}

type stockServiceImpl struct {
    dao mysql.StockDao
}

func NewStockService(dao mysql.StockDao) StockService {
    return &stockServiceImpl{dao: dao}
}

func (s *stockServiceImpl) GetStock(ctx context.Context, id int) (*mysql.Stock, error) {
    return s.dao.GetStock(ctx, id)
}

func (s *stockServiceImpl) UpdateStock(ctx context.Context, stock *mysql.Stock) error {
    return s.dao.UpdateStock(ctx, stock)
}