package proxy

import (
	"fmt"
	"net"
)

type Proxy struct {
	in           *Link
	out          *Link
	InProcessor  func(data []byte, srcMAC net.HardwareAddr, isBroadcast bool) []byte
	OutProcessor func(data []byte, srcMAC net.HardwareAddr, isBroadcast bool) []byte
}

func NewProxy(srcIfName, dstIfName string, protocol uint16) (*Proxy, error) {
	srcIf, err := net.InterfaceByName(srcIfName)
	if err != nil {
		return nil, fmt.Errorf("lookup src interface: %w", err)
	}
	dstIf, err := net.InterfaceByName(dstIfName)
	if err != nil {
		return nil, fmt.Errorf("lookup dst interface: %w", err)
	}

	srcLink, err := NewLink(srcIf, "src", protocol)
	if err != nil {
		return nil, fmt.Errorf("new link failed: %w", err)
	}
	dstLink, err := NewLink(dstIf, "dst", protocol)
	if err != nil {
		return nil, fmt.Errorf("new link failed: %w", err)
	}
	bridge := Proxy{
		in:  srcLink,
		out: dstLink,
	}
	return &bridge, nil
}
func (proxy *Proxy) Close() {
	if proxy.in != nil {
		proxy.in.Close()
	}
	if proxy.out != nil {
		proxy.out.Close()
	}
}
func (proxy *Proxy) Run(done chan struct{}) error {
	defer proxy.Close()
	childerrCh := make(chan error, 2)
	proxy.in.proxy = proxy
	proxy.out.proxy = proxy
	go proxy.in.run(done, childerrCh)
	go proxy.out.run(done, childerrCh)
	select {
	case <-done:
		return nil
	case e := <-childerrCh:
		return e
	}
}

func (proxy *Proxy) onPacket(source *Link, srcMAC net.HardwareAddr, isBroadcast bool, data []byte, size int) {
	if source == proxy.in {
		if proxy.InProcessor != nil {
			data = proxy.InProcessor(data, srcMAC, isBroadcast)
		}
		proxy.out.write(data)
	} else {
		if proxy.OutProcessor != nil {
			data = proxy.OutProcessor(data, srcMAC, isBroadcast)
		}
		proxy.in.write(data)
	}
}
