package handler

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/yehezkiel1086/go-grpc-inventory-microservices/services/common/genproto/product/protobuf"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/core/domain"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/core/port"
)

type ProductHandler struct {
	pb.UnimplementedProductServiceServer
	svc port.ProductService
}

func NewProductHandler(svc port.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.ProductResponse, error) {
	res, err := h.svc.CreateProduct(ctx, &domain.CreateProductRequest{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create product: %v", err)
	}
	return toProto(res), nil
}

func (h *ProductHandler) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.ProductResponse, error) {
	res, err := h.svc.GetProduct(ctx, uint(req.Id))
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "product not found: %v", err)
	}
	return toProto(res), nil
}

func (h *ProductHandler) ListProducts(ctx context.Context, _ *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	products, err := h.svc.ListProducts(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list products: %v", err)
	}

	pbProducts := make([]*pb.ProductResponse, len(products))
	for i, p := range products {
		pbProducts[i] = toProto(&p)
	}
	return &pb.ListProductsResponse{Products: pbProducts}, nil
}

func (h *ProductHandler) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.ProductResponse, error) {
	res, err := h.svc.UpdateProduct(ctx, uint(req.Id), &domain.UpdateProductRequest{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update product: %v", err)
	}
	return toProto(res), nil
}

func (h *ProductHandler) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	if err := h.svc.DeleteProduct(ctx, uint(req.Id)); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete product: %v", err)
	}
	return &pb.DeleteProductResponse{Message: "product deleted successfully"}, nil
}

func (h *ProductHandler) DeductStock(ctx context.Context, req *pb.DeductStockRequest) (*pb.ProductResponse, error) {
	res, err := h.svc.DeductStock(ctx, uint(req.Id), req.Quantity)
	if err != nil {
		// insufficient stock is a client error, not internal
		return nil, status.Errorf(codes.FailedPrecondition, "failed to deduct stock: %v", err)
	}
	return toProto(res), nil
}

// toProto maps domain response to protobuf message
func toProto(p *domain.ProductResponse) *pb.ProductResponse {
	return &pb.ProductResponse{
		Id:          uint64(p.ID),
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
