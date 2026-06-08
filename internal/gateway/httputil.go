package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"minimall-lab/internal/kit/errors"
	pb "minimall-protocol/gen/go/pb"
)

var protoJSONMarshaler = protojson.MarshalOptions{
	UseProtoNames:   false,
	EmitUnpopulated: false,
}

func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return false
	}
	return true
}

func intQuery(c *gin.Context, key string, fallback int) int {
	v := c.Query(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func boundedIntQuery(c *gin.Context, key string, fallback, max int) int {
	n := intQuery(c, key, fallback)
	if n > max {
		return max
	}
	return n
}

func userOrderQuery(c *gin.Context, userID string, defaultPageSize int32) *pb.OrderQuery {
	q := &pb.OrderQuery{
		UserId:    userID,
		SortBy:    "created_at",
		SortOrder: "desc",
		Page:      int32(intQuery(c, "page", 1)),
		PageSize:  int32(boundedIntQuery(c, "pageSize", int(defaultPageSize), 100)),
	}
	if st := c.Query("status"); st != "" {
		q.Status = st
	}
	return q
}

func respondPB(c *gin.Context, out any, err error) {
	if err != nil {
		code := http.StatusBadGateway
		if ce, ok := err.(errors.CodeError); ok {
			code = errorCodeToHTTP(ce.Code())
		}
		c.JSON(code, gin.H{"error": err.Error()})
		return
	}
	if out == nil {
		c.Status(http.StatusOK)
		return
	}
	if msg, ok := out.(proto.Message); ok {
		writeProtoJSON(c, http.StatusOK, msg)
		return
	}
	c.JSON(http.StatusOK, out)
}

func writeProtoJSON(c *gin.Context, code int, msg proto.Message) {
	b, err := protoJSONMarshaler.Marshal(msg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	enrichClientJSON(out)
	c.JSON(code, out)
}

func protoToMap(msg proto.Message) (map[string]any, error) {
	b, err := protoJSONMarshaler.Marshal(msg)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	enrichClientJSON(out)
	return out, nil
}

func enrichClientJSON(v any) {
	switch x := v.(type) {
	case map[string]any:
		aliasField(x, "productId", "productID")
		aliasField(x, "orderId", "orderID")
		aliasField(x, "userId", "userID")
		aliasField(x, "reservationId", "reservationID")
		aliasField(x, "paymentId", "paymentID")
		aliasField(x, "activityId", "activityID")
		aliasField(x, "startUnix", "start_unix")
		aliasField(x, "endUnix", "end_unix")
		if _, ok := x["totalAmount"]; !ok {
			if amount, ok := x["amount"]; ok {
				x["totalAmount"] = amount
			}
		}
		for _, key := range []string{"items", "products", "orders"} {
			if arr, ok := x[key].([]any); ok {
				for _, item := range arr {
					enrichClientJSON(item)
				}
			}
		}
	case []any:
		for _, item := range x {
			enrichClientJSON(item)
		}
	}
}

func aliasField(m map[string]any, from, to string) {
	if v, ok := m[from]; ok {
		if _, exists := m[to]; !exists {
			m[to] = v
		}
	}
}

func errorCodeToHTTP(c int) int {
	switch {
	case c == errors.ErrBadRequest:
		return http.StatusBadRequest
	case c == errors.ErrNotFound:
		return http.StatusNotFound
	case c == errors.ErrConflict:
		return http.StatusConflict
	case c == errors.ErrUnauthorizedCode:
		return http.StatusUnauthorized
	case c >= 10001 && c <= 19999:
		return http.StatusNotFound
	case c >= 20001 && c <= 29999:
		return http.StatusNotFound
	case c >= 30001 && c <= 39999:
		return http.StatusNotFound
	case c >= 40001 && c <= 49999:
		return http.StatusConflict
	case c >= 50001 && c <= 59999:
		return http.StatusNotFound
	case c >= 60001 && c <= 69999:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func parseUnixQuery(v string) (int64, error) {
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid unix timestamp: %s", v)
	}
	return n, nil
}
