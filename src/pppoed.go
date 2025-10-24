package main

import (
	"log"
	"net"
	"pppoe-proxy/proxy"
)

var clientMac []byte
var srvMac []byte
var sessionIdBytes []byte = make([]byte, 2)
var sessionId int = 0

func pppoedIn(data []byte, srcMAC net.HardwareAddr, isBroadcast bool) []byte {
	clientMac = srcMAC
	if !isBroadcast {
		copy(data[0:6], srvMac)
	}
	return data
}
func pppoedOut(data []byte, srcMAC net.HardwareAddr, isBroadcast bool) []byte {
	srvMac = srcMAC
	copy(data[0:6], clientMac)
	if !isBroadcast {
		//get session id from PADS
		code := data[15:16]
		if code[0] == code_pads {
			sidb := data[16:18]
			var session = int(sidb[0])<<0x8 | int(sidb[1])
			log.Printf("new session id: %v", session)
			sessionId = session
			copy(sessionIdBytes[0:2], sidb)
		}
	}

	return data
}
func pppoedProxy(srcIfName, dstIfName string) (*proxy.Proxy, error) {
	pppoed, err := proxy.NewProxy(srcIfName, dstIfName, ethertypePPPoED)
	if err != nil {
		return nil, err
	}
	pppoed.InProcessor = pppoedIn
	pppoed.OutProcessor = pppoedOut
	return pppoed, nil
}
