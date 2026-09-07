package cmd

import (
	"context"

	"github.com/timurzdev/mentorship-test-task/internal/deps"
	"github.com/timurzdev/mentorship-test-task/pkg/sender"
)

type Notifier struct {
	repo   NotifierRepository
	sender *sender.Sender
	logger deps.Logger
}

func (n *Notifier) Run(ctx context.Context)
