package gateway

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
)

var errNotMocked = errors.New("grpc method not mocked")

type stubUserClient struct {
	registerUser func(context.Context, *pb.RegisterUserRequest, ...grpc.CallOption) (*pb.User, error)
	loginUser    func(context.Context, *pb.LoginUserRequest, ...grpc.CallOption) (*pb.LoginUserResponse, error)
	getCart      func(context.Context, *pb.GetCartRequest, ...grpc.CallOption) (*pb.GetCartResponse, error)
	addCartItem  func(context.Context, *pb.AddCartItemRequest, ...grpc.CallOption) (*pb.GetCartResponse, error)
	clearCart    func(context.Context, *pb.ClearCartRequest, ...grpc.CallOption) (*pb.GetCartResponse, error)
}

func (s *stubUserClient) CreateUser(ctx context.Context, in *pb.CreateUserRequest, opts ...grpc.CallOption) (*pb.User, error) {
	return nil, errNotMocked
}
func (s *stubUserClient) GetUser(ctx context.Context, in *pb.GetUserRequest, opts ...grpc.CallOption) (*pb.User, error) {
	return nil, errNotMocked
}
func (s *stubUserClient) RegisterUser(ctx context.Context, in *pb.RegisterUserRequest, opts ...grpc.CallOption) (*pb.User, error) {
	if s.registerUser != nil {
		return s.registerUser(ctx, in, opts...)
	}
	return &pb.User{UserId: "usr_test", Username: in.Username, Nickname: in.Nickname}, nil
}
func (s *stubUserClient) LoginUser(ctx context.Context, in *pb.LoginUserRequest, opts ...grpc.CallOption) (*pb.LoginUserResponse, error) {
	if s.loginUser != nil {
		return s.loginUser(ctx, in, opts...)
	}
	return &pb.LoginUserResponse{UserId: "usr_test", Username: in.Username, Nickname: "Nick"}, nil
}
func (s *stubUserClient) GetCart(ctx context.Context, in *pb.GetCartRequest, opts ...grpc.CallOption) (*pb.GetCartResponse, error) {
	if s.getCart != nil {
		return s.getCart(ctx, in, opts...)
	}
	return &pb.GetCartResponse{}, nil
}
func (s *stubUserClient) AddCartItem(ctx context.Context, in *pb.AddCartItemRequest, opts ...grpc.CallOption) (*pb.GetCartResponse, error) {
	if s.addCartItem != nil {
		return s.addCartItem(ctx, in, opts...)
	}
	return &pb.GetCartResponse{Items: []*pb.CartItem{{
		ProductId: in.ProductId, ProductName: in.ProductName, PriceCents: in.PriceCents, Quantity: in.Quantity,
	}}}, nil
}
func (s *stubUserClient) UpdateCartItem(ctx context.Context, in *pb.UpdateCartItemRequest, opts ...grpc.CallOption) (*pb.GetCartResponse, error) {
	return nil, errNotMocked
}
func (s *stubUserClient) RemoveCartItem(ctx context.Context, in *pb.RemoveCartItemRequest, opts ...grpc.CallOption) (*pb.GetCartResponse, error) {
	return nil, errNotMocked
}
func (s *stubUserClient) ClearCart(ctx context.Context, in *pb.ClearCartRequest, opts ...grpc.CallOption) (*pb.GetCartResponse, error) {
	if s.clearCart != nil {
		return s.clearCart(ctx, in, opts...)
	}
	return &pb.GetCartResponse{}, nil
}
func (s *stubUserClient) ListUserAddresses(ctx context.Context, in *pb.ListUserAddressesRequest, opts ...grpc.CallOption) (*pb.ListUserAddressesResponse, error) {
	return nil, errNotMocked
}
func (s *stubUserClient) CreateUserAddress(ctx context.Context, in *pb.CreateUserAddressRequest, opts ...grpc.CallOption) (*pb.Address, error) {
	return nil, errNotMocked
}
func (s *stubUserClient) DeleteUserAddress(ctx context.Context, in *pb.DeleteUserAddressRequest, opts ...grpc.CallOption) (*pb.EmptyUser, error) {
	return nil, errNotMocked
}
func (s *stubUserClient) SetDefaultAddress(ctx context.Context, in *pb.SetDefaultAddressRequest, opts ...grpc.CallOption) (*pb.EmptyUser, error) {
	return nil, errNotMocked
}

type stubProductClient struct {
	getProduct   func(context.Context, *pb.GetProductRequest, ...grpc.CallOption) (*pb.Product, error)
	listProducts func(context.Context, *pb.ListProductsQuery, ...grpc.CallOption) (*pb.ListProductsResponse, error)
}

