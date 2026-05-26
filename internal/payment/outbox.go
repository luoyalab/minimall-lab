package payment

import (
	"google.golang.org/protobuf/encoding/protojson"

	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

func outboxPaymentCreated(p Payment) (kit.OutboxMessage, error) {
	payload, err := protojson.Marshal(&pb.PaymentCreatedEvent{
		PaymentId: p.PaymentID,
		OrderId:   p.OrderID,
		Amount:    p.Amount,
		Status:    p.Status,
	})
	if err != nil {
		return kit.OutboxMessage{}, err
	}
	return kit.OutboxMessage{
		Subject:   events.SubjectOrderEvents,
		EventType: events.TypePaymentCreated,
		Payload:   payload,
	}, nil
}

func outboxPaymentSucceeded(p Payment) (kit.OutboxMessage, error) {
	payload, err := protojson.Marshal(&pb.PaymentSucceededEvent{
		PaymentId: p.PaymentID,
		OrderId:   p.OrderID,
		Amount:    p.Amount,
		Status:    p.Status,
	})
	if err != nil {
		return kit.OutboxMessage{}, err
	}
	return kit.OutboxMessage{
		Subject:   events.SubjectOrderEvents,
		EventType: events.TypePaymentSucceeded,
		Payload:   payload,
	}, nil
}
