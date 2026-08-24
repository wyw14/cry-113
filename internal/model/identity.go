package model

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Identity struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

func (i Identity) String() string {
	return i.ID.String()
}

func (i Identity) Valid() bool {
	return i.ID != uuid.Nil && !i.CreatedAt.IsZero()
}

type CommandIdentity struct {
	Identity
	TransferID uuid.UUID `json:"transfer_id"`
	Epoch      uint64    `json:"epoch"`
	Target     string    `json:"target"`
}

func NewCommandIdentity(transferID uuid.UUID, epoch uint64, target string, now time.Time) (CommandIdentity, error) {
	if transferID == uuid.Nil {
		return CommandIdentity{}, errors.New("transfer identity is required")
	}
	if epoch == 0 {
		return CommandIdentity{}, errors.New("command epoch must be positive")
	}
	target = strings.TrimSpace(target)
	if target == "" {
		return CommandIdentity{}, errors.New("command target is required")
	}
	id := uuid.NewSHA1(transferID, []byte(fmt.Sprintf("%d:%s", epoch, target)))
	return CommandIdentity{Identity: Identity{ID: id, CreatedAt: now.UTC()}, TransferID: transferID, Epoch: epoch, Target: target}, nil
}

func (c CommandIdentity) StableKey() string {
	return c.TransferID.String() + ":" + c.Target + ":" + fmt.Sprintf("%d", c.Epoch)
}
