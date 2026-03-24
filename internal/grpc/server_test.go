package grpc

import (
	"context"
	"errors"
	"testing"

	productpb "choice/generated/productpb"
	"choice/internal/model"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockProductStore struct{}

func (m *mockProductStore) Create(_ context.Context, p model.Product) (*model.Product, error) {
	return &p, nil
}

type mockCommentStore struct {
	createFn func(ctx context.Context, c model.Comment) (*model.Comment, error)
}

func (m *mockCommentStore) Create(ctx context.Context, c model.Comment) (*model.Comment, error) {
	return m.createFn(ctx, c)
}

func TestProductServiceServerCreateComment_Success(t *testing.T) {
	t.Parallel()

	commentStore := &mockCommentStore{
		createFn: func(_ context.Context, c model.Comment) (*model.Comment, error) {
			return &model.Comment{
				ID:        10,
				UserID:    c.UserID,
				ProductID: c.ProductID,
				Comment:   c.Comment,
			}, nil
		},
	}

	s := NewProductServiceServer(&mockProductStore{}, commentStore, zap.NewNop())
	req := &productpb.CommentCreateRequest{
		ProductId: 2,
		UserId:    3,
		Comment:   "test comment",
	}

	resp, err := s.CreateComment(context.Background(), req)
	if err != nil {
		t.Fatalf("CreateComment() unexpected error: %v", err)
	}

	if resp.GetId() != 10 {
		t.Fatalf("CreateComment() id = %d, want 10", resp.GetId())
	}
	if resp.GetProductId() != req.GetProductId() {
		t.Fatalf("CreateComment() product_id = %d, want %d", resp.GetProductId(), req.GetProductId())
	}
	if resp.GetUserId() != req.GetUserId() {
		t.Fatalf("CreateComment() user_id = %d, want %d", resp.GetUserId(), req.GetUserId())
	}
	if resp.GetComment() != req.GetComment() {
		t.Fatalf("CreateComment() comment = %q, want %q", resp.GetComment(), req.GetComment())
	}
	if resp.GetCreatedAt() == nil {
		t.Fatal("CreateComment() created_at is nil")
	}
	if resp.GetUpdatedAt() == nil {
		t.Fatal("CreateComment() updated_at is nil")
	}
}

func TestProductServiceServerCreateComment_StoreError(t *testing.T) {
	t.Parallel()

	commentStore := &mockCommentStore{
		createFn: func(_ context.Context, _ model.Comment) (*model.Comment, error) {
			return nil, errors.New("db fail")
		},
	}

	s := NewProductServiceServer(&mockProductStore{}, commentStore, zap.NewNop())
	_, err := s.CreateComment(context.Background(), &productpb.CommentCreateRequest{})
	if err == nil {
		t.Fatal("CreateComment() error = nil, want non-nil")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("CreateComment() returned non-status error: %v", err)
	}
	if st.Code() != codes.Internal {
		t.Fatalf("CreateComment() status code = %s, want %s", st.Code(), codes.Internal)
	}
}
