package monitor

import (
	"errors"
	"time"

	"github.com/wyw14/lngberth/internal/berth"
	"github.com/wyw14/lngberth/internal/esd"
	"github.com/wyw14/lngberth/internal/model"
	"github.com/wyw14/lngberth/internal/vapor"
)

type BerthSource interface{ All() []berth.State }
type TransferSource interface{ Snapshot() []model.Transfer }
type TankSource interface{ All() []model.TankSnapshot }
type VaporSource interface{ Snapshot() vapor.CapacitySnapshot }
type ESDSource interface{ Snapshot() esd.Status }

type Service struct {
	berths    BerthSource
	transfers TransferSource
	tanks     TankSource
	vapor     VaporSource
	esd       ESDSource
}

func NewService(berths BerthSource, transfers TransferSource, tanks TankSource, vaporSource VaporSource, esdSource ESDSource) (*Service, error) {
	if berths == nil || transfers == nil || tanks == nil || vaporSource == nil || esdSource == nil {
		return nil, errors.New("monitor sources are required")
	}
	return &Service{berths: berths, transfers: transfers, tanks: tanks, vapor: vaporSource, esd: esdSource}, nil
}

func (s *Service) Snapshot() Snapshot {
	return Snapshot{Berths: s.berths.All(), Transfers: s.transfers.Snapshot(), Tanks: s.tanks.All(), Vapor: s.vapor.Snapshot(), ESD: s.esd.Snapshot(), GeneratedAt: time.Now().UTC()}
}
