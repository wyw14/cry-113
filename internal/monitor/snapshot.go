package monitor

import (
	"time"

	"github.com/wyw14/lngberth/internal/berth"
	"github.com/wyw14/lngberth/internal/esd"
	"github.com/wyw14/lngberth/internal/model"
	"github.com/wyw14/lngberth/internal/vapor"
)

type Snapshot struct {
	Berths      []berth.State          `json:"berths"`
	Transfers   []model.Transfer       `json:"transfers"`
	Tanks       []model.TankSnapshot   `json:"tanks"`
	Vapor       vapor.CapacitySnapshot `json:"vapor"`
	ESD         esd.Status             `json:"esd"`
	GeneratedAt time.Time              `json:"generated_at"`
}

func (s Snapshot) ActiveTransfers() int {
	count := 0
	for _, transfer := range s.Transfers {
		if transfer.Active() {
			count++
		}
	}
	return count
}

func (s Snapshot) UnsafeTanks(limit float64) []string {
	result := make([]string, 0)
	for _, tank := range s.Tanks {
		if tank.Pressure.Valid && !tank.SafePressure(limit) {
			result = append(result, tank.ID)
		}
	}
	return result
}
