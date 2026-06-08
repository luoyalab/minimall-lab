package errors

import (
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestFromGRPCStatusParsesBusinessCode(t *testing.T) {
	st := status.New(codes.NotFound, "[90003] not found: cart item not found")
	ce := FromGRPCStatus(st)
	if ce.Code() != ErrNotFound {
		t.Fatalf("code = %d want %d", ce.Code(), ErrNotFound)
	}
}

func TestGRPCCodeForBusiness(t *testing.T) {
	if grpcCodeForBusiness(ErrBadRequest) != codes.InvalidArgument {
		t.Fatal("bad request should map to InvalidArgument")
	}
	if grpcCodeForBusiness(ErrNotFound) != codes.NotFound {
		t.Fatal("not found should map to NotFound")
	}
}
