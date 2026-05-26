package order

import (
	"google.golang.org/protobuf/encoding/protojson"

	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

func outboxOrderCreated(o Order) (kit.OutboxMessage, error) {
	payload, err := protojson.Marshal(&pb.OrderCreatedEvent{
		OrderId: o.OrderID,
		UserId:  o.UserID,
		Amount:  o.Amount,
		Status:  o.Status,
	})
	if err != nil {
		return kit.OutboxMessage{}, err
	}
	return kit.OutboxMessage{
		Subject:   events.SubjectOrderEvents,
		EventType: events.TypeOrderCreated,
		Payload:   payload,
	}, nil
}
