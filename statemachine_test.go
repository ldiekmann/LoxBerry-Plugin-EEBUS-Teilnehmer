package main

import (
	"testing"
	"time"
)

func TestStateMachineLifecycle(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	checkState := func(want operatingState) {
		t.Helper()
		if m.state != want {
			t.Fatalf("state = %s, want %s", m.state, want)
		}
	}

	checkState(stateInit)

	if m.applyLimit(now, true, true, 0) {
		t.Fatal("limit accepted without heartbeat")
	}

	m.heartbeat(now.Add(time.Second))
	checkState(stateInit)

	if !m.applyLimit(now.Add(2*time.Second), true, true, 0) {
		t.Fatal("valid limit rejected")
	}

	checkState(stateLimited)

	m.tick(now.Add(120 * time.Second))
	checkState(stateLimited)

	m.tick(now.Add(121 * time.Second))
	checkState(stateFailsafe)

	m.heartbeat(now.Add(122 * time.Second))
	checkState(stateFailsafe)

	if !m.applyLimit(now.Add(123*time.Second), false, true, 0) {
		t.Fatal("valid release rejected")
	}

	checkState(stateUnlimitedControlled)

	m.tick(now.Add(242 * time.Second))
	checkState(stateFailsafe)
}

func TestStateMachineLimitExpiry(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	m.heartbeat(now)

	if !m.applyLimit(now, true, true, 30*time.Second) {
		t.Fatal("valid limit rejected")
	}

	m.tick(now.Add(29 * time.Second))

	if m.state != stateLimited {
		t.Fatal("limit expired too early")
	}

	m.tick(now.Add(30 * time.Second))

	if m.state != stateUnlimitedControlled {
		t.Fatalf("unexpected state after expiry: %s", m.state)
	}
}

func TestStateMachineRecoveryWindow(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	m.heartbeat(now)

	if m.applyLimit(now.Add(61*time.Second), true, true, 0) {
		t.Fatal("limit accepted outside recovery window")
	}

	m.heartbeat(now.Add(62 * time.Second))

	if !m.applyLimit(now.Add(63*time.Second), true, true, 0) {
		t.Fatal("limit rejected after renewed heartbeat")
	}

	if m.state != stateLimited {
		t.Fatalf("unexpected state: %s", m.state)
	}
}

func TestStateMachineIndependentDirections(t *testing.T) {
	now := time.Now()

	lpc := newLimitStateMachine(now, 2*time.Hour)
	lpp := newLimitStateMachine(now, 2*time.Hour)

	lpc.heartbeat(now)
	lpp.heartbeat(now)

	if !lpc.applyLimit(now, true, true, 0) {
		t.Fatal("LPC limit rejected")
	}

	if lpc.state != stateLimited || lpp.state != stateInit {
		t.Fatal("state machines are not independent")
	}
}

func TestStateMachineRejectedLimit(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	m.heartbeat(now)

	if m.applyLimit(now, true, false, 0) {
		t.Fatal("invalid limit accepted")
	}

	if m.state != stateUnlimitedControlled {
		t.Fatalf("unexpected state: %s", m.state)
	}

	if !m.applyLimit(now, true, true, time.Minute) {
		t.Fatal("valid limit rejected")
	}

	expires := m.limitExpires

	if m.applyLimit(now.Add(time.Second), true, false, 0) {
		t.Fatal("invalid replacement accepted")
	}

	if m.state != stateLimited || !m.limitExpires.Equal(expires) {
		t.Fatal("rejected replacement changed existing limit")
	}
}

func TestStateMachineHeartbeatPriority(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	m.heartbeat(now)

	if !m.applyLimit(now, true, true, 120*time.Second) {
		t.Fatal("valid limit rejected")
	}

	m.tick(now.Add(120 * time.Second))

	if m.state != stateFailsafe {
		t.Fatalf("unexpected state: %s", m.state)
	}

	if !m.limitExpires.IsZero() {
		t.Fatal("old limit expiry retained")
	}

	m.heartbeat(now.Add(121 * time.Second))

	if m.state != stateFailsafe {
		t.Fatal("heartbeat alone restored controlled operation")
	}
}

func TestStateMachineInitTimeout(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	m.tick(now.Add(119 * time.Second))

	if m.state != stateInit {
		t.Fatal("INIT ended too early")
	}

	m.tick(now.Add(120 * time.Second))

	if m.state != stateUnlimitedAutonomous {
		t.Fatalf("unexpected state: %s", m.state)
	}
}

