package vehicle_test

import (
	"testing"

	carserver "github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/carserver"
	"google.golang.org/protobuf/proto"
)

// TestManualPreconditioningActionEncoding round-trips the
// ManualPreconditioningAction through the protobuf wire format and pins the
// field numbers. The shape (field 731429 on VehicleAction, start=1/stop=2 on
// the action) is sourced from Teslemetry/tesla-protocol 6.3.2
// proto/command/car_server.proto @ 073fccaf, where it is marked UNCONFIRMED;
// if Tesla confirms different numbers, this test is the place to update.
func TestManualPreconditioningActionEncoding(t *testing.T) {
	vehicleActionField := (&carserver.VehicleAction{}).ProtoReflect().Descriptor().Fields().ByName("manualPreconditioningAction")
	if vehicleActionField == nil {
		t.Fatal("VehicleAction has no manualPreconditioningAction field")
	}
	if vehicleActionField.Number() != 731429 {
		t.Errorf("manualPreconditioningAction field number = %d, want 731429", vehicleActionField.Number())
	}

	msgDescriptor := (&carserver.ManualPreconditioningAction{}).ProtoReflect().Descriptor()
	msgField := msgDescriptor.Fields().ByName("start")
	if msgField == nil || msgField.Number() != 1 {
		t.Errorf("ManualPreconditioningAction.start field = %v, want number 1", msgField)
	}
	msgField = msgDescriptor.Fields().ByName("stop")
	if msgField == nil || msgField.Number() != 2 {
		t.Errorf("ManualPreconditioningAction.stop field = %v, want number 2", msgField)
	}

	for _, tc := range []struct {
		name   string
		action *carserver.ManualPreconditioningAction
		check  func(*carserver.ManualPreconditioningAction) bool
	}{
		{
			name:   "start",
			action: &carserver.ManualPreconditioningAction{ManualPreconditioningAction: &carserver.ManualPreconditioningAction_Start{Start: &carserver.Void{}}},
			check:  func(m *carserver.ManualPreconditioningAction) bool { return m.GetStart() != nil && m.GetStop() == nil },
		},
		{
			name:   "stop",
			action: &carserver.ManualPreconditioningAction{ManualPreconditioningAction: &carserver.ManualPreconditioningAction_Stop{Stop: &carserver.Void{}}},
			check:  func(m *carserver.ManualPreconditioningAction) bool { return m.GetStop() != nil && m.GetStart() == nil },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wrapped := &carserver.VehicleAction{
				VehicleActionMsg: &carserver.VehicleAction_ManualPreconditioningAction{
					ManualPreconditioningAction: tc.action,
				},
			}
			bytes, err := proto.Marshal(wrapped)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var decoded carserver.VehicleAction
			if err := proto.Unmarshal(bytes, &decoded); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			got := decoded.GetManualPreconditioningAction()
			if got == nil {
				t.Fatal("decoded VehicleAction has no ManualPreconditioningAction")
			}
			if !tc.check(got) {
				t.Errorf("decoded action = %v, want %s set", got, tc.name)
			}
		})
	}
}