func (s *stubProductClient) GetProduct(ctx context.Context, in *pb.GetProductRequest, opts ...grpc.CallOption) (*pb.Product, error) {
	if s.getProduct != nil {
		return s.getProduct(ctx, in, opts...)
	}
	return &pb.Product{ProductId: in.ProductId, Name: "Product", Price: 9900, Status: "ON_SALE"}, nil
}
func (s *stubProductClient) ListProducts(ctx context.Context, in *pb.ListProductsQuery, opts ...grpc.CallOption) (*pb.ListProductsResponse, error) {
	if s.listProducts != nil {
		return s.listProducts(ctx, in, opts...)
	}
	return &pb.ListProductsResponse{Page: in.Page, PageSize: in.PageSize}, nil
}
func (s *stubProductClient) CreateProduct(ctx context.Context, in *pb.CreateProductRequest, opts ...grpc.CallOption) (*pb.Product, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) GetImageUploadURL(ctx context.Context, in *pb.GetProductRequest, opts ...grpc.CallOption) (*pb.ImageUploadURL, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) ConfirmProductImage(ctx context.Context, in *pb.ConfirmProductImageRequest, opts ...grpc.CallOption) (*pb.Product, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) CreateCategory(ctx context.Context, in *pb.CreateCategoryRequest, opts ...grpc.CallOption) (*pb.Category, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) ListCategories(ctx context.Context, in *pb.Empty, opts ...grpc.CallOption) (*pb.ListCategoriesResponse, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) CreateBrand(ctx context.Context, in *pb.CreateBrandRequest, opts ...grpc.CallOption) (*pb.Brand, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) ListBrands(ctx context.Context, in *pb.Empty, opts ...grpc.CallOption) (*pb.ListBrandsResponse, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) CreateSpu(ctx context.Context, in *pb.CreateSpuRequest, opts ...grpc.CallOption) (*pb.Spu, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) GetSpu(ctx context.Context, in *pb.GetSpuRequest, opts ...grpc.CallOption) (*pb.Spu, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) ListSpus(ctx context.Context, in *pb.SpuQuery, opts ...grpc.CallOption) (*pb.ListSpusResponse, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) CreateSku(ctx context.Context, in *pb.CreateSkuRequest, opts ...grpc.CallOption) (*pb.Sku, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) GetSku(ctx context.Context, in *pb.GetSkuRequest, opts ...grpc.CallOption) (*pb.Sku, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) ListSkusBySpu(ctx context.Context, in *pb.ListSkusBySpuRequest, opts ...grpc.CallOption) (*pb.ListSkusResponse, error) {
	return nil, errNotMocked
}
func (s *stubProductClient) UpdateSkuStatus(ctx context.Context, in *pb.UpdateSkuStatusRequest, opts ...grpc.CallOption) (*pb.Sku, error) {
	return nil, errNotMocked
}

type stubOrderClient struct {
	createOrder     func(context.Context, *pb.CreateOrderRequest, ...grpc.CallOption) (*pb.Order, error)
	getOrder        func(context.Context, *pb.GetOrderRequest, ...grpc.CallOption) (*pb.Order, error)
	listUserOrders  func(context.Context, *pb.ListUserOrdersRequest, ...grpc.CallOption) (*pb.ListUserOrdersResponse, error)
}

func (s *stubOrderClient) CreateOrder(ctx context.Context, in *pb.CreateOrderRequest, opts ...grpc.CallOption) (*pb.Order, error) {
	if s.createOrder != nil {
		return s.createOrder(ctx, in, opts...)
	}
	return &pb.Order{
		OrderId: "ord_test", UserId: in.UserId, Amount: 9900, Status: "PAYMENT_PENDING",
		Items: []*pb.OrderItem{{ProductId: "prd_1", Quantity: 1, Price: 9900}},
	}, nil
}
func (s *stubOrderClient) GetOrder(ctx context.Context, in *pb.GetOrderRequest, opts ...grpc.CallOption) (*pb.Order, error) {
	if s.getOrder != nil {
		return s.getOrder(ctx, in, opts...)
	}
	return &pb.Order{OrderId: in.OrderId, UserId: "usr_owner", Amount: 9900, Status: "PAYMENT_PENDING"}, nil
}
func (s *stubOrderClient) ListUserOrders(ctx context.Context, in *pb.ListUserOrdersRequest, opts ...grpc.CallOption) (*pb.ListUserOrdersResponse, error) {
	if s.listUserOrders != nil {
		return s.listUserOrders(ctx, in, opts...)
	}
	return &pb.ListUserOrdersResponse{}, nil
}

type stubPaymentClient struct {
	payOrder    func(context.Context, *pb.PayOrderRequest, ...grpc.CallOption) (*pb.Payment, error)
	getPayment  func(context.Context, *pb.GetPaymentRequest, ...grpc.CallOption) (*pb.Payment, error)
}

