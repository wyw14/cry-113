package transfer

import (
	"errors"

	"github.com/wyw14/lngberth/internal/arm"
	"github.com/wyw14/lngberth/internal/model"
	"github.com/wyw14/lngberth/internal/vapor"
)

type Starter struct {
	reservations *vapor.Reservations
	arms         *arm.Controller
	receipts     *arm.ReceiptBook
}

func NewStarter(reservations *vapor.Reservations, arms *arm.Controller, receipts *arm.ReceiptBook) (*Starter, error) {
	if reservations == nil || arms == nil || receipts == nil {
		return nil, errors.New("transfer starter dependencies are required")
	}
	return &Starter{reservations: reservations, arms: arms, receipts: receipts}, nil
}

func (s *Starter) Start(transfer model.Transfer, armID string) (model.Transfer, error) {
	reservation, err := s.reservations.Reserve(transfer.ID, transfer.RequestedRate)
	if err != nil {
		return transfer.Stop(err.Error(), transfer.UpdatedAt), err
	}
	receipt, connectErr := s.arms.Connect(transfer.ID, armID, transfer.TankID)
	s.receipts.RecordConnection(receipt)
	if connectErr != nil {
		releaseErr := s.reservations.ReleaseRejected(reservation.ID, transfer.ID)
		if releaseErr != nil {
			return transfer.Stop(releaseErr.Error(), receipt.At), errors.Join(connectErr, releaseErr)
		}
		return transfer.Stop(connectErr.Error(), receipt.At), connectErr
	}
	transfer.ReservedVapor = reservation.Amount
	connected, err := transfer.Advance(model.TransferConnected, receipt.At)
	if err != nil {
		_ = s.reservations.ReleaseFailed(reservation.ID, transfer.ID)
		return transfer.Stop(err.Error(), receipt.At), err
	}
	return connected, nil
}
