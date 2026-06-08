package gateway

import (
	"context"
	"time"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
)

// fullStubClients returns gRPC clients whose methods succeed with minimal valid payloads.
// Used by API coverage tests (httptest layer).
func fullStubClients() *Clients {
	now := time.Now().Unix()
	return &Clients{
		User:      &fullStubUser{},
		Product:   &fullStubProduct{},
		Inventory: &fullStubInventory{},
		Order:     &fullStubOrder{},
		Payment:   &fullStubPayment{},
		Analytics: &fullStubAnalytics{},
		Rating:    &fullStubRating{},
		FlashSale: &fullStubFlashSale{now: now},
	}
}

const apiTestUserID = "usr_test"

type fullStubUser struct{ stubUserClient }

func (s *fullStubUser) CreateUser(ctx context.Context, in *pb.CreateUserRequest, opts ...grpc.CallOption) (*pb.User, error) {
	return &pb.User{UserId: in.UserId, Nickname: in.Nickname}, nil
}
func (s *fullStubUser) GetUser(ctx context.Context, in *pb.GetUserRequest, opts ...grpc.CallOption) (*pb.User, error) {
	return &pb.User{UserId: in.UserId, Nickname: "Test User"}, nil
}
func (s *fullStubUser) UpdateCartItem(ctx context.Context, in *pb.UpdateCartItemRequest, opts ...grpc.CallOption) (*pb.GetCartResponse, error) {
	return &pb.GetCartResponse{}, nil
}
func (s *fullStubUser) RemoveCartItem(ctx context.Context, in *pb.RemoveCartItemRequest, opts ...grpc.CallOption) (*pb.GetCartResponse, error) {
	return &pb.GetCartResponse{}, nil
}
func (s *fullStubUser) ListUserAddresses(ctx context.Context, in *pb.ListUserAddressesRequest, opts ...grpc.CallOption) (*pb.ListUserAddressesResponse, error) {
	return &pb.ListUserAddressesResponse{}, nil
}
func (s *fullStubUser) CreateUserAddress(ctx context.Context, in *pb.CreateUserAddressRequest, opts ...grpc.CallOption) (*pb.Address, error) {
	return &pb.Address{AddressId: "addr_test", UserId: in.UserId}, nil
}
func (s *fullStubUser) DeleteUserAddress(ctx context.Context, in *pb.DeleteUserAddressRequest, opts ...grpc.CallOption) (*pb.EmptyUser, error) {
	return &pb.EmptyUser{}, nil
}
func (s *fullStubUser) SetDefaultAddress(ctx context.Context, in *pb.SetDefaultAddressRequest, opts ...grpc.CallOption) (*pb.EmptyUser, error) {
	return &pb.EmptyUser{}, nil
}

type fullStubProduct struct{ stubProductClient }

func (s *fullStubProduct) CreateProduct(ctx context.Context, in *pb.CreateProductRequest, opts ...grpc.CallOption) (*pb.Product, error) {
	return &pb.Product{ProductId: in.ProductId, Name: in.Name, Price: in.Price, Status: "ON_SALE"}, nil
}
func (s *fullStubProduct) GetImageUploadURL(ctx context.Context, in *pb.GetProductRequest, opts ...grpc.CallOption) (*pb.ImageUploadURL, error) {
	return &pb.ImageUploadURL{UploadUrl: "http://example/upload", ObjectKey: "obj_test"}, nil
}
func (s *fullStubProduct) ConfirmProductImage(ctx context.Context, in *pb.ConfirmProductImageRequest, opts ...grpc.CallOption) (*pb.Product, error) {
	return &pb.Product{ProductId: in.ProductId, Status: "ON_SALE"}, nil
}
func (s *fullStubProduct) CreateCategory(ctx context.Context, in *pb.CreateCategoryRequest, opts ...grpc.CallOption) (*pb.Category, error) {
	return &pb.Category{CategoryId: in.CategoryId, Name: in.Name}, nil
}
func (s *fullStubProduct) ListCategories(ctx context.Context, in *pb.Empty, opts ...grpc.CallOption) (*pb.ListCategoriesResponse, error) {
	return &pb.ListCategoriesResponse{}, nil
}
func (s *fullStubProduct) CreateBrand(ctx context.Context, in *pb.CreateBrandRequest, opts ...grpc.CallOption) (*pb.Brand, error) {
	return &pb.Brand{BrandId: in.BrandId, Name: in.Name}, nil
}
func (s *fullStubProduct) ListBrands(ctx context.Context, in *pb.Empty, opts ...grpc.CallOption) (*pb.ListBrandsResponse, error) {
	return &pb.ListBrandsResponse{}, nil
}
func (s *fullStubProduct) CreateSpu(ctx context.Context, in *pb.CreateSpuRequest, opts ...grpc.CallOption) (*pb.Spu, error) {
	return &pb.Spu{SpuId: in.SpuId, Title: in.Title}, nil
}
func (s *fullStubProduct) GetSpu(ctx context.Context, in *pb.GetSpuRequest, opts ...grpc.CallOption) (*pb.Spu, error) {
	return &pb.Spu{SpuId: in.SpuId, Title: "SPU"}, nil
}
func (s *fullStubProduct) ListSpus(ctx context.Context, in *pb.SpuQuery, opts ...grpc.CallOption) (*pb.ListSpusResponse, error) {
	return &pb.ListSpusResponse{}, nil
}
func (s *fullStubProduct) CreateSku(ctx context.Context, in *pb.CreateSkuRequest, opts ...grpc.CallOption) (*pb.Sku, error) {
	return &pb.Sku{SkuId: in.SkuId, SpuId: in.SpuId, Price: in.Price}, nil
}
func (s *fullStubProduct) GetSku(ctx context.Context, in *pb.GetSkuRequest, opts ...grpc.CallOption) (*pb.Sku, error) {
	return &pb.Sku{SkuId: in.SkuId, Price: 9900}, nil
}
func (s *fullStubProduct) ListSkusBySpu(ctx context.Context, in *pb.ListSkusBySpuRequest, opts ...grpc.CallOption) (*pb.ListSkusResponse, error) {
	return &pb.ListSkusResponse{}, nil
}
func (s *fullStubProduct) UpdateSkuStatus(ctx context.Context, in *pb.UpdateSkuStatusRequest, opts ...grpc.CallOption) (*pb.Sku, error) {
	return &pb.Sku{SkuId: in.SkuId, Status: in.Status}, nil
}

