//go:build !darwin

package agent

import (
	"context"
	"errors"

	"github.com/ArturParanayba/mirante/internal/model"
)

type meetingWatch struct{}

func (m *meetingWatch) read(context.Context) *model.Meeting { return nil }

func (m *meetingWatch) act(context.Context, string) (string, error) {
	return "", errors.New("controle de reunião só funciona no Mac")
}
