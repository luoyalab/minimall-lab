package order

import (
	"google.golang.org/protobuf/encoding/protojson"

	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

func outboxOrderCreated(o Order, items []OrderItem) (kit.OutboxMessage, error) {
	ev := &pb.OrderCreatedEvent{
		OrderId: o.OrderID,
		UserId:  o.UserID,
		Amount:  o.Amount,
		Status:  o.Status,
	}
	for _, it := range items {
		ev.Items = append(ev.Items, &pb.OrderCreatedItem{
			ProductId: it.ProductID,
			Quantity:  int32(it.Quantity),
			Price:     it.Price,
		})
	}
	payload, err := protojson.Marshal(ev)
	if err != nil {
		return kit.OutboxMessage{}, err
	}
	return kit.OutboxMessage{
		Subject:   events.SubjectOrderEvents,
		EventType: events.TypeOrderCreated,
		Payload:   payload,
	}, nil
}
