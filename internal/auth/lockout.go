package auth

import (
	"time"

	"github.com/auradns/auradns/internal/db"
)

const (
	MaxAttempts     = 3
	LockoutDuration = 24 * time.Hour
)

type Lockout struct {
	store *db.Store
}

func NewLockout(store *db.Store) *Lockout {
	return &Lockout{store: store}
}

type LockoutStatus struct {
	Locked      bool
	LockedUntil *time.Time
	AttemptsLeft int
}

func (l *Lockout) Check(ip string) (LockoutStatus, error) {
	locked, until, err := l.store.IsIPLocked(ip)
	if err != nil {
		return LockoutStatus{}, err
	}
	if locked {
		return LockoutStatus{Locked: true, LockedUntil: until}, nil
	}
	return LockoutStatus{}, nil
}

func (l *Lockout) RecordFailure(ip string) (LockoutStatus, error) {
	locked, attemptsLeft, until, err := l.store.RecordAuthFailure(ip, MaxAttempts, LockoutDuration)
	if err != nil {
		return LockoutStatus{}, err
	}
	return LockoutStatus{
		Locked:       locked,
		LockedUntil:  until,
		AttemptsLeft: attemptsLeft,
	}, nil
}

func (l *Lockout) Reset(ip string) error {
	return l.store.ResetAuthFailures(ip)
}
