// Copyright © 2017 VMware, Inc. All Rights Reserved.
// SPDX-License-Identifier: BSD-2-Clause
package nfs

import (
	"errors"
	"fmt"
	"net"
	"os"
	"sync"
	"testing"
)

func listenAndServe(t *testing.T, port int) (*net.TCPListener, *sync.WaitGroup, error) {

	addr, err := net.ResolveTCPAddr("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return nil, nil, err
	}
	wg := &sync.WaitGroup{}

	wg.Add(1)
	go func() {
		l.Accept()
		t.Logf("Accepted conn")
		l.Accept()
		t.Logf("Accepted conn")
		wg.Done()
	}()

	return l, wg, nil
}

// test we can bind without colliding
func TestDialService(t *testing.T) {
	listener, wg, err := listenAndServe(t, 6666)
	if err != nil {
		t.Logf("error starting listener: %s", err.Error())
		t.Fail()
		return
	}
	defer listener.Close()

	_, err = dialService("127.0.0.1", 6666)
	if err != nil {
		t.Logf("error dialing: %s", err.Error())
		t.FailNow()
	}

	_, err = dialService("127.0.0.1", 6666)
	if err != nil {
		t.Logf("error dialing: %s", err.Error())
		t.FailNow()
	}

	wg.Wait()
}

func TestNFS3Error(t *testing.T) {
	for _, code := range []uint32{NFS3ErrPerm, NFS3ErrAcces} {
		err := NFS3Error(code)
		if !os.IsPermission(err) || !errors.Is(err, os.ErrPermission) {
			t.Fatalf("code %d: got %v, want os.ErrPermission", code, err)
		}
	}
	wrapped := fmt.Errorf("readdir: %w", NFS3Error(NFS3ErrNotEmpty))
	if !errors.Is(wrapped, NFS3Error(NFS3ErrNotEmpty)) {
		t.Fatalf("expected wrapped NFS3ErrNotEmpty to match via errors.Is")
	}
	if errors.Is(wrapped, NFS3Error(NFS3ErrStale)) {
		t.Fatalf("unexpected match between different NFS3 error codes")
	}
}
