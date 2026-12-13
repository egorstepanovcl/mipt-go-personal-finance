package rpc

import (
	"context"
	"errors"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"ledger"
	pb "ledger/ledger/v1"
	"ledger/service"
)

type Server struct {
	pb.UnimplementedLedgerServiceServer
	Service ledger.Service
}

func rpcError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return status.FromContextError(err).Err()
	}
	var validation *service.ValidationError
	if errors.As(err, &validation) || errors.Is(err, ledger.ErrReportPeriod) || errors.Is(err, service.ErrWorkers) {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	if errors.Is(err, ledger.ErrBudgetExceeded) {
		return status.Error(codes.FailedPrecondition, "budget exceeded")
	}
	return status.Error(codes.Internal, "internal server error")
}

func transaction(t *pb.Transaction) ledger.Transaction {
	date, _ := time.Parse(time.DateOnly, t.GetDate())
	return ledger.Transaction{ID: int(t.GetId()), Amount: int(t.GetAmount()), Category: t.GetCategory(), Description: t.GetDescription(), Date: date}
}

func wire(t ledger.Transaction) *pb.Transaction {
	return &pb.Transaction{Id: int64(t.ID), Amount: int64(t.Amount), Category: t.Category, Description: t.Description, Date: t.Date.Format(time.DateOnly)}
}

func (s *Server) AddTransaction(ctx context.Context, r *pb.CreateTransactionRequest) (*pb.Transaction, error) {
	t, e := s.Service.CreateTransaction(ctx, transaction(r.GetTransaction()))
	return wire(t), rpcError(e)
}

func (s *Server) ListTransactions(ctx context.Context, _ *emptypb.Empty) (*pb.ListTransactionsResponse, error) {
	ts, e := s.Service.ListTransactions(ctx)
	r := &pb.ListTransactionsResponse{}
	for _, t := range ts {
		r.Transactions = append(r.Transactions, wire(t))
	}
	return r, rpcError(e)
}

func (s *Server) SetBudget(ctx context.Context, r *pb.CreateBudgetRequest) (*pb.Budget, error) {
	b := r.GetBudget()
	e := s.Service.SetBudget(ctx, ledger.Budget{Category: b.GetCategory(), Limit: int(b.GetLimit())})
	return b, rpcError(e)
}

func (s *Server) ListBudgets(ctx context.Context, _ *emptypb.Empty) (*pb.ListBudgetsResponse, error) {
	bs, e := s.Service.ListBudgets(ctx)
	r := &pb.ListBudgetsResponse{}
	for _, b := range bs {
		r.Budgets = append(r.Budgets, &pb.Budget{Category: b.Category, Limit: int64(b.Limit)})
	}
	return r, rpcError(e)
}

func (s *Server) GetReportSummary(ctx context.Context, q *pb.ReportSummaryRequest) (*pb.ReportSummaryResponse, error) {
	v, e := s.Service.GetReportSummary(ctx, q.GetFrom(), q.GetTo())
	r := &pb.ReportSummaryResponse{From: v.From, To: v.To, Total: v.Total}
	for _, c := range v.Categories {
		r.Categories = append(r.Categories, &pb.CategoryTotal{Category: c.Category, Amount: c.Amount, BudgetPercent: c.BudgetPercent})
	}
	return r, rpcError(e)
}

func (s *Server) ImportTransactions(ctx context.Context, q *pb.ImportRequest) (*pb.ImportResponse, error) {
	ts := make([]ledger.Transaction, 0, len(q.Transactions))
	for _, t := range q.Transactions {
		ts = append(ts, transaction(t))
	}
	v, e := s.Service.ImportTransactions(ctx, ts, int(q.Workers))
	r := &pb.ImportResponse{Accepted: v.Accepted, Rejected: v.Rejected}
	for _, v := range v.Errors {
		r.Errors = append(r.Errors, &pb.ImportError{Index: int32(v.Index), Error: v.Error})
	}
	return r, rpcError(e)
}