type fullStubInventory struct{}

func (s *fullStubInventory) SetStock(ctx context.Context, in *pb.SetStockRequest, opts ...grpc.CallOption) (*pb.StockResponse, error) {
	return &pb.StockResponse{ProductId: in.ProductId, Quantity: in.Quantity}, nil
}
func (s *fullStubInventory) GetStock(ctx context.Context, in *pb.GetStockRequest, opts ...grpc.CallOption) (*pb.StockResponse, error) {
	return &pb.StockResponse{ProductId: in.ProductId, Quantity: 10}, nil
}
func (s *fullStubInventory) DeductStock(ctx context.Context, in *pb.StockMutationRequest, opts ...grpc.CallOption) (*pb.StockResponse, error) {
	return &pb.StockResponse{ProductId: in.ProductId, Quantity: 0}, nil
}
func (s *fullStubInventory) RollbackStock(ctx context.Context, in *pb.StockMutationRequest, opts ...grpc.CallOption) (*pb.StockResponse, error) {
	return &pb.StockResponse{ProductId: in.ProductId, Quantity: in.Quantity}, nil
}

type fullStubOrder struct{ stubOrderClient }

func (s *fullStubOrder) GetOrder(ctx context.Context, in *pb.GetOrderRequest, opts ...grpc.CallOption) (*pb.Order, error) {
	return &pb.Order{OrderId: in.OrderId, UserId: apiTestUserID, Amount: 9900, Status: "PAYMENT_PENDING"}, nil
}

type fullStubPayment struct{ stubPaymentClient }

func (s *fullStubPayment) CreatePayment(ctx context.Context, in *pb.CreatePaymentRequest, opts ...grpc.CallOption) (*pb.Payment, error) {
	return &pb.Payment{PaymentId: "pay_test", OrderId: in.OrderId, Status: "PENDING"}, nil
}

type fullStubAnalytics struct{}

func (s *fullStubAnalytics) Overview(ctx context.Context, in *pb.Empty, opts ...grpc.CallOption) (*pb.OverviewResponse, error) {
	return &pb.OverviewResponse{}, nil
}
func (s *fullStubAnalytics) ListOrders(ctx context.Context, in *pb.OrderQuery, opts ...grpc.CallOption) (*pb.ListOrdersResponse, error) {
	return &pb.ListOrdersResponse{}, nil
}
func (s *fullStubAnalytics) DailyStats(ctx context.Context, in *pb.DailyStatsQuery, opts ...grpc.CallOption) (*pb.DailyStatsResponse, error) {
	return &pb.DailyStatsResponse{}, nil
}
func (s *fullStubAnalytics) ProductSales(ctx context.Context, in *pb.ProductSalesQuery, opts ...grpc.CallOption) (*pb.ProductSalesResponse, error) {
	return &pb.ProductSalesResponse{}, nil
}
func (s *fullStubAnalytics) CDCStatus(ctx context.Context, in *pb.Empty, opts ...grpc.CallOption) (*pb.CDCStatusResponse, error) {
	return &pb.CDCStatusResponse{}, nil
}

type fullStubRating struct{}

