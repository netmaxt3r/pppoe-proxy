package proxy

import (
	"fmt"
	"log"
	"net"
	"syscall"
)

const (
	bufSize = 65536
)

type Link struct {
	name          string
	iff           *net.Interface
	fd            int
	proxy         *Proxy
	buffer        []byte
	minPacketSize int
	proto         uint16
}

func NewLink(iface *net.Interface, name string, protocol uint16) (*Link, error) {
	fd, err := openPacketSocket(protocol)
	if err != nil {
		return nil, fmt.Errorf("open src raw socket: %w", err)
	}
	if err := bindToIf(fd, iface, protocol); err != nil {
		return nil, fmt.Errorf("bind src socket: %w", err)
	}
	link := Link{
		name:          name,
		iff:           iface,
		fd:            fd,
		buffer:        make([]byte, bufSize),
		minPacketSize: ethHeaderLen,
	}
	return &link, nil
}
func (link *Link) Close() {
	syscall.Close(link.fd)
}
func (link *Link) proxyPacket() error {
	n, _, err := syscall.Recvfrom(link.fd, link.buffer, 0)
	if err != nil {
		return err
	}
	if n < link.minPacketSize {
		// ignore short frames
		return nil
	}
	/*ethType := binary.BigEndian.Uint16(link.buffer[12:14])
	if ethType != link.proto {
		// ignore non-pppoe-discovery
		return nil
	}*/
	srcMAC := net.HardwareAddr(append([]byte{}, link.buffer[6:12]...))
	if macEqual(srcMAC, link.iff.HardwareAddr) {
		return nil
	}
	data := make([]byte, n)
	copy(data, link.buffer[:n])
	dstMAC := net.HardwareAddr(append([]byte{}, data[0:6]...))
	isBroadcast := macEqual(dstMAC, bCastMac)
	link.proxy.onPacket(link, srcMAC, isBroadcast, data, n)
	return nil
}
func (link *Link) run(done chan struct{}, errCh chan error) {
	for {
		select {
		case <-done:
			return
		default:
		}

		if err := link.proxyPacket(); err != nil {
			// On interrupt, exit quietly
			if err == syscall.EINVAL || err == syscall.EBADF {
				errCh <- err
				return
			}
			// transient error: log and continue
			log.Printf("warn: link.proxy error: %v", err)
		}
	}
}

func (link *Link) write(data []byte) {
	if len(data) < ethHeaderLen {
		return
	}
	copy(data[6:12], link.iff.HardwareAddr) //src mac
	sa := &syscall.SockaddrLinklayer{
		Ifindex: link.iff.Index,
		Halen:   uint8(len(data[0:6])),
	}
	err := syscall.Sendto(link.fd, data, 0, sa)
	if err != nil {
		log.Printf("link.write error: %v", err)
	}
}
