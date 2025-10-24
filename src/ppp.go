package main

import (
	"net"
	"pppoe-proxy/proxy"
)

var rougeSid int = 0

func pppIn(data []byte, srcMAC net.HardwareAddr, isBroadcast bool) []byte {
	copy(data[0:6], srvMac)
	return data
}
func pppOut(data []byte, srcMAC net.HardwareAddr, isBroadcast bool) []byte {
	copy(data[0:6], clientMac)
	code := data[15:16]
	if code[0] == code_data {
		sidb := data[16:18]
		var session = int(sidb[0])<<0x8 | int(sidb[1])
		if session != sessionId {
			if rougeSid != 0 {
				if session == rougeSid {
					copy(data[16:18], sessionIdBytes)
				} else {
					return nil
				}
			} else {
				copy(data[16:18], sessionIdBytes)
			}

		}
	}
	return data
}
func pppProxy(srcIfName, dstIfName string, rougeId int) (*proxy.Proxy, error) {
	rougeSid = rougeId
	ppp, err := proxy.NewProxy(srcIfName, dstIfName, ethertypePPPoESession)
	if err != nil {
		return nil, err
	}
	ppp.InProcessor = pppIn
	ppp.OutProcessor = pppOut
	return ppp, nil
}
