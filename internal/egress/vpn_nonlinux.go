//go:build !linux

package egress

import (
	"context"
	"net"
)

func VPNInterfaces(context.Context) ([]string, error) { return nil, ErrVPNUnavailable }

func VPNLinks(context.Context) ([]VPNLink, error) { return nil, ErrVPNUnavailable }

// Windows continues to use the operating system resolver.
func (VPNConfig) Resolver() *net.Resolver { return net.DefaultResolver }
