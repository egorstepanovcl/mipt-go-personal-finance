package main

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"log"
	"net"
	"os"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"gateway/internal/auth"
	pb "gateway/ledger/v1"
)

type server struct {
	pb.UnimplementedAuthServiceServer
	db     *sql.DB
	key    auth.Key
	invite string
}

func (s *server) Register(ctx context.Context, c *pb.Credentials) (*emptypb.Empty, error) {
	if subtle.ConstantTimeCompare([]byte(c.Invite), []byte(s.invite)) != 1 {
		return nil, status.Error(codes.PermissionDenied, "invalid invitation")
	}
	if strings.TrimSpace(c.Login) == "" || len(c.Login) > 100 || len(c.Password) < 8 || len(c.Password) > 72 {
		return nil, status.Error(codes.InvalidArgument, "login required (max 100 bytes), password must be 8–72 bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(c.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "password hashing failed")
	}
	result, err := s.db.ExecContext(ctx, "INSERT INTO accounts(login,password_hash) VALUES ($1,$2) ON CONFLICT DO NOTHING", c.Login, hash)
	if err != nil {
		return nil, status.Error(codes.Internal, "registration failed")
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return nil, status.Error(codes.AlreadyExists, "login already taken")
	}
	return &emptypb.Empty{}, nil
}

func (s *server) Login(ctx context.Context, c *pb.Credentials) (*pb.Token, error) {
	var hash []byte
	err := s.db.QueryRowContext(ctx, "SELECT password_hash FROM accounts WHERE login=$1", c.Login).Scan(&hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, status.Error(codes.Internal, "login failed")
	}
	if err != nil || len(c.Password) > 72 || bcrypt.CompareHashAndPassword(hash, []byte(c.Password)) != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}
	token, err := s.key.Issue(c.Login)
	if err != nil {
		return nil, status.Error(codes.Internal, "token creation failed")
	}
	return &pb.Token{Token: token}, nil
}

func main() {
	key, err := auth.LoadKey()
	if err != nil {
		log.Fatal(err)
	}
	invite := os.Getenv("REGISTRATION_CODE")
	if invite == "" {
		log.Fatal("REGISTRATION_CODE required")
	}
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	listener, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatal(err)
	}
	srv := grpc.NewServer()
	pb.RegisterAuthServiceServer(srv, &server{db: db, key: key, invite: invite})
	log.Fatal(srv.Serve(listener))
}
