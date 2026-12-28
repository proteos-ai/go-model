package conversationmodel

import "testing"

// The provider detects when it is named and when nothing is: a caller that
// knows no choice must get what it got before. Any other value is somebody
// else's detection, or none.
func TestTheProviderDetectsUnlessAnotherWayIsNamed(t *testing.T) {
	for detection, want := range map[MachineDetection]bool{
		"": true, MachineDetectionProvider: true, MachineDetectionOff: false, "model": false,
	} {
		if got := detection.IsByProvider(); got != want {
			t.Errorf("%q: by provider = %v, want %v", detection, got, want)
		}
	}
}