func TestStateMachineFailsafeDuration(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	m.heartbeat(now)

	if !m.applyLimit(now, true, true, 0) {
		t.Fatal("valid limit rejected")
	}

	failsafeStart := now.Add(120 * time.Second)
	m.tick(failsafeStart)

	if m.state != stateFailsafe {
		t.Fatal("FAILSAFE not entered")
	}

	m.tick(failsafeStart.Add(2*time.Hour - time.Second))

	if m.state != stateFailsafe {
		t.Fatal("FAILSAFE ended too early")
	}

	m.tick(failsafeStart.Add(2 * time.Hour))

	if m.state != stateUnlimitedAutonomous {
		t.Fatalf("unexpected state: %s", m.state)
	}
}

func TestStateMachineAutonomousRecovery(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	autonomousStart := now.Add(120 * time.Second)
	m.tick(autonomousStart)

	if m.applyLimit(autonomousStart, true, true, 0) {
		t.Fatal("limit accepted without heartbeat")
	}

	m.heartbeat(autonomousStart.Add(time.Second))

	if m.state != stateUnlimitedAutonomous {
		t.Fatal("heartbeat alone changed state")
	}

	if !m.applyLimit(autonomousStart.Add(2*time.Second), true, true, 0) {
		t.Fatal("valid recovery limit rejected")
	}

	if m.state != stateLimited {
		t.Fatalf("unexpected state: %s", m.state)
	}
}

func TestStateMachineFailsafeHeartbeatOnly(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	m.heartbeat(now)

	if !m.applyLimit(now, true, true, 0) {
		t.Fatal("valid limit rejected")
	}

	m.tick(now.Add(120 * time.Second))
	m.heartbeat(now.Add(121 * time.Second))
	m.tick(now.Add(241 * time.Second))

	if m.state != stateFailsafe {
		t.Fatal("FAILSAFE ended without limit write")
	}
}

func TestStateMachineInitBoundaryRecovery(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	m.heartbeat(now.Add(115 * time.Second))
	m.tick(now.Add(120 * time.Second))

	if m.state != stateUnlimitedAutonomous {
		t.Fatal("autonomous state not entered")
	}

	if !m.applyLimit(now.Add(125*time.Second), true, true, 0) {
		t.Fatal("recovery window lost during INIT transition")
	}

	if m.state != stateLimited {
		t.Fatalf("unexpected state: %s", m.state)
	}
}

func TestStateMachineFailsafeBoundaryRecovery(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	m.heartbeat(now)

	if !m.applyLimit(now, true, true, 0) {
		t.Fatal("initial limit rejected")
	}

	failsafeStart := now.Add(120 * time.Second)
	m.tick(failsafeStart)

	deadline := failsafeStart.Add(2 * time.Hour)

	m.heartbeat(deadline.Add(-5 * time.Second))
	m.tick(deadline)

	if m.state != stateUnlimitedAutonomous {
		t.Fatal("autonomous state not entered")
	}

	if !m.applyLimit(deadline.Add(5*time.Second), true, true, 0) {
		t.Fatal("recovery window lost during FAILSAFE transition")
	}

	if m.state != stateLimited {
		t.Fatalf("unexpected state: %s", m.state)
	}
}

func TestStateMachineRecoveryExactBoundary(t *testing.T) {
	now := time.Now()
	m := newLimitStateMachine(now, 2*time.Hour)

	m.heartbeat(now)

	if !m.applyLimit(now.Add(60*time.Second), true, true, 0) {
		t.Fatal("limit rejected at recovery boundary")
	}
}

func TestStateMachineFailsafeDurationBounds(t *testing.T) {
	now := time.Now()

	tests := []struct {
		input time.Duration
		want  time.Duration
	}{
		{0, 2 * time.Hour},
		{time.Hour, 2 * time.Hour},
		{2 * time.Hour, 2 * time.Hour},
		{12 * time.Hour, 12 * time.Hour},
		{24 * time.Hour, 24 * time.Hour},
		{25 * time.Hour, 24 * time.Hour},
	}

	for _, tt := range tests {
		m := newLimitStateMachine(now, tt.input)

		if m.failsafeDuration != tt.want {
			t.Errorf("duration %s: got %s, want %s",
				tt.input, m.failsafeDuration, tt.want)
		}
	}
}