func (s *fullStubRating) CreateRating(ctx context.Context, in *pb.CreateRatingRequest, opts ...grpc.CallOption) (*pb.CreateRatingResponse, error) {
	return &pb.CreateRatingResponse{
		Rating: &pb.Rating{RatingId: "rtg_test", OrderId: in.OrderId, ProductId: in.ProductId},
	}, nil
}
func (s *fullStubRating) GetRating(ctx context.Context, in *pb.GetRatingRequest, opts ...grpc.CallOption) (*pb.GetRatingResponse, error) {
	return &pb.GetRatingResponse{Rating: &pb.Rating{RatingId: in.RatingId}}, nil
}
func (s *fullStubRating) ListProductRatings(ctx context.Context, in *pb.ListProductRatingsQuery, opts ...grpc.CallOption) (*pb.ListProductRatingsResponse, error) {
	return &pb.ListProductRatingsResponse{}, nil
}
func (s *fullStubRating) CreateRatingReply(ctx context.Context, in *pb.CreateRatingReplyRequest, opts ...grpc.CallOption) (*pb.CreateRatingReplyResponse, error) {
	return &pb.CreateRatingReplyResponse{
		Reply: &pb.RatingReply{ReplyId: "rpl_test", RatingId: in.RatingId},
	}, nil
}
func (s *fullStubRating) ListRatingReplies(ctx context.Context, in *pb.ListRatingRepliesQuery, opts ...grpc.CallOption) (*pb.ListRatingRepliesResponse, error) {
	return &pb.ListRatingRepliesResponse{}, nil
}

type fullStubFlashSale struct {
	stubFlashSaleClient
	now int64
}

func (s *fullStubFlashSale) CreateActivity(ctx context.Context, in *pb.CreateFlashSaleActivityRequest, opts ...grpc.CallOption) (*pb.FlashSaleActivity, error) {
	return &pb.FlashSaleActivity{ActivityId: "fsa_test", Title: in.Title, Status: "draft", StartUnix: in.StartUnix, EndUnix: in.EndUnix}, nil
}
func (s *fullStubFlashSale) PublishActivity(ctx context.Context, in *pb.PublishFlashSaleActivityRequest, opts ...grpc.CallOption) (*pb.FlashSaleActivity, error) {
	return &pb.FlashSaleActivity{ActivityId: in.ActivityId, Status: "published"}, nil
}
func (s *fullStubFlashSale) GetActivity(ctx context.Context, in *pb.GetFlashSaleActivityRequest, opts ...grpc.CallOption) (*pb.FlashSaleActivity, error) {
	return &pb.FlashSaleActivity{ActivityId: in.ActivityId, Status: "published", StartUnix: s.now - 60, EndUnix: s.now + 3600}, nil
}
func (s *fullStubFlashSale) GetStorefrontActivity(ctx context.Context, in *pb.GetStorefrontActivityRequest, opts ...grpc.CallOption) (*pb.StorefrontActivityResponse, error) {
	return &pb.StorefrontActivityResponse{
		Found: true,
		Activity: &pb.FlashSaleActivity{
			ActivityId: "fsa_test", Title: "Flash", Status: "published",
			StartUnix: s.now - 60, EndUnix: s.now + 3600,
			Skus: []*pb.FlashSaleSKU{{ProductId: "prd_test", FlashPriceCents: 9900, Remaining: 5}},
		},
	}, nil
}
func (s *fullStubFlashSale) TryReserve(ctx context.Context, in *pb.TryFlashSaleReserveRequest, opts ...grpc.CallOption) (*pb.TryFlashSaleReserveResponse, error) {
	return &pb.TryFlashSaleReserveResponse{
		Reservation: &pb.FlashSaleReservation{ReservationId: "fsr_test", ActivityId: in.ActivityId, ProductId: in.ProductId},
	}, nil
}
func (s *fullStubFlashSale) ConfirmReservation(ctx context.Context, in *pb.ConfirmFlashSaleReservationRequest, opts ...grpc.CallOption) (*pb.FlashSaleReservation, error) {
	return &pb.FlashSaleReservation{ReservationId: in.ReservationId, Status: "confirmed"}, nil
}
func (s *fullStubFlashSale) CancelReservation(ctx context.Context, in *pb.CancelFlashSaleReservationRequest, opts ...grpc.CallOption) (*pb.FlashSaleReservation, error) {
	return &pb.FlashSaleReservation{ReservationId: in.ReservationId, Status: "cancelled"}, nil
}
func (s *fullStubFlashSale) ValidateReservation(ctx context.Context, in *pb.ValidateFlashSaleReservationRequest, opts ...grpc.CallOption) (*pb.ValidateFlashSaleReservationResponse, error) {
	return &pb.ValidateFlashSaleReservationResponse{Valid: true}, nil
}
