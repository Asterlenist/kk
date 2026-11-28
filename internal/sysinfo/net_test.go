package sysinfo

import "testing"

func TestParseProcNetTCP(t *testing.T) {
	data := []byte(`  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:0019 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 12345
   1: 0100007F:1F90 0100007F:D431 01 00000000:00000000 00:00000000 00000000  1000        0 12346
   2: 00000000:0050 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 12347
`)
	listeners, err := parseProcNet(data, "tcp", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(listeners) != 2 {
		t.Fatalf("got %d listeners, want 2: %+v", len(listeners), listeners)
	}
	if listeners[0].Address != "127.0.0.1" || listeners[0].Port != 25 {
		t.Errorf("first listener = %+v, want 127.0.0.1:25", listeners[0])
	}
	if listeners[1].Address != "0.0.0.0" || listeners[1].Port != 80 {
		t.Errorf("second listener = %+v, want 0.0.0.0:80", listeners[1])
	}
}

func TestParseProcNetUDP(t *testing.T) {
	data := []byte(`  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 00000000:0035 00000000:0000 07 00000000:00000000 00:00000000 00000000     0        0 1
   1: 0100007F:C350 0100007F:0035 01 00000000:00000000 00:00000000 00000000  1000        0 2
`)
	listeners, err := parseProcNet(data, "udp", false, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(listeners) != 1 {
		t.Fatalf("got %d listeners, want 1: %+v", len(listeners), listeners)
	}
	if listeners[0].Port != 53 {
		t.Errorf("listener = %+v, want port 53", listeners[0])
	}
}

func TestParseProcNetIPv6(t *testing.T) {
	data := []byte(`  sl  local_address                         remote_address                        st
   0: 00000000000000000000000001000000:0016 00000000000000000000000000000000:0000 0A
`)
	listeners, err := parseProcNet(data, "tcp6", true, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(listeners) != 1 {
		t.Fatalf("got %d listeners, want 1: %+v", len(listeners), listeners)
	}
	if listeners[0].Address != "::1" || listeners[0].Port != 22 {
		t.Errorf("listener = %+v, want [::1]:22", listeners[0])
	}
}
