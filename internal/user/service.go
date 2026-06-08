package user

import (
	"context"

	uaddress "minimall-lab/internal/user/address"
	uauth "minimall-lab/internal/user/auth"
	ucart "minimall-lab/internal/user/cart"
	"minimall-lab/internal/user/domain"
	uprofile "minimall-lab/internal/user/profile"
)

// Service composes user sub-domain services (profile/auth/address/cart).
// Public methods are kept backward-compatible for grpc_server callers.
type Service struct {
	repo       Repository
	metrics    *Metrics
	profileSvc *uprofile.Service
	authSvc    *uauth.Service
	addressSvc *uaddress.Service
	cartSvc    *ucart.Service
}

type repoAdapter struct{ raw Repository }

func (a repoAdapter) Upsert(ctx context.Context, userID, nickname string) error {
	return a.raw.Upsert(ctx, userID, nickname)
}
func (a repoAdapter) Get(ctx context.Context, userID string) (string, error) {
	return a.raw.Get(ctx, userID)
}
func (a repoAdapter) CreateAuthUser(ctx context.Context, userID, username, nickname, passwordHash string) error {
	return a.raw.CreateAuthUser(ctx, userID, username, nickname, passwordHash)
}
func (a repoAdapter) GetAuthByUsername(ctx context.Context, username string) (string, string, string, error) {
	return a.raw.GetAuthByUsername(ctx, username)
}
func (a repoAdapter) ListAddresses(ctx context.Context, userID string) ([]domain.Address, error) {
	items, err := a.raw.ListAddresses(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Address, 0, len(items))
	for _, item := range items {
		out = append(out, domain.Address{
			AddressID: item.AddressID, UserID: item.UserID, ContactName: item.ContactName,
			Phone: item.Phone, Region: item.Region, Detail: item.Detail, IsDefault: item.IsDefault,
		})
	}
	return out, nil
}
func (a repoAdapter) CreateAddress(ctx context.Context, in domain.Address, setDefault bool) error {
	return a.raw.CreateAddress(ctx, Address{
		AddressID: in.AddressID, UserID: in.UserID, ContactName: in.ContactName,
		Phone: in.Phone, Region: in.Region, Detail: in.Detail, IsDefault: in.IsDefault,
	}, setDefault)
}
func (a repoAdapter) DeleteAddress(ctx context.Context, userID, addressID string) error {
	return a.raw.DeleteAddress(ctx, userID, addressID)
}
func (a repoAdapter) SetDefaultAddress(ctx context.Context, userID, addressID string) error {
	return a.raw.SetDefaultAddress(ctx, userID, addressID)
}
func (a repoAdapter) ListCartItems(ctx context.Context, userID string) ([]domain.CartItem, error) {
	items, err := a.raw.ListCartItems(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.CartItem, 0, len(items))
	for _, item := range items {
		out = append(out, domain.CartItem{
			ProductID: item.ProductID, ProductName: item.ProductName,
			PriceCents: item.PriceCents, Quantity: item.Quantity,
		})
	}
	return out, nil
}
func (a repoAdapter) UpsertCartItem(ctx context.Context, userID string, item domain.CartItem) ([]domain.CartItem, error) {
	items, err := a.raw.UpsertCartItem(ctx, userID, CartItem{
		ProductID: item.ProductID, ProductName: item.ProductName,
		PriceCents: item.PriceCents, Quantity: item.Quantity,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.CartItem, 0, len(items))
	for _, it := range items {
		out = append(out, domain.CartItem{
			ProductID: it.ProductID, ProductName: it.ProductName, PriceCents: it.PriceCents, Quantity: it.Quantity,
		})
	}
	return out, nil
}
func (a repoAdapter) UpdateCartItemQty(ctx context.Context, userID, productID string, quantity int32) ([]domain.CartItem, error) {
	items, err := a.raw.UpdateCartItemQty(ctx, userID, productID, quantity)
	if err != nil {
		return nil, err
	}
	out := make([]domain.CartItem, 0, len(items))
	for _, it := range items {
		out = append(out, domain.CartItem{
			ProductID: it.ProductID, ProductName: it.ProductName, PriceCents: it.PriceCents, Quantity: it.Quantity,
		})
	}
	return out, nil
}
func (a repoAdapter) RemoveCartItem(ctx context.Context, userID, productID string) ([]domain.CartItem, error) {
	items, err := a.raw.RemoveCartItem(ctx, userID, productID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.CartItem, 0, len(items))
	for _, it := range items {
		out = append(out, domain.CartItem{
			ProductID: it.ProductID, ProductName: it.ProductName, PriceCents: it.PriceCents, Quantity: it.Quantity,
		})
	}
	return out, nil
}
func (a repoAdapter) ClearCart(ctx context.Context, userID string) ([]domain.CartItem, error) {
	items, err := a.raw.ClearCart(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.CartItem, 0, len(items))
	for _, it := range items {
		out = append(out, domain.CartItem{
			ProductID: it.ProductID, ProductName: it.ProductName, PriceCents: it.PriceCents, Quantity: it.Quantity,
		})
	}
	return out, nil
}

func NewService(repo Repository, metrics *Metrics) *Service {
	adapter := repoAdapter{raw: repo}
	profileSvc := uprofile.New(repo, metrics)
	return &Service{
		repo:       repo,
		metrics:    metrics,
		profileSvc: profileSvc,
		authSvc:    uauth.New(adapter, metrics, isDuplicateEntry),
		addressSvc: uaddress.New(adapter, metrics, profileSvc.EnsureUser),
		cartSvc:    ucart.New(adapter, metrics, profileSvc.EnsureUser),
	}
}

func fromDomainUser(u domain.User) User {
	return User{UserID: u.UserID, Nickname: u.Nickname, Username: u.Username}
}

func fromDomainAddress(a domain.Address) Address {
	return Address{
		AddressID: a.AddressID, UserID: a.UserID, ContactName: a.ContactName,
		Phone: a.Phone, Region: a.Region, Detail: a.Detail, IsDefault: a.IsDefault,
	}
}

func fromDomainAddresses(items []domain.Address) []Address {
	out := make([]Address, 0, len(items))
	for _, item := range items {
		out = append(out, fromDomainAddress(item))
	}
	return out
}

func fromDomainCartItem(it domain.CartItem) CartItem {
	return CartItem{
		ProductID: it.ProductID, ProductName: it.ProductName,
		PriceCents: it.PriceCents, Quantity: it.Quantity,
	}
}

func fromDomainCart(items []domain.CartItem) []CartItem {
	out := make([]CartItem, 0, len(items))
	for _, item := range items {
		out = append(out, fromDomainCartItem(item))
	}
	return out
}

func (s *Service) CreateUser(ctx context.Context, userID, nickname string) (User, error) {
	u, err := s.profileSvc.CreateUser(ctx, userID, nickname)
	return fromDomainUser(u), err
}

func (s *Service) GetUser(ctx context.Context, userID string) (User, error) {
	u, err := s.profileSvc.GetUser(ctx, userID)
	return fromDomainUser(u), err
}

func (s *Service) ensureUser(ctx context.Context, userID string) error {
	return s.profileSvc.EnsureUser(ctx, userID)
}

func (s *Service) Register(ctx context.Context, username, password, nickname string) (User, error) {
	u, err := s.authSvc.Register(ctx, username, password, nickname)
	return fromDomainUser(u), err
}

func (s *Service) Login(ctx context.Context, username, password string) (User, error) {
	u, err := s.authSvc.Login(ctx, username, password)
	return fromDomainUser(u), err
}

func (s *Service) ListAddresses(ctx context.Context, userID string) ([]Address, error) {
	items, err := s.addressSvc.List(ctx, userID)
	return fromDomainAddresses(items), err
}

func (s *Service) CreateAddress(ctx context.Context, userID, contactName, phone, region, detail string, setDefault bool) (Address, error) {
	item, err := s.addressSvc.Create(ctx, userID, contactName, phone, region, detail, setDefault)
	return fromDomainAddress(item), err
}

func (s *Service) DeleteAddress(ctx context.Context, userID, addressID string) error {
	return s.addressSvc.Delete(ctx, userID, addressID)
}

func (s *Service) SetDefaultAddress(ctx context.Context, userID, addressID string) error {
	return s.addressSvc.SetDefault(ctx, userID, addressID)
}

func (s *Service) GetCart(ctx context.Context, userID string) ([]CartItem, error) {
	items, err := s.cartSvc.GetCart(ctx, userID)
	return fromDomainCart(items), err
}

func (s *Service) AddCartItem(ctx context.Context, userID, productID, productName string, priceCents int64, quantity int32) ([]CartItem, error) {
	items, err := s.cartSvc.AddCartItem(ctx, userID, productID, productName, priceCents, quantity)
	return fromDomainCart(items), err
}

func (s *Service) UpdateCartItem(ctx context.Context, userID, productID string, quantity int32) ([]CartItem, error) {
	items, err := s.cartSvc.UpdateCartItem(ctx, userID, productID, quantity)
	return fromDomainCart(items), err
}

func (s *Service) RemoveCartItem(ctx context.Context, userID, productID string) ([]CartItem, error) {
	items, err := s.cartSvc.RemoveCartItem(ctx, userID, productID)
	return fromDomainCart(items), err
}

func (s *Service) ClearCart(ctx context.Context, userID string) ([]CartItem, error) {
	items, err := s.cartSvc.ClearCart(ctx, userID)
	return fromDomainCart(items), err
}