func (s *stubPaymentClient) CreatePayment(ctx context.Context, in *pb.CreatePaymentRequest, opts ...grpc.CallOption) (*pb.Payment, error) {
	return nil, errNotMocked
}
func (s *stubPaymentClient) PayOrder(ctx context.Context, in *pb.PayOrderRequest, opts ...grpc.CallOption) (*pb.Payment, error) {
	if s.payOrder != nil {
		return s.payOrder(ctx, in, opts...)
	}
	return &pb.Payment{PaymentId: "pay_test", OrderId: in.OrderId, Amount: 9900, Status: "PAID"}, nil
}
func (s *stubPaymentClient) GetPayment(ctx context.Context, in *pb.GetPaymentRequest, opts ...grpc.CallOption) (*pb.Payment, error) {
	if s.getPayment != nil {
		return s.getPayment(ctx, in, opts...)
	}
	return &pb.Payment{PaymentId: in.PaymentId, OrderId: "ord_test", Amount: 9900, Status: "PENDING"}, nil
}

type stubAnalyticsClient struct {
	listOrders func(context.Context, *pb.OrderQuery, ...grpc.CallOption) (*pb.ListOrdersResponse, error)
}

func (s *stubAnalyticsClient) Overview(ctx context.Context, in *pb.Empty, opts ...grpc.CallOption) (*pb.OverviewResponse, error) {
	return nil, errNotMocked
}
func (s *stubAnalyticsClient) ListOrders(ctx context.Context, in *pb.OrderQuery, opts ...grpc.CallOption) (*pb.ListOrdersResponse, error) {
	if s.listOrders != nil {
		return s.listOrders(ctx, in, opts...)
	}
	return &pb.ListOrdersResponse{Total: 0, Page: in.Page, PageSize: in.PageSize}, nil
}
func (s *stubAnalyticsClient) DailyStats(ctx context.Context, in *pb.DailyStatsQuery, opts ...grpc.CallOption) (*pb.DailyStatsResponse, error) {
	return nil, errNotMocked
}
func (s *stubAnalyticsClient) ProductSales(ctx context.Context, in *pb.ProductSalesQuery, opts ...grpc.CallOption) (*pb.ProductSalesResponse, error) {
	return nil, errNotMocked
}
func (s *stubAnalyticsClient) CDCStatus(ctx context.Context, in *pb.Empty, opts ...grpc.CallOption) (*pb.CDCStatusResponse, error) {
	return nil, errNotMocked
}

type stubFlashSaleClient struct {
	getStorefrontActivity func(context.Context, *pb.GetStorefrontActivityRequest, ...grpc.CallOption) (*pb.StorefrontActivityResponse, error)
}

func (s *stubFlashSaleClient) CreateActivity(ctx context.Context, in *pb.CreateFlashSaleActivityRequest, opts ...grpc.CallOption) (*pb.FlashSaleActivity, error) {
	return nil, errNotMocked
}
func (s *stubFlashSaleClient) PublishActivity(ctx context.Context, in *pb.PublishFlashSaleActivityRequest, opts ...grpc.CallOption) (*pb.FlashSaleActivity, error) {
	return nil, errNotMocked
}
func (s *stubFlashSaleClient) GetActivity(ctx context.Context, in *pb.GetFlashSaleActivityRequest, opts ...grpc.CallOption) (*pb.FlashSaleActivity, error) {
	return nil, errNotMocked
}
func (s *stubFlashSaleClient) GetStorefrontActivity(ctx context.Context, in *pb.GetStorefrontActivityRequest, opts ...grpc.CallOption) (*pb.StorefrontActivityResponse, error) {
	if s.getStorefrontActivity != nil {
		return s.getStorefrontActivity(ctx, in, opts...)
	}
	return &pb.StorefrontActivityResponse{Found: false}, nil
}
func (s *stubFlashSaleClient) TryReserve(ctx context.Context, in *pb.TryFlashSaleReserveRequest, opts ...grpc.CallOption) (*pb.TryFlashSaleReserveResponse, error) {
	return nil, errNotMocked
}
func (s *stubFlashSaleClient) ConfirmReservation(ctx context.Context, in *pb.ConfirmFlashSaleReservationRequest, opts ...grpc.CallOption) (*pb.FlashSaleReservation, error) {
	return nil, errNotMocked
}
func (s *stubFlashSaleClient) CancelReservation(ctx context.Context, in *pb.CancelFlashSaleReservationRequest, opts ...grpc.CallOption) (*pb.FlashSaleReservation, error) {
	return nil, errNotMocked
}
func (s *stubFlashSaleClient) ValidateReservation(ctx context.Context, in *pb.ValidateFlashSaleReservationRequest, opts ...grpc.CallOption) (*pb.ValidateFlashSaleReservationResponse, error) {
	return nil, errNotMocked
}

func testClients() *Clients {
	return fullStubClients()
}
