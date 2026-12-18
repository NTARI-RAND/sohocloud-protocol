package employment

import (
	"crypto/ed25519"
	"testing"
	"time"

	"github.com/NTARI-RAND/sohocloud-protocol/fees"
)

func TestJobReportRoundTripAndTamper(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	r := JobReport{
		JobID:      "job-1",
		NodeID:     "node-1",
		ExitCode:   0,
		StartedAt:  time.Unix(1_700_000_000, 0),
		FinishedAt: time.Unix(1_700_000_100, 0),
	}
	r.Sign(priv)
	if !r.Verify(pub) {
		t.Fatal("valid report rejected")
	}
	r.ExitCode = 1 // flip success->failure after signing
	if r.Verify(pub) {
		t.Fatal("tampered report verified")
	}
}

func TestAssignmentSignedByCoordinator(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	a := Assignment{
		JobID:     "job-1",
		NodeID:    "node-1",
		Spec:      JobSpec{Workload: "compute", Image: "busybox", Args: []string{"echo", "hi"}},
		Fee:       fees.Terms{ContributorShareBps: 6500, PlatformFeeBps: 3500},
		OfferedAt: time.Unix(1, 0),
	}
	a.Sign(priv)
	if !a.Verify(pub) {
		t.Fatal("valid assignment rejected")
	}
	a.Spec.Image = "malicious" // swap the image after signing
	if a.Verify(pub) {
		t.Fatal("tampered assignment verified")
	}
}

// The resource limits are inside the coordinator's signature (SPEC §4.3), so a
// relay cannot raise or lower them without breaking it.
func TestAssignmentSignsResourceLimits(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	a := Assignment{
		JobID:     "job-1",
		NodeID:    "node-1",
		Spec:      JobSpec{Workload: "compute", Image: "busybox", VCPUs: 2, MemMB: 4096},
		OfferedAt: time.Unix(1, 0),
	}
	a.Sign(priv)
	if !a.Verify(pub) {
		t.Fatal("valid assignment rejected")
	}
	for name, tamper := range map[string]func(*JobSpec){
		"VCPUs": func(s *JobSpec) { s.VCPUs = 64 },
		"MemMB": func(s *JobSpec) { s.MemMB = 262144 },
	} {
		changed := a
		tamper(&changed.Spec)
		if changed.Verify(pub) {
			t.Errorf("assignment with changed %s verified", name)
		}
	}
}

func TestJobSpecCheckLimits(t *testing.T) {
	cases := []struct {
		name string
		spec JobSpec
		ok   bool
	}{
		{"compute with limits", JobSpec{Workload: "compute", VCPUs: 2, MemMB: 4096}, true},
		{"storage with limits", JobSpec{Workload: "storage", VCPUs: 1, MemMB: 512}, true},
		{"print with limits", JobSpec{Workload: "print", PrinterKind: "3d", VCPUs: 1, MemMB: 256}, true},
		{"print without limits", JobSpec{Workload: "print", PrinterKind: "3d"}, false},
		{"compute without cpus", JobSpec{Workload: "compute", MemMB: 4096}, false},
		{"compute without memory", JobSpec{Workload: "compute", VCPUs: 2}, false},
		{"negative cpus", JobSpec{Workload: "compute", VCPUs: -1, MemMB: 4096}, false},
		{"negative memory", JobSpec{Workload: "storage", VCPUs: 1, MemMB: -512}, false},
		{"unnamed workload without limits", JobSpec{}, false},
		{"print with cpus only", JobSpec{Workload: "print", VCPUs: 1}, false},
		{"unknown workload with limits", JobSpec{Workload: "anything", VCPUs: 1, MemMB: 512}, true},
	}
	for _, tc := range cases {
		err := tc.spec.CheckLimits()
		if tc.ok && err != nil {
			t.Errorf("%s: unexpected error %v", tc.name, err)
		}
		if !tc.ok && err != ErrResourceLimits {
			t.Errorf("%s: error = %v, want ErrResourceLimits", tc.name, err)
		}
	}
}

func TestDeclineRoundTrip(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	d := Decline{JobID: "job-1", NodeID: "node-1", Reason: DeclineLocalPolicy, DeclinedAt: time.Unix(1, 0)}
	d.Sign(priv)
	if !d.Verify(pub) {
		t.Fatal("valid decline rejected")
	}
}
