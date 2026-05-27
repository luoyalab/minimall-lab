package cdc

import (
	"context"
	"log/slog"

	"github.com/go-mysql-org/go-mysql/canal"
	"github.com/go-mysql-org/go-mysql/mysql"
	"github.com/go-mysql-org/go-mysql/replication"
	"github.com/go-mysql-org/go-mysql/schema"

	"minimall-lab/internal/analytics"
)

type Handler struct {
	canal.DummyEventHandler
	writer     analytics.CDCWriter
	checkpoint *CheckpointStore
	metrics    *Metrics
	logger     *slog.Logger
	stream     string
}

func NewHandler(writer analytics.CDCWriter, checkpoint *CheckpointStore, metrics *Metrics, logger *slog.Logger, stream string) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{writer: writer, checkpoint: checkpoint, metrics: metrics, logger: logger, stream: stream}
}

func (h *Handler) OnRow(e *canal.RowsEvent) error {
	table := e.Table.Schema + "." + e.Table.Name
	ctx := context.Background()
	switch e.Action {
	case canal.InsertAction:
		for _, row := range e.Rows {
			if err := h.applyRow(ctx, table, e.Table, row, "insert"); err != nil {
				return err
			}
		}
	case canal.UpdateAction:
		for i := 0; i < len(e.Rows); i += 2 {
			if i+1 >= len(e.Rows) {
				break
			}
			if err := h.applyRow(ctx, table, e.Table, e.Rows[i+1], "update"); err != nil {
				return err
			}
		}
	case canal.DeleteAction:
		for _, row := range e.Rows {
			if err := h.deleteRow(ctx, table, e.Table, row); err != nil {
				return err
			}
		}
	}
	return nil
}

func (h *Handler) applyRow(ctx context.Context, table string, meta *schema.Table, row []interface{}, action string) error {
	var err error
	switch table {
	case "order_db.orders":
		err = h.applyOrder(ctx, meta, row)
	case "order_db.order_items":
		err = h.applyOrderItem(ctx, meta, row)
	case "payment_db.payments":
		err = h.applyPayment(ctx, meta, row)
	default:
		return nil
	}
	if err != nil {
		return err
	}
	h.metrics.RecordRow(table, action)
	return nil
}

func (h *Handler) deleteRow(ctx context.Context, table string, meta *schema.Table, row []interface{}) error {
	var err error
	switch table {
	case "order_db.orders":
		err = h.writer.DeleteOrderFromCDC(ctx, cellString(row, colIndex(meta, "order_id")))
	case "order_db.order_items":
		err = h.writer.DeleteOrderItemFromCDC(ctx,
			cellString(row, colIndex(meta, "order_id")),
			cellString(row, colIndex(meta, "product_id")))
	default:
		return nil
	}
	if err != nil {
		return err
	}
	h.metrics.RecordRow(table, "delete")
	return nil
}

func (h *Handler) applyOrder(ctx context.Context, meta *schema.Table, row []interface{}) error {
	return h.writer.UpsertOrderFromCDC(ctx,
		cellString(row, colIndex(meta, "order_id")),
		cellString(row, colIndex(meta, "user_id")),
		cellString(row, colIndex(meta, "status")),
		cellInt64(row, colIndex(meta, "amount")),
		cellTime(row, colIndex(meta, "created_at")),
	)
}

func (h *Handler) applyOrderItem(ctx context.Context, meta *schema.Table, row []interface{}) error {
	return h.writer.UpsertOrderItemFromCDC(ctx,
		cellString(row, colIndex(meta, "order_id")),
		cellString(row, colIndex(meta, "product_id")),
		cellInt(row, colIndex(meta, "quantity")),
		cellInt64(row, colIndex(meta, "price")),
		cellTime(row, colIndex(meta, "created_at")),
	)
}

func (h *Handler) applyPayment(ctx context.Context, meta *schema.Table, row []interface{}) error {
	return h.writer.ApplyPaymentFromCDC(ctx,
		cellString(row, colIndex(meta, "payment_id")),
		cellString(row, colIndex(meta, "order_id")),
		cellString(row, colIndex(meta, "status")),
		cellInt64(row, colIndex(meta, "amount")),
		cellTime(row, colIndex(meta, "created_at")),
	)
}

func (h *Handler) OnPosSynced(_ *replication.EventHeader, pos mysql.Position, _ mysql.GTIDSet, _ bool) error {
	h.metrics.SetPosition(h.stream, pos.Pos)
	return h.checkpoint.Save(context.Background(), pos)
}

func (h *Handler) String() string { return "minimall-cdc-handler" }
