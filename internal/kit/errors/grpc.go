package errors

import (
	"context"
	"regexp"
	"strconv"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var businessCodeRE = regexp.MustCompile(`^\[(\d+)\]`)

func UnaryServerErrorInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)
		if err == nil {
			return resp, nil
		}
		if ce, ok := err.(CodeError); ok {
			return resp, status.Error(grpcCodeForBusiness(ce.Code()), ce.Error())
		}
		return resp, status.Error(codes.Internal, err.Error())
	}
}

func UnaryClientErrorInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		err := invoker(ctx, method, req, reply, cc, opts...)
		if err == nil {
			return nil
		}
		st, ok := status.FromError(err)
		if !ok {
			return NewCodeError(ErrInternalCode, err.Error())
		}
		return FromGRPCStatus(st)
	}
}

// FromGRPCStatus rebuilds a business CodeError from a gRPC status message.
func FromGRPCStatus(st *status.Status) CodeError {
	msg := st.Message()
	if m := businessCodeRE.FindStringSubmatch(msg); len(m) == 2 {
		code, err := strconv.Atoi(m[1])
		if err == nil {
			return NewCodeError(code, msg)
		}
	}
	return NewCodeError(int(st.Code()), msg)
}

func grpcCodeForBusiness(code int) codes.Code {
	switch code {
	case ErrBadRequest:
		return codes.InvalidArgument
	case ErrNotFound:
		return codes.NotFound
	case ErrConflict:
		return codes.AlreadyExists
	case ErrUnauthorizedCode:
		return codes.Unauthenticated
	}
	switch {
	case code == ErrUserNotFoundCode,
		code == ErrProductNotFoundCode,
		code == ErrOrderNotFoundCode,
		code == ErrPaymentNotFoundCode:
		return codes.NotFound
	case code == ErrInsufficientStockCode,
		code == ErrFlashSaleSoldOutCode,
		code == ErrFlashSaleUserLimitCode,
		code == ErrFlashSaleNotActiveCode,
		code == ErrFlashSaleUnavailableCode:
		return codes.FailedPrecondition
	case code == ErrInvalidOrderCode,
		code == ErrPaymentFailedCode:
		return codes.InvalidArgument
	default:
		return codes.Internal
	}
}
