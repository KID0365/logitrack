package model

import "testing"

func TestCanTransitionOrderStatus(t *testing.T) {
	tests := []struct {
		name          string
		currentStatus string
		nextStatus    string
		want          bool
	}{
		{
			name:          "CREATED to PICKED_UP",
			currentStatus: StatusCreated,
			nextStatus:    StatusPickedUp,
			want:          true,
		},
		{
			name:          "CREATED to CANCELLED",
			currentStatus: StatusCreated,
			nextStatus:    StatusCancelled,
			want:          true,
		},
		{
			name:          "PICKED_UP to IN_TRANSIT",
			currentStatus: StatusPickedUp,
			nextStatus:    StatusInTransit,
			want:          true,
		},
		{
			name:          "PICKED_UP to CANCELLED",
			currentStatus: StatusPickedUp,
			nextStatus:    StatusCancelled,
			want:          true,
		},
		{
			name:          "IN_TRANSIT to AT_STATION",
			currentStatus: StatusInTransit,
			nextStatus:    StatusAtStation,
			want:          true,
		},
		{
			name:          "AT_STATION to OUT_FOR_DELIVERY",
			currentStatus: StatusAtStation,
			nextStatus:    StatusOutDelivery,
			want:          true,
		},
		{
			name:          "OUT_FOR_DELIVERY to DELIVERED",
			currentStatus: StatusOutDelivery,
			nextStatus:    StatusDelivered,
			want:          true,
		},
		{
			name:          "CREATED cannot skip to DELIVERED",
			currentStatus: StatusCreated,
			nextStatus:    StatusDelivered,
			want:          false,
		},
		{
			name:          "IN_TRANSIT cannot be cancelled",
			currentStatus: StatusInTransit,
			nextStatus:    StatusCancelled,
			want:          false,
		},
		{
			name:          "DELIVERED is terminal",
			currentStatus: StatusDelivered,
			nextStatus:    StatusCancelled,
			want:          false,
		},
		{
			name:          "CANCELLED is terminal",
			currentStatus: StatusCancelled,
			nextStatus:    StatusCreated,
			want:          false,
		},
		{
			name:          "same status cannot transition",
			currentStatus: StatusPickedUp,
			nextStatus:    StatusPickedUp,
			want:          false,
		},
		{
			name:          "unknown current status",
			currentStatus: "UNKNOWN",
			nextStatus:    StatusCreated,
			want:          false,
		},
		{
			name:          "unknown next status",
			currentStatus: StatusCreated,
			nextStatus:    "UNKNOWN",
			want:          false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanTransitionOrderStatus(
				tt.currentStatus,
				tt.nextStatus,
			)
			if got != tt.want {
				t.Fatalf(
					"CanTransitionOrderStatus(%q, %q) = %v, want %v",
					tt.currentStatus,
					tt.nextStatus,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestIsValidOrderStatus(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   bool
	}{
		{name: "CREATED", status: StatusCreated, want: true},
		{name: "PICKED_UP", status: StatusPickedUp, want: true},
		{name: "IN_TRANSIT", status: StatusInTransit, want: true},
		{name: "AT_STATION", status: StatusAtStation, want: true},
		{
			name:   "OUT_FOR_DELIVERY",
			status: StatusOutDelivery,
			want:   true,
		},
		{name: "DELIVERED", status: StatusDelivered, want: true},
		{name: "CANCELLED", status: StatusCancelled, want: true},
		{name: "unknown status", status: "UNKNOWN", want: false},
		{name: "empty status", status: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidOrderStatus(tt.status); got != tt.want {
				t.Fatalf(
					"IsValidOrderStatus(%q) = %v, want %v",
					tt.status,
					got,
					tt.want,
				)
			}
		})
	}
}
