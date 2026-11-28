package goid

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"strconv"
)

var netInterfaceAddrs = net.InterfaceAddrs
var osHostname = os.Hostname

func GetLocalIP() (ip string, err error) {
	addrs, err := netInterfaceAddrs()
	if err != nil {
		return
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				ip = ipNet.IP.String()
				break
			}
		}
	}
	if ip == "" {
		err = errors.New("no non-loopback IP address found")
	}
	return
}

func GenerateMachineCode(bits int8) (code int, err error) {
	if bits < 0 || bits >= strconv.IntSize {
		return 0, errors.New("machine code width must fit in a non-negative int")
	}
	if bits == 0 {
		return 0, nil
	}
	machineName, err := osHostname()
	if err != nil {
		return
	}
	ip, err := GetLocalIP()
	if err != nil {
		return
	}
	combinedString := machineName + "_" + ip
	hash := sha256.Sum256([]byte(combinedString))
	code = int(binary.BigEndian.Uint64(hash[:]) & (uint64(1)<<bits - 1))
	return
}
