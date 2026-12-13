package remote

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "gateway/ledger/v1"
	"ledger/domain"
	"ledger/service"
)

type Client struct{ rpc pb.LedgerServiceClient }

func New(conn grpc.ClientConnInterface) *Client { return &Client{pb.NewLedgerServiceClient(conn)} }
func wire(t domain.Transaction) *pb.Transaction {
	return &pb.Transaction{Id: int64(t.ID), Amount: int64(t.Amount), Category: t.Category, Description: t.Description, Date: t.Date.Format(time.DateOnly)}
}

func transaction(t *pb.Transaction) domain.Transaction {
	d, _ := time.Parse(time.DateOnly, t.GetDate())
	return domain.Transaction{ID: int(t.GetId()), Amount: int(t.GetAmount()), Category: t.GetCategory(), Description: t.GetDescription(), Date: d}
}

func (c *Client) CreateTransaction(ctx context.Context, t domain.Transaction) (domain.Transaction, error) {
	v, e := c.rpc.AddTransaction(ctx, &pb.CreateTransactionRequest{Transaction: wire(t)})
	return transaction(v), e
}

func (c *Client) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	v, e := c.rpc.ListTransactions(ctx, &emptypb.Empty{})
	r := make([]domain.Transaction, 0)
	for _, t := range v.GetTransactions() {
		r = append(r, transaction(t))
	}
	return r, e
}

func (c *Client) SetBudget(ctx context.Context, b domain.Budget) error {
	_, e := c.rpc.SetBudget(ctx, &pb.CreateBudgetRequest{Budget: &pb.Budget{Category: b.Category, Limit: int64(b.Limit)}})
	return e
}

func (c *Client) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	v, e := c.rpc.ListBudgets(ctx, &emptypb.Empty{})
	r := make([]domain.Budget, 0)
	for _, b := range v.GetBudgets() {
		r = append(r, domain.Budget{Category: b.Category, Limit: int(b.Limit)})
	}
	return r, e
}

func (c *Client) GetReportSummary(ctx context.Context, f, t string) (domain.ReportSummary, error) {
	v, e := c.rpc.GetReportSummary(ctx, &pb.ReportSummaryRequest{From: f, To: t})
	r := domain.ReportSummary{From: v.GetFrom(), To: v.GetTo(), Total: v.GetTotal(), Categories: make([]domain.CategoryTotal, 0)}
	for _, c := range v.GetCategories() {
		r.Categories = append(r.Categories, domain.CategoryTotal{Category: c.Category, Amount: c.Amount, BudgetPercent: c.BudgetPercent})
	}
	return r, e
}

func (c *Client) ImportTransactions(ctx context.Context, ts []domain.Transaction, n int) (service.ImportSummary, error) {
	q := &pb.ImportRequest{Workers: int32(n)}
	for _, t := range ts {
		q.Transactions = append(q.Transactions, wire(t))
	}
	v, e := c.rpc.ImportTransactions(ctx, q)
	r := service.ImportSummary{Accepted: v.GetAccepted(), Rejected: v.GetRejected(), Errors: make([]service.ImportError, 0)}
	for _, v := range v.GetErrors() {
		r.Errors = append(r.Errors, service.ImportError{Index: int(v.Index), Error: v.Error})
	}
	return r, e
}
