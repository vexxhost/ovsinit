package appctl

import (
	"context"
	"net"
	"path/filepath"
	"testing"

	"github.com/cenkalti/rpc2"
	"github.com/cenkalti/rpc2/jsonrpc"
	"github.com/stretchr/testify/require"
)

func TestClientExitArgs(t *testing.T) {
	tests := []struct {
		name         string
		binary       string
		expectedArgs []string
	}{
		{
			name:         "ovn-controller uses --restart to skip chassis cleanup",
			binary:       "ovn-controller",
			expectedArgs: []string{"--restart"},
		},
		{
			name:         "ovs-vswitchd exits without extra args",
			binary:       "ovs-vswitchd",
			expectedArgs: []string{},
		},
		{
			name:         "ovsdb-server exits without extra args",
			binary:       "ovsdb-server",
			expectedArgs: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sockPath := filepath.Join(t.TempDir(), tt.binary+".ctl")
			ln, err := net.Listen("unix", sockPath)
			require.NoError(t, err)
			defer func() {
				_ = ln.Close()
			}()

			gotArgsCh := make(chan []string, 1)
			srv := rpc2.NewServer()
			srv.Handle("exit", func(_ *rpc2.Client, args *[]string, reply *string) error {
				gotArgsCh <- append([]string{}, (*args)...)
				*reply = ""
				return nil
			})

			go func() {
				conn, acceptErr := ln.Accept()
				if acceptErr != nil {
					return
				}
				srv.ServeCodec(jsonrpc.NewJSONCodec(conn))
			}()

			client, err := Dial("unix", sockPath)
			require.NoError(t, err)
			defer func() {
				_ = client.Close()
			}()

			err = client.Exit(context.Background(), tt.binary)
			require.NoError(t, err)
			require.Equal(t, tt.expectedArgs, <-gotArgsCh)
		})
	}
}
