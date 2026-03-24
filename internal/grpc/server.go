package grpc

import (
	"context"
	"fmt"
	"net"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	productpb "choice/generated/productpb"
	"choice/internal/model"
)

// ProductStore описывает операции над продуктами, необходимые gRPC-серверу.
type ProductStore interface {
	Create(ctx context.Context, p model.Product) (*model.Product, error)
}

// CommentStore описывает операции над комментариями, необходимые gRPC-серверу.
type CommentStore interface {
	Create(ctx context.Context, c model.Comment) (*model.Comment, error)
}

// ProductServiceServer реализует gRPC-сервис ProductService.
type ProductServiceServer struct {
	productpb.UnimplementedProductServiceServer
	productStore ProductStore
	commentStore CommentStore
	logger       *zap.Logger
}

// NewProductServiceServer создаёт новый ProductServiceServer.
func NewProductServiceServer(productStore ProductStore, commentStore CommentStore, logger *zap.Logger) *ProductServiceServer {
	return &ProductServiceServer{
		productStore: productStore,
		commentStore: commentStore,
		logger:       logger,
	}
}

// CreateProduct создаёт продукт и возвращает его представление.
func (s *ProductServiceServer) CreateProduct(ctx context.Context, req *productpb.ProductCreateRequest) (*productpb.ProductCreateResponse, error) {
	s.logger.Info("grpc: create product",
		zap.String("code", req.GetCode()),
	)

	p := model.Product{
		Code:        req.GetCode(),
		Name:        req.GetName(),
		Rate:        float64(req.GetRate()),
		IsModerated: req.GetIsModerated(),
	}

	created, err := s.productStore.Create(ctx, p)
	if err != nil {
		s.logger.Error("grpc: failed to create product",
			zap.Error(err),
			zap.String("code", req.GetCode()),
		)
		return nil, status.Errorf(codes.Internal, "failed to create product: %v", err)
	}

	resp := &productpb.ProductCreateResponse{
		Id:          int32(created.ID),
		Code:        created.Code,
		Name:        created.Name,
		Rate:        float32(created.Rate),
		IsModerated: created.IsModerated,
	}

	if created.LastSyncAt != nil {
		resp.LastSyncAt = int32(created.LastSyncAt.Unix())
	}

	return resp, nil
}

// CreateComment создаёт комментарий и возвращает его представление.
func (s *ProductServiceServer) CreateComment(ctx context.Context, req *productpb.CommentCreateRequest) (*productpb.CommentCreateResponse, error) {
	s.logger.Info("grpc: create comment",
		zap.Uint32("product_id", req.GetProductId()),
		zap.Uint32("user_id", req.GetUserId()),
	)

	c := model.Comment{
		UserID:    int32(req.GetUserId()),
		ProductID: int64(req.GetProductId()),
		Comment:   req.GetComment(),
	}

	created, err := s.commentStore.Create(ctx, c)
	if err != nil {
		s.logger.Error("grpc: failed to create comment",
			zap.Error(err),
			zap.Uint32("product_id", req.GetProductId()),
			zap.Uint32("user_id", req.GetUserId()),
		)
		return nil, status.Errorf(codes.Internal, "failed to create comment: %v", err)
	}

	now := timestamppb.New(time.Now())
	return &productpb.CommentCreateResponse{
		Id:        uint32(created.ID),
		ProductId: uint32(created.ProductID),
		UserId:    uint32(created.UserID),
		Comment:   created.Comment,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Server оборачивает grpc.Server и управляет его жизненным циклом.
type Server struct {
	srv    *grpc.Server
	addr   string
	logger *zap.Logger
}

// NewServer создаёт gRPC-сервер и регистрирует ProductService.
func NewServer(addr string, productStore ProductStore, commentStore CommentStore, logger *zap.Logger) *Server {
	srv := grpc.NewServer()
	productpb.RegisterProductServiceServer(srv, NewProductServiceServer(productStore, commentStore, logger))
	return &Server{srv: srv, addr: addr, logger: logger}
}

// Start запускает gRPC-сервер. Блокирует до ошибки или вызова Stop.
func (s *Server) Start() error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("grpc: listen %s: %w", s.addr, err)
	}
	s.logger.Info("gRPC server listening", zap.String("addr", s.addr))
	return s.srv.Serve(lis)
}

// Stop выполняет graceful shutdown gRPC-сервера.
func (s *Server) Stop() {
	s.srv.GracefulStop()
}
