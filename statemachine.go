package main

import "time"

type operatingState string

const (
	stateNotReady            operatingState = "NOT_READY"
	stateInit                operatingState = "INIT"
	stateLimited             operatingState = "LIMITED"
	stateUnlimitedControlled operatingState = "UNLIMITED_CONTROLLED"
	stateFailsafe            operatingState = "FAILSAFE"
	stateUnlimitedAutonomous operatingState = "UNLIMITED_AUTONOMOUS"
)

const (
	protocolHeartbeatTimeout = 120 * time.Second
	protocolInitTimeout      = 120 * time.Second
	protocolRecoveryWindow   = 60 * time.Second
	protocolFailsafeMinimum  = 2 * time.Hour
	protocolFailsafeMaximum  = 24 * time.Hour
)

type limitStateMachine struct {
	state             operatingState
	stateSince        time.Time
	lastHeartbeat     time.Time
	recoveryHeartbeat time.Time
	limitExpires      time.Time
	failsafeDuration  time.Duration
}

func newLimitStateMachine(now time.Time, failsafeDuration time.Duration) *limitStateMachine {
	if failsafeDuration < protocolFailsafeMinimum {
		failsafeDuration = protocolFailsafeMinimum
	}
	if failsafeDuration > protocolFailsafeMaximum {
		failsafeDuration = protocolFailsafeMaximum
	}

	return &limitStateMachine{
		state:            stateInit,
		stateSince:       now,
		failsafeDuration: failsafeDuration,
	}
}

func (m *limitStateMachine) transition(next operatingState, now time.Time) {
	if m.state == next {
		return
	}

	m.state = next
	m.stateSince = now

	if next != stateLimited {
		m.limitExpires = time.Time{}
	}

	if next != stateUnlimitedAutonomous {
		m.recoveryHeartbeat = time.Time{}
	}
}

func (m *limitStateMachine) heartbeatValid(now time.Time) bool {
	return !m.lastHeartbeat.IsZero() &&
		!now.Before(m.lastHeartbeat) &&
		now.Sub(m.lastHeartbeat) < protocolHeartbeatTimeout
}

func (m *limitStateMachine) tick(now time.Time) {
	switch m.state {
	case stateInit:
		if !now.Before(m.stateSince.Add(protocolInitTimeout)) {
			m.transition(stateUnlimitedAutonomous, now)
		}

	case stateFailsafe:
		if !now.Before(m.stateSince.Add(m.failsafeDuration)) {
			m.transition(stateUnlimitedAutonomous, now)
		}

	case stateLimited, stateUnlimitedControlled:
		if !m.heartbeatValid(now) {
			m.transition(stateFailsafe, now)
			return
		}

		if m.state == stateLimited &&
			!m.limitExpires.IsZero() &&
			!now.Before(m.limitExpires) {
			m.transition(stateUnlimitedControlled, now)
		}
	}
}

func (m *limitStateMachine) heartbeat(now time.Time) {
	if !m.lastHeartbeat.IsZero() &&
		now.Before(m.lastHeartbeat) {
		return
	}

	m.tick(now)
	m.lastHeartbeat = now

	switch m.state {
	case stateInit, stateFailsafe, stateUnlimitedAutonomous:
		if m.recoveryHeartbeat.IsZero() {
			m.recoveryHeartbeat = now
		}
	}
}

func (m *limitStateMachine) recoveryWindowValid(now time.Time) bool {
	return m.heartbeatValid(now) &&
		!m.recoveryHeartbeat.IsZero() &&
		now.Sub(m.lastHeartbeat) <= protocolRecoveryWindow
}

func (m *limitStateMachine) canEvaluateLimit(now time.Time) bool {
	m.tick(now)

	switch m.state {
	case stateLimited, stateUnlimitedControlled:
		return m.heartbeatValid(now)

	case stateInit, stateFailsafe, stateUnlimitedAutonomous:
		return m.recoveryWindowValid(now)

	default:
		return false
	}
}

func (m *limitStateMachine) applyLimit(
	now time.Time,
	active bool,
	accepted bool,
	duration time.Duration,
) bool {
	if duration < 0 || !m.canEvaluateLimit(now) {
		return false
	}

	if !accepted {
		switch m.state {
		case stateInit, stateFailsafe, stateUnlimitedAutonomous:
			m.transition(stateUnlimitedControlled, now)
		}
		return false
	}

	if !active {
		m.transition(stateUnlimitedControlled, now)
		return true
	}

	m.transition(stateLimited, now)

	m.limitExpires = time.Time{}
	if duration > 0 {
		m.limitExpires = now.Add(duration)
	}

	return true
}
