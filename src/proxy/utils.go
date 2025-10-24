package proxy

import (
	"net"
	"syscall"
)

const (
	ethHeaderLen = 14
)

var bCastMac net.HardwareAddr

func init() {
	bCastMac, _ = net.ParseMAC("ff:ff:ff:ff:ff:ff")
}
func htons(u uint16) int {
	return int((u<<8)&0xff00 | u>>8)
}

func openPacketSocket(proto uint16) (int, error) {
	fd, err := syscall.Socket(syscall.AF_PACKET, syscall.SOCK_RAW, htons(proto))
	if err != nil {
		return -1, err
	}
	return fd, nil
}

func bindToIf(fd int, ifi *net.Interface, proto uint16) error {
	addr := &syscall.SockaddrLinklayer{
		Protocol: uint16(htons(proto)),
		Ifindex:  ifi.Index,
	}
	return syscall.Bind(fd, addr)
}
func macEqual(a, b net.HardwareAddr) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
